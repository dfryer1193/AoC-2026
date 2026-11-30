package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A Chromium-based browser whose cookie store we can read on Linux.
type browser struct {
	name       string
	dir        string // profile root, relative to $HOME
	keyringApp string // "application" attribute of its "<Name> Safe Storage" keyring entry
}

var browsers = []browser{
	{"Brave", ".config/BraveSoftware/Brave-Browser", "brave"},
	{"Chrome", ".config/google-chrome", "chrome"},
	{"Chromium", ".config/chromium", "chromium"},
}

const loginURL = "https://adventofcode.com/auth/login"

// browserLogin finds a working adventofcode.com session cookie in an installed
// browser. If there is none, it opens the login page and waits for one to appear.
func browserLogin(year int) (session, user string, err error) {
	r := &cookieReader{passwords: map[string]string{}}
	if len(r.profiles()) == 0 {
		return "", "", errors.New("no supported browser profile found (Brave, Chrome, Chromium); use `aoc login --paste`")
	}

	rejected := map[string]bool{}
	try := func() (bool, error) {
		for _, c := range r.cookies() {
			if rejected[c.value] {
				continue
			}
			u, err := sessionUser(c.value, year)
			if errors.Is(err, errInvalidSession) {
				rejected[c.value] = true
				continue
			}
			if err != nil {
				return false, err
			}
			fmt.Printf("found an adventofcode.com session in %s\n", c.browser)
			session, user = c.value, u
			return true, nil
		}
		return false, nil
	}

	if ok, err := try(); ok || err != nil {
		return session, user, err
	}

	fmt.Printf("No logged-in session found. Log in at %s\n", loginURL)
	if err := openURL(loginURL); err != nil {
		fmt.Fprintf(os.Stderr, "aoc: could not open a browser: %v\n", err)
	}
	fmt.Println("Waiting for the browser to save the cookie (this can take ~30s after you log in; Ctrl+C to give up)...")

	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(3 * time.Second)
		r.problems = nil
		if ok, err := try(); ok || err != nil {
			return session, user, err
		}
	}

	msg := "timed out waiting for a session cookie"
	if len(r.problems) > 0 {
		msg += ":\n  " + strings.Join(slices.Compact(r.problems), "\n  ")
	}
	return "", "", errors.New(msg + "\nyou can still use `aoc login --paste`")
}

type foundCookie struct{ browser, value string }

type cookieReader struct {
	passwords map[string]string // keyring passwords, cached across polls
	problems  []string
}

type profile struct {
	browser browser
	db      string
}

// profiles lists cookie databases, the default browser's first.
func (r *cookieReader) profiles() []profile {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	order := slices.Clone(browsers)
	if out, err := exec.Command("xdg-settings", "get", "default-web-browser").Output(); err == nil {
		def := strings.ToLower(string(out))
		slices.SortStableFunc(order, func(a, b browser) int {
			ad, bd := strings.Contains(def, a.keyringApp), strings.Contains(def, b.keyringApp)
			switch {
			case ad && !bd:
				return -1
			case bd && !ad:
				return 1
			}
			return 0
		})
	}

	var ps []profile
	for _, b := range order {
		for _, pattern := range []string{"*/Cookies", "*/Network/Cookies"} {
			dbs, _ := filepath.Glob(filepath.Join(home, b.dir, pattern))
			for _, db := range dbs {
				ps = append(ps, profile{b, db})
			}
		}
	}
	return ps
}

