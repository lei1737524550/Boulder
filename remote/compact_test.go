package main

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"net"
	"strings"
	"testing"
	"time"
)

func compactFixture(t *testing.T, role string, cs []Candidate) (Code, tls.Certificate) {
	t.Helper()
	c, cert, e := newCode(role, cs[0].IP, cs[0].Port)
	if e != nil {
		t.Fatal(e)
	}
	c.Candidates = cs
	c.V = 2
	c.Pin = certificatePin(cert.Certificate[0])
	c.CA = ""
	return c, cert
}
func TestCompactRoundTrip(t *testing.T) {
	c, _ := compactFixture(t, "host", []Candidate{{"192.168.1.3", 17801}, {"240a:42be::1", 17802}})
	c.Identity = &Identity{randomID(), "中文 private username"}
	c.RoomID = randomID()
	c.InviteID = randomID()
	s, e := encodeCompact(c)
	if e != nil {
		t.Fatal(e)
	}
	if len(s) != 184 {
		t.Fatalf("two candidates length %d", len(s))
	}
	v, e := decode(s)
	if e != nil || v.V != 2 || v.Pin != c.Pin || v.Nonce != c.Nonce || v.Identity != nil || v.RoomID != "" || v.InviteID != "" || v.CA != "" || len(v.Candidates) != 2 || v.Candidates[1] != c.Candidates[1] {
		t.Fatal(v, e)
	}
	raw, _ := base64.RawURLEncoding.DecodeString(s)
	raw[len(raw)-1] ^= 1
	if _, e = decode(base64.RawURLEncoding.EncodeToString(raw)); e == nil {
		t.Fatal("trailing data accepted")
	}
	c.Expires = time.Now().Unix() - 60
	if _, e = decode(compactCode(c)); e == nil {
		t.Fatal("expired accepted")
	}
}
func TestPinnedMutualTLS(t *testing.T) {
	a, ac := compactFixture(t, "host", []Candidate{{"192.168.1.3", 17801}})
	b, bc := compactFixture(t, "guest", []Candidate{{"192.168.1.4", 17801}})
	handshake := func(serverPeer, clientPeer Code) (error, error) {
		x, y := net.Pipe()
		defer x.Close()
		defer y.Close()
		x.SetDeadline(time.Now().Add(2 * time.Second))
		y.SetDeadline(time.Now().Add(2 * time.Second))
		s := tls.Server(x, pinnedTLS(ac, serverPeer, true))
		c := tls.Client(y, pinnedTLS(bc, clientPeer, false))
		ch := make(chan error, 1)
		go func() { ch <- s.Handshake() }()
		e := c.Handshake()
		return <-ch, e
	}
	se, ce := handshake(b, a)
	if se != nil || ce != nil {
		t.Fatal(se, ce)
	}
	bad := b
	bad.Pin = strings.Repeat("00", 32)
	se, ce = handshake(bad, a)
	if se == nil {
		t.Fatal("wrong client pin accepted", ce)
	}
	bad = a
	bad.Pin = strings.Repeat("00", 32)
	se, ce = handshake(b, bad)
	if ce == nil {
		t.Fatal("wrong server pin accepted", se)
	}
}
func TestCompactSaved(t *testing.T) {
	a, ac := compactFixture(t, "host", []Candidate{{"192.168.1.3", 17801}})
	b, _ := compactFixture(t, "guest", []Candidate{{"192.168.1.4", 17801}})
	s, e := makeSaved(a, ac)
	if e != nil {
		t.Fatal(e)
	}
	s.Peer = &b
	if _, e = s.certificate(); e != nil {
		t.Fatal(e)
	}
	s.Own.Pin = strings.Repeat("00", 32)
	if _, e = s.certificate(); e == nil {
		t.Fatal("mismatched saved pin accepted")
	}
}

var _ = context.Background
