package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"golang.org/x/crypto/chacha20poly1305"
	"io"
	"os"
)

// The source distribution does not embed the deployed application key.
// Both peers must provision the same 32-byte key out of band.
func credentialKey() ([]byte, error) {
	key, err := hex.DecodeString(os.Getenv("BOULDER_CREDENTIAL_KEY"))
	if err != nil || len(key) != chacha20poly1305.KeySize {
		return nil, errors.New("BOULDER_CREDENTIAL_KEY must contain 64 hexadecimal characters")
	}
	return key, nil
}

const credentialAAD = "Boulder credential envelope v3"

func sealCredential(payload []byte) (string, error) {
	key, e := credentialKey()
	if e != nil {
		return "", e
	}
	a, e := chacha20poly1305.NewX(key)
	if e != nil {
		return "", e
	}
	b := make([]byte, 25)
	b[0] = 3
	if _, e = io.ReadFull(rand.Reader, b[1:]); e != nil {
		return "", e
	}
	b = a.Seal(b, b[1:], payload, []byte(credentialAAD))
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func openCredential(s string) (Code, error) {
	var c Code
	if len(s) > 600 {
		return c, errors.New("Credential too long")
	}
	b, e := base64.RawURLEncoding.Strict().DecodeString(s)
	if e != nil || len(b) < 119 || len(b) > 41+71+19*maxCandidates {
		return c, errors.New("Invalid credential")
	}
	if b[0] != 3 {
		return c, errors.New("Unsupported credential version; update Boulder")
	}
	key, e := credentialKey()
	if e != nil {
		return c, e
	}
	a, e := chacha20poly1305.NewX(key)
	if e != nil {
		return c, e
	}
	plain, e := a.Open(nil, b[1:25], b[25:], []byte(credentialAAD))
	if e != nil {
		return c, errors.New("Credential authentication failed")
	}
	return decodeCompact("CML2." + base64.RawURLEncoding.EncodeToString(plain))
}
