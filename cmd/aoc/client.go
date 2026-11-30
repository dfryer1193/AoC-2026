package main

import (
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const defaultUserAgent = "aoc-go-cli (set AOC_USER_AGENT to add contact info)"

var client = &http.Client{Timeout: 30 * time.Second}

// request performs an authenticated request against adventofcode.com.
func request(method, target string, body io.Reader) ([]byte, error) {
	session, err := sessionToken()
	if err != nil {
		return nil, err
	}
	return requestWith(session, method, target, body)
}

// requestWith performs a request using the given session cookie.
func requestWith(session, method, target string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, target, body)
	if err != nil {
		return nil, err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	ua := os.Getenv("AOC_USER_AGENT")
	if ua == "" {
		ua = defaultUserAgent
	}
	req.Header.Set("User-Agent", ua)
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &statusError{resp.StatusCode, fmt.Sprintf("%s %s: %s: %s", method, target, resp.Status, strings.TrimSpace(string(data)))}
	}
	return data, nil
}

type statusError struct {
	code int
	msg  string
}

func (e *statusError) Error() string { return e.msg }

// sessionPath is where `aoc login` stores the session cookie.
func sessionPath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "aoc", "session"), nil
}

func sessionToken() (string, error) {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s, nil
	}
	path, err := sessionPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("no session: run `aoc login` or set AOC_SESSION")
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func saveSession(session string) (string, error) {
	path, err := sessionPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(session+"\n"), 0o600); err != nil {
		return "", err
	}
	return path, os.Chmod(path, 0o600) // WriteFile keeps an existing file's mode
}

var errInvalidSession = errors.New("adventofcode.com did not accept that session cookie")

var userRE = regexp.MustCompile(`<div class="user">([^<]*)`)

// sessionUser checks a session cookie against adventofcode.com and returns the
// display name of the logged-in user.
func sessionUser(session string, year int) (string, error) {
	body, err := requestWith(session, "GET", fmt.Sprintf("https://adventofcode.com/%d", year), nil)
	var se *statusError
	if errors.As(err, &se) && se.code >= 500 {
		return "", errInvalidSession // AoC answers a malformed cookie with a 500
	}
	if err != nil {
		return "", err
	}
	m := userRE.FindSubmatch(body)
	if m == nil {
		return "", errInvalidSession
	}
	return strings.TrimSpace(html.UnescapeString(string(m[1]))), nil
}

var (
	articleRE = regexp.MustCompile(`(?s)<article[^>]*>(.*?)</article>`)
	tagRE     = regexp.MustCompile(`<[^>]+>`)
	spaceRE   = regexp.MustCompile(`\s+`)
)

// articleText extracts the human-readable message from an answer response.
func articleText(page string) string {
	m := articleRE.FindStringSubmatch(page)
	if m == nil {
		return strings.TrimSpace(page)
	}
	text := html.UnescapeString(tagRE.ReplaceAllString(m[1], ""))
	return strings.TrimSpace(spaceRE.ReplaceAllString(text, " "))
}

func urlEncode(s string) string { return url.QueryEscape(s) }
