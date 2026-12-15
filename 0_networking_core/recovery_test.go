package main

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestIdentityExchangeActualFraming(t *testing.T) {
	host := helloIdentity{Profile: profileForTest("Curious Atlas"), RoomID: randomID()}
	guest := helloIdentity{Profile: profileForTest("静谧 星辰")}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(2 * time.Second))
	b.SetDeadline(time.Now().Add(2 * time.Second))
	done := make(chan error, 1)
	go func() {
		done <- handshakeIdentity(a, true, host, func(h helloIdentity) error {
			if h != guest {
				return errors.New("wrong guest")
			}
			return nil
		})
	}()
	if e := handshakeIdentity(b, false, guest, func(h helloIdentity) error {
		if h != host {
			return errors.New("wrong host")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}
func TestIdentityReject(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(2 * time.Second))
	b.SetDeadline(time.Now().Add(2 * time.Second))
	host := helloIdentity{Profile: profileForTest("Host"), RoomID: randomID()}
	guest := helloIdentity{Profile: profileForTest("Guest")}
	done := make(chan error, 1)
	go func() {
		done <- handshakeIdentity(a, true, host, func(h helloIdentity) error { return errors.New("duplicate identity") })
	}()
	if e := handshakeIdentity(b, false, guest, func(h helloIdentity) error { return nil }); e != nil {
		t.Fatal(e)
	}
	if e := <-done; e == nil || !strings.Contains(e.Error(), "duplicate") {
		t.Fatal(e)
	}
}
func TestCandidateOverlapCanonical(t *testing.T) {
	a := []Candidate{{"240a:42be:0:0:0:0:0:1", 17801}, {"192.168.1.2", 17801}}
	if !hasCandidateOverlap(a, []Candidate{{"240a:42be::1", 17801}}) {
		t.Fatal("equivalent IPv6 was rejected")
	}
	if hasCandidateOverlap(a, []Candidate{{"240a:42be::1", 17802}, {"192.168.2.2", 17801}}) {
		t.Fatal("stale candidates accepted")
	}
	cs := addCandidate(nil, a[0])
	cs = addCandidate(cs, Candidate{"240a:42be::1", 17801})
	if len(cs) != 1 {
		t.Fatal(cs)
	}
}
func TestNoCommonAddressFamily(t *testing.T) {
	u, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer u.Close()
	_, e = selectPath(context.Background(), []localPath{{u: u, family: 4}}, "guest", make([]byte, 32), []Candidate{{"240a:42be::1", 17801}}, time.Second)
	if e == nil || !strings.Contains(e.Error(), "No common IPv4/IPv6") {
		t.Fatal(e)
	}
}

func TestPassiveCandidateLearning(t *testing.T) {
	a, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	key := make([]byte, 32)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, e := selectPath(ctx, []localPath{{u: a, family: 4}}, "host", key, []Candidate{{"240a:42be::1", 17801}}, 3*time.Second)
		done <- e
	}()
	_, e = selectPath(ctx, []localPath{{u: b, family: 4}}, "guest", key, []Candidate{{"127.0.0.1", a.LocalAddr().(*net.UDPAddr).Port}}, 3*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
