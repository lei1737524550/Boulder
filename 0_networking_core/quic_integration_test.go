package main

// Unlike the offline control harness, this test runs real quic-go over two
// UDP sockets, the actual CL1 demultiplexer, CML2 pins and identity framing.
import (
	"context"
	"errors"
	quic "github.com/quic-go/quic-go"
	"io"
	"net"
	"testing"
	"time"
)

func TestQUICCompactBootstrap(t *testing.T) {
	hc, hcert := compactFixture(t, "host", []Candidate{{"192.168.1.2", 17801}})
	gc, gcert := compactFixture(t, "guest", []Candidate{{"192.168.1.3", 17801}})
	hCode, e := decode(compactCode(hc))
	if e != nil {
		t.Fatal(e)
	}
	gCode, e := decode(compactCode(gc))
	if e != nil {
		t.Fatal(e)
	}
	key, e := pairKey(hCode, gCode)
	if e != nil {
		t.Fatal(e)
	}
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
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	type result struct {
		s selectedPath
		e error
	}
	hr := make(chan result, 1)
	ca := Candidate{"127.0.0.1", a.LocalAddr().(*net.UDPAddr).Port}
	cb := Candidate{"127.0.0.1", b.LocalAddr().(*net.UDPAddr).Port}
	go func() {
		s, e := selectPath(ctx, []localPath{{u: a, family: 4}}, "host", key, []Candidate{cb}, 4*time.Second)
		hr <- result{s, e}
	}()
	g, e := selectPath(ctx, []localPath{{u: b, family: 4}}, "guest", key, []Candidate{ca}, 4*time.Second)
	h := <-hr
	if e != nil || h.e != nil {
		t.Fatal(e, h.e)
	}
	hm := newMux(a, "host", key, h.s.peer)
	hm.peer = h.s.peer
	hm.nomination = h.s.nomination
	close(hm.found)
	defer hm.close()
	go hm.read()
	gm := newMux(b, "guest", key, g.peer)
	gm.peer = g.peer
	close(gm.found)
	defer gm.close()
	go gm.read()
	ht := &quic.Transport{Conn: hm.server}
	defer ht.Close()
	gt := &quic.Transport{Conn: gm.client}
	defer gt.Close()
	l, e := ht.Listen(pinnedTLS(hcert, gCode, true), qconfig())
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	hp := helloIdentity{Profile: profileForTest("Host"), RoomID: randomID()}
	gp := helloIdentity{Profile: profileForTest("Guest")}
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept(ctx)
		if e != nil {
			done <- e
			return
		}
		defer c.CloseWithError(0, "test done")
		s, e := c.AcceptStream(ctx)
		if e != nil {
			done <- e
			return
		}
		defer s.Close()
		s.SetDeadline(time.Now().Add(5 * time.Second))
		cmd, e := readWord(s, 4)
		if e != nil || cmd != "HELO" {
			done <- errors.New("missing HELO")
			return
		}
		e = handshakeIdentity(s, true, hp, func(h helloIdentity) error {
			if h != gp {
				return errors.New("wrong guest")
			}
			return nil
		})
		if e != nil {
			done <- e
			return
		}
		if e = writeAll(s, []byte("OK")); e != nil {
			done <- e
			return
		}
		if cmd, e = readWord(s, 2); e != nil || cmd != "OK" {
			done <- errors.New("missing ACK")
			return
		}
		// Verify actual bidirectional payload after bootstrap. Keep the connection
		// alive until the client has received the response.
		buf := make([]byte, 4)
		if _, e = io.ReadFull(s, buf); e != nil {
			done <- e
			return
		}
		if e = writeAll(s, buf); e != nil {
			done <- e
			return
		}
		_, e = io.ReadFull(s, buf[:1])
		done <- e
	}()
	c, e := gt.Dial(ctx, g.peer, pinnedTLS(gcert, hCode, false), qconfig())
	if e != nil {
		t.Fatal(e)
	}
	defer c.CloseWithError(0, "test done")
	s, e := c.OpenStreamSync(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(5 * time.Second))
	if e = writeAll(s, []byte("HELO")); e != nil {
		t.Fatal(e)
	}
	if e = handshakeIdentity(s, false, gp, func(h helloIdentity) error {
		if h != hp {
			return errors.New("wrong host")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if v, e := readWord(s, 2); e != nil || v != "OK" {
		t.Fatal(v, e)
	}
	if e = writeAll(s, []byte("OKping")); e != nil {
		t.Fatal(e)
	}
	if v, e := readWord(s, 4); e != nil || v != "ping" {
		t.Fatal(v, e)
	}
	if e = writeAll(s, []byte("!")); e != nil {
		t.Fatal(e)
	}
	select {
	case e = <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
