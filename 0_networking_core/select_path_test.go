package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSTUNMapping(t *testing.T) {
	r, _ := stunRequest()
	b := append([]byte{}, r...)
	binary.BigEndian.PutUint16(b, 0x101)
	binary.BigEndian.PutUint16(b[2:], 12)
	v := []byte{0, 0x20, 0, 8, 0, 1, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint16(v[6:], 45678^uint16(stunCookie>>16))
	for i, x := range []byte{8, 8, 4, 4} {
		v[8+i] = x ^ r[4+i]
	}
	b = append(b, v...)
	c, e := parseSTUN(b, r)
	if e != nil || c != (Candidate{"8.8.4.4", 45678}) {
		t.Fatal(c, e)
	}
	b[8] ^= 1
	if _, e = parseSTUN(b, r); e == nil {
		t.Fatal("accepted mismatched transaction")
	}
	if _, e = parseSTUN(b[:21], r); e == nil {
		t.Fatal("accepted truncation")
	}
}
func TestCandidateNomination(t *testing.T) {
	for _, family := range []string{"udp4", "udp6"} {
		t.Run(family, func(t *testing.T) {
			ip := "127.0.0.1"
			f := 4
			if family == "udp6" {
				ip = "::1"
				f = 6
			}
			listen := func() *net.UDPConn {
				u, e := net.ListenUDP(family, &net.UDPAddr{IP: net.ParseIP(ip)})
				if e != nil {
					t.Skip(e)
				}
				t.Cleanup(func() { u.Close() })
				return u
			}
			a, b, decoy := listen(), listen(), listen()
			key := bytes.Repeat([]byte{7}, 32)
			p := func(u *net.UDPConn) Candidate { return Candidate{ip, u.LocalAddr().(*net.UDPAddr).Port} }
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			type result struct {
				s selectedPath
				e error
			}
			ch := make(chan result, 1)
			go func() {
				s, e := selectPath(ctx, []localPath{{u: a, family: f}}, "host", key, []Candidate{p(decoy), p(b)}, 3*time.Second)
				ch <- result{s, e}
			}()
			g, e := selectPath(ctx, []localPath{{u: b, family: f}}, "guest", key, []Candidate{p(decoy), p(a)}, 3*time.Second)
			h := <-ch
			if e != nil || h.e != nil || !sameUDP(g.peer, a.LocalAddr().(*net.UDPAddr)) || !sameUDP(h.s.peer, b.LocalAddr().(*net.UDPAddr)) {
				t.Fatal(e, h.e, g.peer, h.s.peer)
			}
		})
	}
}
func TestProbeTimeout(t *testing.T) {
	u, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer u.Close()
	_, e = selectPath(context.Background(), []localPath{{u: u, family: 4}}, "guest", bytes.Repeat([]byte{1}, 32), []Candidate{{"127.0.0.1", u.LocalAddr().(*net.UDPAddr).Port}}, 200*time.Millisecond)
	if e == nil || !strings.Contains(e.Error(), "received=0") {
		t.Fatal(e)
	}
}
func TestCandidateCode(t *testing.T) {
	a, _, e := newCode("host", "192.168.1.3", 17801)
	if e != nil {
		t.Fatal(e)
	}
	a.Candidates = []Candidate{{"192.168.1.3", 17801}, {"240a:42be::1", 17801}, {"8.8.8.8", 23456}}
	b, e := decode(encode(a))
	if e != nil || len(b.Candidates) != 3 {
		t.Fatal(e)
	}
	a.Candidates = append(a.Candidates, Candidate{"fdfe::1", 17801})
	if _, e = decode(encode(a)); e == nil {
		t.Fatal("accepted ULA")
	}
}
