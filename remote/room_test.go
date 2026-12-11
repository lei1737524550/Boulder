package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func profileForTest(name string) Identity { return Identity{randomID(), name} }
func TestRoomSlotsAndDelegation(t *testing.T) {
	a, b, c, e := profileForTest("Curious Atlas"), profileForTest("静谧 星辰"), profileForTest("Clever Luna"), profileForTest("Brave Orion")
	d := roomDisk{Version: 3, Role: "host", ID: randomID(), Profile: a}
	w := map[string]*roomWorker{}
	add := func(inviter, peer Identity) slotState {
		s, err := d.nextSlot(inviter.ID, 17801)
		if err != nil {
			t.Fatal(err)
		}
		d.Slots = append(d.Slots, s)
		if _, err = d.nextSlot(inviter.ID, 17801); err == nil {
			t.Fatal("duplicate pending invite allowed")
		}
		p := d.slot(s.ID)
		p.Peer = &peer
		p.Paired = true
		w[s.ID] = &roomWorker{ready: true}
		return *p
	}
	s1 := add(a, b)
	s2 := add(b, c)
	s3 := add(c, e)
	if s1.Port == s2.Port || s2.Port == s3.Port || s1.Port == s3.Port {
		t.Fatal("port reused")
	}
	if !d.duplicate(b.ID, s2.ID) || !d.duplicate(a.ID, s2.ID) || d.duplicate(c.ID, s2.ID) {
		t.Fatal("duplicate filter")
	}
	r := d.roster(w)
	if len(r.Members) != 4 || !r.Members[0].Host {
		t.Fatal(r)
	}
	for _, m := range r.Members {
		if m.ID == c.ID && m.Inviter != b.ID {
			t.Fatal(m)
		}
	}
	hue := memberColor(d.ID, c.ID)
	d.slot(s2.ID).Peer.Name = "新名字"
	if memberColor(d.ID, c.ID) != hue {
		t.Fatal("color changed")
	}
	w[s1.ID].ready = false
	r = d.roster(w)
	for _, m := range r.Members {
		if m.ID == b.ID && m.Connected || m.ID == c.ID && !m.Connected || m.ID == e.ID && !m.Connected {
			t.Fatal("disconnect isolation", m)
		}
	}
	d.Slots = d.Slots[1:]
	r = d.roster(w)
	if len(r.Members) != 3 || d.duplicate(b.ID, "") {
		t.Fatal("remove isolation")
	}
	s4, err := d.nextSlot(a.ID, 17801)
	if err != nil || s4.Port != s1.Port {
		t.Fatal(s4, err)
	}
}
func TestRoomIdentityAndCache(t *testing.T) {
	p := profileForTest("勇敢 Orion")
	if !validIdentity(p) || validIdentity(Identity{p.ID, ""}) || validIdentity(Identity{p.ID, "bad\nname"}) || validIdentity(Identity{p.ID, strings.Repeat("甲", 33)}) {
		t.Fatal("identity validation")
	}
	d := roomDisk{Version: 3, Role: "host", ID: randomID(), Profile: p}
	path := filepath.Join(t.TempDir(), "room.json")
	if e := persistRoom(path, d); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var recovered roomDisk
	if json.Unmarshal(b, &recovered) != nil || !validRoomDisk(recovered, "host") || recovered.Profile != p {
		t.Fatal(recovered)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0600 {
		t.Fatal("cache permissions")
	}
	c, _, e := newCode("host", "192.168.1.2", 17801)
	if e != nil {
		t.Fatal(e)
	}
	c.Identity = &p
	c.RoomID = d.ID
	c.InviteID = randomID()
	v, e := decode(encode(c))
	if e != nil || v.Identity == nil || *v.Identity != p || v.RoomID != d.ID {
		t.Fatal(v, e)
	}
}
func TestControlAcknowledgementAndRetry(t *testing.T) {
	a, b := newControlQueue(), newControlQueue()
	m := message("invite", nil)
	if !a.push(m) {
		t.Fatal("push")
	}
	f := a.frame()
	var raw bytes.Buffer
	if e := sendFrame(&raw, f); e != nil {
		t.Fatal(e)
	}
	incoming, e := readFrame(&raw)
	if e != nil {
		t.Fatal(e)
	}
	if got := b.receive(incoming, controlFrame{}); len(got) != 1 {
		t.Fatal(got)
	}
	if got := b.receive(incoming, controlFrame{}); len(got) != 0 {
		t.Fatal("duplicate delivered")
	}
	resp := b.frame()
	if got := a.receive(resp, f); len(got) != 0 {
		t.Fatal(got)
	}
	if len(a.frame().Messages) != 0 {
		t.Fatal("unacknowledged")
	}
	a.push(message("roster", 1))
	a.push(message("roster", 2))
	if len(a.frame().Messages) != 1 {
		t.Fatal("snapshot coalescing")
	}
	if _, e := readFrame(bytes.NewReader([]byte{255, 255, 255, 255})); e == nil {
		t.Fatal("oversize accepted")
	}
}

// Real UDP sockets and the production nomination / authenticated mux code.
// This intentionally does not claim that QUIC or the game server was exercised.
func TestThreeIndependentUDPSessions(t *testing.T) {
	type pair struct{ h, g *mux }
	pairs := make([]pair, 3)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	for i := range pairs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			h, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if e != nil {
				errs <- e
				return
			}
			g, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if e != nil {
				h.Close()
				errs <- e
				return
			}
			key := bytes.Repeat([]byte{byte(i + 1)}, 32)
			cand := func(u *net.UDPConn) Candidate { return Candidate{"127.0.0.1", u.LocalAddr().(*net.UDPAddr).Port} }
			type result struct {
				s selectedPath
				e error
			}
			ch := make(chan result, 1)
			go func() {
				s, e := selectPath(ctx, []localPath{{u: h, family: 4}}, "host", key, []Candidate{cand(g)}, 3*time.Second)
				ch <- result{s, e}
			}()
			gs, e := selectPath(ctx, []localPath{{u: g, family: 4}}, "guest", key, []Candidate{cand(h)}, 3*time.Second)
			hs := <-ch
			if e != nil || hs.e != nil {
				h.Close()
				g.Close()
				if e == nil {
					e = hs.e
				}
				errs <- e
				return
			}
			hm, gm := newMux(h, "host", key, hs.s.peer), newMux(g, "guest", key, gs.peer)
			hm.peer = hs.s.peer
			gm.peer = gs.peer
			hm.nomination = hs.s.nomination
			gm.nomination = gs.nomination
			close(hm.found)
			close(gm.found)
			go hm.read()
			go gm.read()
			pairs[i] = pair{hm, gm}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	for _, p := range pairs {
		defer p.h.close()
		defer p.g.close()
	}
	exchange := func(i int) {
		p := pairs[i]
		want := []byte{byte(i), 42}
		if _, e := p.g.client.WriteTo(want, p.g.getPeer()); e != nil {
			t.Fatal(e)
		}
		p.h.server.SetReadDeadline(time.Now().Add(time.Second))
		buf := make([]byte, 32)
		n, _, e := p.h.server.ReadFrom(buf)
		if e != nil || !bytes.Equal(buf[:n], want) {
			t.Fatal(i, e, buf[:n])
		}
	}
	for i := range pairs {
		exchange(i)
	}
	pairs[0].h.close()
	pairs[0].g.close()
	exchange(1)
	exchange(2)
}
