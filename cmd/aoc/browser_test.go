package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"testing"
)

// encryptCookie mirrors Chromium's Linux cookie encryption.
func encryptCookie(t *testing.T, prefix, password, host, value string, dbVersion int) []byte {
	t.Helper()
	pt := []byte(value)
	if dbVersion >= 24 {
		sum := sha256.Sum256([]byte(host))
		pt = append(sum[:], pt...)
	}
	pad := aes.BlockSize - len(pt)%aes.BlockSize
	pt = append(pt, bytes.Repeat([]byte{byte(pad)}, pad)...)
	key, _ := pbkdf2.Key(sha1.New, password, []byte("saltysalt"), 1, 16)
	block, _ := aes.NewCipher(key)
	cipher.NewCBCEncrypter(block, bytes.Repeat([]byte{' '}, 16)).CryptBlocks(pt, pt)
	return append([]byte(prefix), pt...)
}

func TestDecryptCookie(t *testing.T) {
	const host, value = ".adventofcode.com", "53616c7465645f5fdeadbeef"
	keyring := func() (string, error) { return "s3cret", nil }
	noKeyring := func() (string, error) { return "", errors.New("no keyring") }

	for _, tc := range []struct {
		name, prefix, password string
		version                int
		keyring                func() (string, error)
		wantErr                bool
	}{
		{"v11 hashed", "v11", "s3cret", 24, keyring, false},
		{"v11 legacy", "v11", "s3cret", 23, keyring, false},
		{"v10", "v10", "peanuts", 24, noKeyring, false},
		{"wrong password", "v11", "other", 24, keyring, true},
		{"keyring missing", "v11", "s3cret", 24, noKeyring, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enc := encryptCookie(t, tc.prefix, tc.password, host, value, tc.version)
			got, err := decryptCookie(enc, host, tc.version, tc.keyring)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("got %q, want error", got)
				}
				return
			}
			if err != nil || got != value {
				t.Fatalf("got %q, %v; want %q", got, err, value)
			}
		})
	}
}
