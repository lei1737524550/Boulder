package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

type probePacket struct {
	idx     int
	addr    *net.UDPAddr
	kind    byte
	payload []byte
}
type selectedPath struct {
	u          *net.UDPConn
	peer       *net.UDPAddr
	nomination []byte
}

// A guest nominates a round-trip-confirmed path; a host acknowledges it.
// The two fresh challenges make nominations from earlier reconnect rounds invalid.
func selectPath(ctx context.Context, paths []localPath, role string, key []byte, candidates []Candidate, timeout time.Duration) (selectedPath, error) {
	var empty selectedPath
	token := make([]byte, 16)
	if _, e := rand.Read(token); e != nil {
		return empty, e
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	var wg sync.WaitGroup
	events := make(chan probePacket, 256)
	defer func() {
		cancel()
		wg.Wait()
		for _, p := range paths {
			p.u.SetReadDeadline(time.Time{})
		}
	}()
	targets := make([][]*net.UDPAddr, len(paths))
	seen := make([]map[string]bool, len(paths))
	add := func(i int, a *net.UDPAddr) {
		if len(targets[i]) >= 32 || seen[i][a.String()] {
			return
		}
		seen[i][a.String()] = true
		targets[i] = append(targets[i], a)
	}
	for i, p := range paths {
		seen[i] = map[string]bool{}
		for _, c := range candidates {
			if p.family == candidateFamily(c.IP) {
				add(i, &net.UDPAddr{IP: net.ParseIP(c.IP), Port: c.Port})
			}
		}
		wg.Add(1)
		go func(i int, p localPath) {
			defer wg.Done()
			b := make([]byte, 2048)
			for ctx.Err() == nil {
				p.u.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
				n, a, e := p.u.ReadFromUDP(b)
				if e != nil {
					if ne, ok := e.(net.Error); ok && ne.Timeout() {
						continue
					}
					return
				}
				k, v, ok := unwrap(key, role, b[:n])
				if !ok || !bytes.ContainsRune([]byte("PANK"), rune(k)) {
					continue
				}
				ev := probePacket{i, a, k, append([]byte(nil), v...)}
				select {
				case events <- ev:
				case <-ctx.Done():
					return
				}
			}
		}(i, p)
	}
	if len(paths) == 0 {
		return empty, errors.New("No local UDP sockets")
	}
	compatible := false
	for _, t := range targets {
		if len(t) > 0 {
			compatible = true
			break
		}
	}
	// Do not stop listening: a peer with an unadvertised local socket can
	// still reach us and reveal its authenticated endpoint.
	var chosen *probePacket
	var nomination []byte
	var sendErr error
	sent, received := 0, 0
	send := func(i int, a *net.UDPAddr, k byte, v []byte) {
		if _, e := paths[i].u.WriteToUDP(wrap(key, role, k, v), a); e != nil {
			sendErr = e
		} else {
			sent++
		}
	}
	tick := time.NewTicker(350 * time.Millisecond)
	defer tick.Stop()
	pulse := func() {
		for i, list := range targets {
			for _, a := range list {
				send(i, a, 'P', token)
			}
		}
		if chosen != nil {
			send(chosen.idx, chosen.addr, 'N', nomination)
		}
	}
	pulse()
	for {
		select {
		case <-ctx.Done():
			if !compatible && received == 0 {
				return empty, fmt.Errorf("No common IPv4/IPv6 candidate family and no incoming probe (%ds); exchange credentials on a compatible network", int(timeout.Seconds()))
			}
			return empty, fmt.Errorf("UDP probe timeout (%ds; sent=%d received=%d; last send error=%v). Check peer, network/NAT and firewall", int(timeout.Seconds()), sent, received, sendErr)
		case <-tick.C:
			pulse()
		case e := <-events:
			received++
			add(e.idx, e.addr)
			switch e.kind {
			case 'P':
				if len(e.payload) == 16 {
					send(e.idx, e.addr, 'A', append(append([]byte{}, e.payload...), token...))
				}
			case 'A':
				if role == "guest" && len(e.payload) == 32 && bytes.Equal(e.payload[:16], token) && chosen == nil {
					c := e
					chosen = &c
					nomination = append([]byte(nil), e.payload...)
					send(e.idx, e.addr, 'N', nomination)
				}
			case 'N':
				if role == "host" && len(e.payload) == 32 && bytes.Equal(e.payload[16:], token) {
					send(e.idx, e.addr, 'K', e.payload)
					return selectedPath{paths[e.idx].u, e.addr, e.payload}, nil
				}
			case 'K':
				if role == "guest" && chosen != nil && e.idx == chosen.idx && sameUDP(e.addr, chosen.addr) && bytes.Equal(e.payload, nomination) {
					return selectedPath{paths[e.idx].u, e.addr, nil}, nil
				}
			}
		}
	}
}
