package main

import (
	"encoding/base64"
	"golang.org/x/crypto/chacha20poly1305"
	"os"
	"strings"
	"testing"
)

func TestEncryptedCredentialEnvelope(t *testing.T) {
	c, _ := compactFixture(t, "host", []Candidate{{"192.168.1.3", 17801}})
	s, e := encodeCompact(c)
	if e != nil {
		t.Fatal(e)
	}
	s2, e := encodeCompact(c)
	if e != nil || s == s2 || strings.ContainsAny(s, ":.") {
		t.Fatal("envelope not randomized or contains markers", e)
	}
	b, _ := base64.RawURLEncoding.DecodeString(s)
	key, e := credentialKey()
	if e != nil {
		t.Fatal(e)
	}
	a, e := chacha20poly1305.NewX(key)
	if e != nil {
		t.Fatal(e)
	}
	plain, e := a.Open(nil, b[1:25], b[25:], []byte(credentialAAD))
	if e != nil {
		t.Fatal(e)
	}
	legacy := "CML2." + base64.RawURLEncoding.EncodeToString(plain)
	for _, v := range []string{s, s2, "START:" + legacy + ":END", legacy, s[:60] + " \n " + s[60:]} {
		got, e := decode(v)
		if e != nil || got.Nonce != c.Nonce || got.Pin != c.Pin || got.IP != c.IP {
			t.Fatal("decode failed", e)
		}
	}
	for _, i := range []int{0, 1, 24, 25, len(b) - 1} {
		v := append([]byte(nil), b...)
		v[i] ^= 1
		if _, e := decode(base64.RawURLEncoding.EncodeToString(v)); e == nil {
			t.Fatal("accepted tampered byte", i)
		}
	}
	if _, e := decode(s[:len(s)-2]); e == nil {
		t.Fatal("accepted truncation")
	}
	if _, e := decode(strings.Repeat("A", 601)); e == nil {
		t.Fatal("accepted oversized token")
	}
}

// Public fixture only; never used by production binaries.
func TestMain(m *testing.M) {
	if err := os.Setenv("BOULDER_CREDENTIAL_KEY", strings.Repeat("42", 32)); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestCredentialKeyConfiguration(t *testing.T) {
	for _, value := range []string{"", "xyz", strings.Repeat("00", 31)} {
		t.Setenv("BOULDER_CREDENTIAL_KEY", value)
		if _, err := credentialKey(); err == nil {
			t.Fatal("invalid key accepted")
		}
		if _, err := sealCredential([]byte("test")); err == nil {
			t.Fatal("sealed with invalid key")
		}
	}
	t.Setenv("BOULDER_CREDENTIAL_KEY", strings.Repeat("ab", 32))
	if key, err := credentialKey(); err != nil || len(key) != 32 {
		t.Fatal("valid key rejected", err)
	}
}