func (r *cookieReader) cookies() []foundCookie {
	var found []foundCookie
	for _, p := range r.profiles() {
		name := p.browser.name
		if prof := filepath.Base(filepath.Dir(p.db)); prof != "Default" && prof != "Network" {
			name += " (" + prof + ")"
		}
		values, err := r.read(p)
		if err != nil {
			r.problems = append(r.problems, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		for _, v := range values {
			found = append(found, foundCookie{name, v})
		}
	}
	return found
}

// read returns the decrypted adventofcode.com session cookies in one profile.
func (r *cookieReader) read(p profile) ([]string, error) {
	// immutable=1 lets us read while the browser holds its exclusive lock.
	uri := "file:" + p.db + "?immutable=1"
	version := 0
	if out, err := sqlite(uri, "SELECT value FROM meta WHERE key='version'"); err != nil {
		return nil, err
	} else {
		version, _ = strconv.Atoi(strings.TrimSpace(out))
	}
	out, err := sqlite(uri, `SELECT host_key, hex(value), hex(encrypted_value) FROM cookies
		WHERE name='session' AND host_key IN ('adventofcode.com', '.adventofcode.com')`)
	if err != nil {
		return nil, err
	}

	var values []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 3 {
			continue
		}
		host := f[0]
		plain, _ := hex.DecodeString(f[1])
		enc, _ := hex.DecodeString(f[2])
		if len(plain) > 0 {
			values = append(values, string(plain))
			continue
		}
		v, err := decryptCookie(enc, host, version, func() (string, error) { return r.password(p.browser) })
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}

func sqlite(uri, query string) (string, error) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		return "", errors.New("sqlite3 is not installed")
	}
	var stderr bytes.Buffer
	cmd := exec.Command("sqlite3", "-readonly", "-separator", "|", uri, query)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("reading cookies: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// password fetches the browser's cookie encryption password from the Secret
// Service keyring (GNOME Keyring, KeePassXC, ...).
func (r *cookieReader) password(b browser) (string, error) {
	if pw, ok := r.passwords[b.keyringApp]; ok {
		return pw, nil
	}
	if _, err := exec.LookPath("secret-tool"); err != nil {
		return "", errors.New("secret-tool is not installed (needed to read the keyring)")
	}
	out, err := exec.Command("secret-tool", "lookup", "application", b.keyringApp).Output()
	if err != nil || len(out) == 0 {
		return "", fmt.Errorf("no %q Safe Storage entry in the keyring", b.name)
	}
	pw := strings.TrimRight(string(out), "\n")
	r.passwords[b.keyringApp] = pw
	return pw, nil
}

// decryptCookie decrypts a Linux Chromium encrypted_value. v10 values use a
// fixed password; v11 values use one stored in the keyring.
func decryptCookie(enc []byte, host string, dbVersion int, keyringPassword func() (string, error)) (string, error) {
	if len(enc) < 3 {
		return "", errors.New("empty cookie value")
	}
	var password string
	switch string(enc[:3]) {
	case "v10":
		password = "peanuts"
	case "v11":
		pw, err := keyringPassword()
		if err != nil {
			return "", err
		}
		password = pw
	default:
		return "", fmt.Errorf("unsupported cookie encryption %q", enc[:3])
	}

	ct := bytes.Clone(enc[3:])
	if len(ct) == 0 || len(ct)%aes.BlockSize != 0 {
		return "", errors.New("malformed encrypted cookie")
	}
	key, err := pbkdf2.Key(sha1.New, password, []byte("saltysalt"), 1, 16)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	cipher.NewCBCDecrypter(block, bytes.Repeat([]byte{' '}, aes.BlockSize)).CryptBlocks(ct, ct)

	pad := int(ct[len(ct)-1])
	if pad < 1 || pad > aes.BlockSize || !bytes.Equal(ct[len(ct)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return "", errors.New("could not decrypt cookie (wrong keyring password?)")
	}
	pt := ct[:len(ct)-pad]

	// Since cookie DB version 24, the plaintext starts with SHA-256(host_key).
	if dbVersion >= 24 {
		sum := sha256.Sum256([]byte(host))
		if len(pt) < len(sum) || !bytes.Equal(pt[:len(sum)], sum[:]) {
			return "", errors.New("could not decrypt cookie (wrong keyring password?)")
		}
		pt = pt[len(sum):]
	}
	for _, c := range pt {
		if c <= ' ' || c > '~' {
			return "", errors.New("could not decrypt cookie (wrong keyring password?)")
		}
	}
	return string(pt), nil
}
