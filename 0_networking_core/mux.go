package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"sync"
	"time"
)

type packet struct {
	data []byte
	addr *net.UDPAddr
}
type mux struct {
	udp            *net.UDPConn
	role           string
	key            []byte
	target         *net.UDPAddr
	mu             sync.RWMutex
	peer           *net.UDPAddr
	nomination     []byte
	found          chan struct{}
	done           chan struct{}
	once           sync.Once
	client, server *channel
}

func newMux(u *net.UDPConn, role string, key []byte, target *net.UDPAddr) *mux {
	m := &mux{udp: u, role: role, key: key, target: target, found: make(chan struct{}), done: make(chan struct{})}
	m.client = newChannel(m, 'C')
	m.server = newChannel(m, 'S')
	return m
}
func (m *mux) send(k byte, b []byte, a *net.UDPAddr) error {
	_, e := m.udp.WriteToUDP(wrap(m.key, m.role, k, b), a)
	return e
}
func (m *mux) getPeer() *net.UDPAddr { m.mu.RLock(); defer m.mu.RUnlock(); return m.peer }
func (m *mux) read() {
	defer m.close()
	b := make([]byte, 65535)
	for {
		n, a, e := m.udp.ReadFromUDP(b)
		if e != nil {
			return
		}
		k, p, ok := unwrap(m.key, m.role, b[:n])
		if !ok {
			continue
		}
		if k == 'N' && m.role == "host" && len(m.nomination) == 32 && bytes.Equal(p, m.nomination) && sameUDP(m.getPeer(), a) {
			_ = m.send('K', p, a)
			continue
		}
		if k == 'N' || k == 'K' {
			continue
		}
		if k == 'P' || k == 'A' {
			if len(p) != 0 {
				continue
			}
			m.mu.Lock()
			if m.peer == nil {
				m.peer = a
				close(m.found)
			}
			m.mu.Unlock()
			if k == 'P' {
				_ = m.send('A', nil, a)
			}
			continue
		}
		peer := m.getPeer()
		if peer == nil || peer.Port != a.Port || !peer.IP.Equal(a.IP) || peer.Zone != a.Zone {
			continue
		}
		c := m.client
		if k == 'C' {
			c = m.server
		}
		p = append([]byte(nil), p...)
		select {
		case c.in <- packet{p, a}:
		default:
		}
	}
}
func (m *mux) punch(ctx context.Context) {
	t := time.NewTicker(350 * time.Millisecond)
	defer t.Stop()
	for {
		_ = m.send('P', nil, m.target)
		if a := m.getPeer(); a != nil {
			_ = m.send('P', nil, a)
		}
		select {
		case <-t.C:
		case <-ctx.Done():
			return
		case <-m.done:
			return
		}
	}
}
func (m *mux) close() {
	m.once.Do(func() { close(m.done); m.udp.Close(); m.client.Close(); m.server.Close() })
}

type channel struct {
	m       *mux
	kind    byte
	in      chan packet
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	rd, wd  time.Time
	changed chan struct{}
}

func newChannel(m *mux, k byte) *channel {
	return &channel{m: m, kind: k, in: make(chan packet, 512), done: make(chan struct{}), changed: make(chan struct{})}
}
func (c *channel) ReadFrom(b []byte) (int, net.Addr, error) {
	for {
		c.mu.Lock()
		d, ch := c.rd, c.changed
		c.mu.Unlock()
		var t *time.Timer
		var tick <-chan time.Time
		if !d.IsZero() {
			t = time.NewTimer(time.Until(d))
			tick = t.C
		}
		select {
		case p := <-c.in:
			if t != nil {
				t.Stop()
			}
			return copy(b, p.data), p.addr, nil
		case <-c.done:
			if t != nil {
				t.Stop()
			}
			return 0, nil, net.ErrClosed
		case <-ch:
			if t != nil {
				t.Stop()
			}
			continue
		case <-tick:
			return 0, nil, os.ErrDeadlineExceeded
		}
	}
}
func (c *channel) WriteTo(b []byte, a net.Addr) (int, error) {
	select {
	case <-c.done:
		return 0, net.ErrClosed
	default:
	}
	c.mu.Lock()
	d := c.wd
	c.mu.Unlock()
	if !d.IsZero() && time.Now().After(d) {
		return 0, os.ErrDeadlineExceeded
	}
	u, ok := a.(*net.UDPAddr)
	if !ok {
		return 0, errors.New("Expected UDP endpoint")
	}
	if e := c.m.send(c.kind, b, u); e != nil {
		return 0, e
	}
	return len(b), nil
}
func (c *channel) Close() error        { c.once.Do(func() { close(c.done) }); return nil }
func (c *channel) LocalAddr() net.Addr { return c.m.udp.LocalAddr() }
func (c *channel) SetDeadline(d time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rd = d
	c.wd = d
	close(c.changed)
	c.changed = make(chan struct{})
	return nil
}
func (c *channel) SetReadDeadline(d time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rd = d
	close(c.changed)
	c.changed = make(chan struct{})
	return nil
}
func (c *channel) SetWriteDeadline(d time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wd = d
	return nil
}

var _ net.PacketConn = (*channel)(nil)
