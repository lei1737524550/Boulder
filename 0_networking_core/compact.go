package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"time"
)

// CML2 carries no personal or room metadata. The UDP envelope is unchanged.
func certificatePin(der []byte) string { h := sha256.Sum256(der); return hex.EncodeToString(h[:]) }
func encodeCompact(c Code) (string, error) {
	n, e := hex.DecodeString(c.Nonce)
	if e != nil || len(n) != 32 {
		return "", errors.New("Invalid nonce")
	}
	pin, e := hex.DecodeString(c.Pin)
	if e != nil || len(pin) != 32 {
		return "", errors.New("Invalid certificate pin")
	}
	if c.Role != "host" && c.Role != "guest" || c.Expires < 0 || c.Expires > int64(^uint32(0)) {
		return "", errors.New("Invalid role or expiration")
	}
	cs := c.Candidates
	if len(cs) == 0 {
		cs = []Candidate{{c.IP, c.Port}}
	}
	if len(cs) > maxCandidates {
		return "", errors.New("Too many candidates")
	}
	var b bytes.Buffer
	b.WriteByte(2)
	if c.Role == "host" {
		b.WriteByte(0)
	} else {
		b.WriteByte(1)
	}
	var z [4]byte
	binary.BigEndian.PutUint32(z[:], uint32(c.Expires))
	b.Write(z[:])
	b.Write(n)
	b.Write(pin)
	b.WriteByte(byte(len(cs)))
	seen := map[Candidate]bool{}
	for _, x := range cs {
		if !validCandidate(x) || seen[x] {
			return "", errors.New("Invalid or duplicate candidate")
		}
		seen[x] = true
		a, e := netip.ParseAddr(x.IP)
		if e != nil {
			return "", e
		}
		if a.Is4() {
			b.WriteByte(4)
		} else {
			b.WriteByte(6)
		}
		b.Write(a.AsSlice())
		binary.BigEndian.PutUint16(z[:2], uint16(x.Port))
		b.Write(z[:2])
	}
	return sealCredential(b.Bytes())
}
func decodeCompact(s string) (Code, error) {
	var c Code
	if len(s) > 505 {
		return c, errors.New("Credential too long")
	}
	b, e := base64.RawURLEncoding.Strict().DecodeString(s[5:])
	if e != nil || len(b) < 78 || len(b) > 71+19*maxCandidates || b[0] != 2 || b[1] > 1 {
		return c, errors.New("Invalid CML2 credential")
	}
	c.V = 2
	c.Role = "host"
	if b[1] == 1 {
		c.Role = "guest"
	}
	c.Expires = int64(binary.BigEndian.Uint32(b[2:6]))
	now := time.Now().Unix()
	if c.Expires < now-30 || c.Expires > now+3700 {
		return Code{}, errors.New("Expired or invalid credential")
	}
	c.Nonce = hex.EncodeToString(b[6:38])
	c.Pin = hex.EncodeToString(b[38:70])
	count := int(b[70])
	b = b[71:]
	if count < 1 || count > maxCandidates {
		return Code{}, errors.New("Invalid candidate count")
	}
	seen := map[Candidate]bool{}
	for i := 0; i < count; i++ {
		if len(b) < 1 {
			return Code{}, errors.New("Truncated candidate")
		}
		size := 4
		if b[0] == 6 {
			size = 16
		} else if b[0] != 4 {
			return Code{}, errors.New("Invalid address family")
		}
		if len(b) < 1+size+2 {
			return Code{}, errors.New("Truncated candidate")
		}
		a, ok := netip.AddrFromSlice(b[1 : 1+size])
		if !ok {
			return Code{}, errors.New("Invalid IP")
		}
		x := Candidate{a.String(), int(binary.BigEndian.Uint16(b[1+size : 3+size]))}
		if !validCandidate(x) || seen[x] {
			return Code{}, errors.New("Invalid or duplicate candidate")
		}
		seen[x] = true
		c.Candidates = append(c.Candidates, x)
		b = b[3+size:]
	}
	if len(b) != 0 {
		return Code{}, errors.New("Trailing credential data")
	}
	c.IP = c.Candidates[0].IP
	c.Port = c.Candidates[0].Port
	return c, nil
}
func compactCode(c Code) string {
	if c.V == 2 {
		s, e := encodeCompact(c)
		if e == nil {
			return s
		}
		return ""
	}
	return encode(c)
}
func checkPinnedCert(raw [][]byte, pin string) error {
	want, e := hex.DecodeString(pin)
	if e != nil || len(want) != 32 || len(raw) != 1 {
		return errors.New("Invalid pinned certificate")
	}
	h := sha256.Sum256(raw[0])
	if subtle.ConstantTimeCompare(h[:], want) != 1 {
		return errors.New("Peer certificate fingerprint mismatch")
	}
	leaf, e := x509.ParseCertificate(raw[0])
	if e != nil {
		return e
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return errors.New("Peer certificate expired")
	}
	if e = leaf.VerifyHostname(serverName); e != nil {
		return fmt.Errorf("Invalid certificate name: %w", e)
	}
	return nil
}
func pinnedTLS(cert tls.Certificate, peer Code, server bool) *tls.Config {
	c := &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{alpn}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, SessionTicketsDisabled: true, VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error { return checkPinnedCert(raw, peer.Pin) }}
	if server {
		c.ClientAuth = tls.RequireAnyClientCert
	} else {
		c.ServerName = serverName
		c.InsecureSkipVerify = true
	} // custom SHA-256 pin verification is mandatory, not disabled authentication
	return c
}
