package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Identity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func validIdentity(p Identity) bool {
	b, e := hex.DecodeString(p.ID)
	if e != nil || len(b) != 16 || !utf8.ValidString(p.Name) || strings.TrimSpace(p.Name) != p.Name || utf8.RuneCountInString(p.Name) < 1 || utf8.RuneCountInString(p.Name) > 32 {
		return false
	}
	for _, r := range p.Name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func codeIdentity(c Code) Identity {
	if c.Identity != nil && validIdentity(*c.Identity) {
		return *c.Identity
	}
	h := sha256.Sum256([]byte(c.Nonce))
	return Identity{hex.EncodeToString(h[:16]), "Legacy player"}
}

type RoomMember struct {
	Identity
	Inviter        string `json:"inviter,omitempty"`
	Host           bool   `json:"host"`
	Connected      bool   `json:"connected"`
	Hue            int    `json:"hue"`
	RTT            *int64 `json:"rtt_ms,omitempty"`
	ConnectedSince int64  `json:"connected_since,omitempty"`
}
type RoomRoster struct {
	RoomID  string       `json:"room_id"`
	Members []RoomMember `json:"members"`
}

func memberColor(room, id string) int {
	h := sha256.Sum256([]byte(room + ":" + id))
	return (int(h[0])*256 + int(h[1])) % 360
}

type slotState struct {
	ID       string    `json:"id"`
	Port     int       `json:"port"`
	Inviter  string    `json:"inviter"`
	Peer     *Identity `json:"peer,omitempty"`
	Paired   bool      `json:"paired"`
	Code     string    `json:"code,omitempty"`
	PeerCode string    `json:"peer_code,omitempty"`
}
type roomDisk struct {
	Version int         `json:"version"`
	Role    string      `json:"role"`
	ID      string      `json:"id"`
	Profile Identity    `json:"profile"`
	Slots   []slotState `json:"slots"`
	Host    *Identity   `json:"host,omitempty"`
}
type roomOptions struct {
	role, address, networks, state     string
	port, gamePort, localPort, timeout int
	discover, resume                   bool
	profile                            Identity
}
type workerEvent struct {
	slot    string
	data    map[string]json.RawMessage
	stopped bool
	err     error
}
type roomWorker struct {
	cmd            *exec.Cmd
	in             io.WriteCloser
	ready          bool
	starting       bool
	lastError      string
	rtt            *int64
	connectedSince int64
	done           chan struct{}
}

func (w *roomWorker) send(v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return writeAll(w.in, append(b, '\n'))
}
func (w *roomWorker) code(s string) error { return writeAll(w.in, []byte(s+"\n")) }
func (w *roomWorker) stop() {
	if w.in != nil {
		_ = w.in.Close()
	}
	if w.cmd != nil && w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
	if w.done != nil {
		select {
		case <-w.done:
		case <-time.After(500 * time.Millisecond):
		}
	}
}
func rawString(m map[string]json.RawMessage, k string) string {
	var s string
	_ = json.Unmarshal(m[k], &s)
	return s
}
func rawValue[T any](m map[string]json.RawMessage, k string) T {
	var v T
	_ = json.Unmarshal(m[k], &v)
	return v
}
func persistRoom(path string, d roomDisk) error {
	if path == "" {
		return nil
	}
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".room-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if e = f.Chmod(0600); e != nil {
		return e
	}
	if _, e = f.Write(b); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (d *roomDisk) slot(id string) *slotState {
	for i := range d.Slots {
		if d.Slots[i].ID == id {
			return &d.Slots[i]
		}
	}
	return nil
}
func (d *roomDisk) pending(inviter string) *slotState {
	for i := range d.Slots {
		if !d.Slots[i].Paired && d.Slots[i].Inviter == inviter {
			return &d.Slots[i]
		}
	}
	return nil
}
func (d *roomDisk) duplicate(id, except string) bool {
	if id == d.Profile.ID {
		return true
	}
	for _, s := range d.Slots {
		if s.ID != except && s.Peer != nil && s.Peer.ID == id {
			return true
		}
	}
	return false
}
func (d *roomDisk) roster(workers map[string]*roomWorker) RoomRoster {
	r := RoomRoster{RoomID: d.ID}
	r.Members = append(r.Members, RoomMember{Identity: d.Profile, Host: true, Connected: true, Hue: memberColor(d.ID, d.Profile.ID)})
	for _, s := range d.Slots {
		if !s.Paired || s.Peer == nil {
			continue
		}
		w := workers[s.ID]
		m := RoomMember{Identity: *s.Peer, Inviter: s.Inviter, Connected: w != nil && w.ready, Hue: memberColor(d.ID, s.Peer.ID)}
		if m.Connected {
			m.RTT = w.rtt
			m.ConnectedSince = w.connectedSince
		}
		r.Members = append(r.Members, m)
	}
	sort.Slice(r.Members[1:], func(i, j int) bool { return r.Members[1+i].ID < r.Members[1+j].ID })
	return r
}
func (d *roomDisk) nextSlot(inviter string, base int) (slotState, error) {
	if len(d.Slots) >= maxRoomMembers-1 {
		return slotState{}, errors.New("Room capacity reached")
	}
	if d.pending(inviter) != nil {
		return slotState{}, errors.New("Finish the pending invitation first")
	}
	for p := base; p < base+maxRoomMembers-1 && p <= 65535; p++ {
		used := false
		for _, s := range d.Slots {
			if s.Port == p {
				used = true
			}
		}
		if !used {
			return slotState{ID: randomID(), Port: p, Inviter: inviter}, nil
		}
	}
	return slotState{}, errors.New("No free room port")
}
func validRoomDisk(d roomDisk, role string) bool {
	if d.Version != 3 || d.Role != role || !validIdentity(d.Profile) || len(d.Slots) > maxRoomMembers-1 || len(d.ID) != 32 {
		return false
	}
	seen := map[string]bool{}
	ports := map[int]bool{}
	for _, s := range d.Slots {
		b, e := hex.DecodeString(s.ID)
		if e != nil || len(b) != 16 || seen[s.ID] || ports[s.Port] || s.Port < 1 || s.Port > 65535 || s.Paired && s.Peer == nil || s.Peer != nil && !validIdentity(*s.Peer) {
			return false
		}
		seen[s.ID] = true
		ports[s.Port] = true
	}
	return role != "guest" || len(d.Slots) == 1
}
func runRoom(ctx context.Context, o roomOptions, lines <-chan string) error {
	if o.state == "" {
		return errors.New("Room engine requires a private --state path")
	}
	if !validIdentity(o.profile) {
		return errors.New("Missing or invalid user identity")
	}
	d := roomDisk{Version: 3, Role: o.role, ID: randomID(), Profile: o.profile}
	dir := o.state + ".room"
	if o.resume {
		b, e := os.ReadFile(o.state)
		if e != nil {
			return e
		}
		if len(b) > 1024*1024 || json.Unmarshal(b, &d) != nil || !validRoomDisk(d, o.role) {
			return errors.New("Old or invalid room cache; disconnect and exchange new codes")
		}
		if d.Profile.ID != o.profile.ID {
			return errors.New("Room identity mismatch")
		}
		d.Profile = o.profile
	} else {
		if e := os.RemoveAll(dir); e != nil {
			return e
		}
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	if e := os.Chmod(dir, 0700); e != nil {
		return e
	}
	events := make(chan workerEvent, 128)
	workers := map[string]*roomWorker{}
	defer func() {
		for _, w := range workers {
			w.stop()
		}
	}()
	save := func() error { return persistRoom(o.state, d) }
	workerFile := func(id string) string { return filepath.Join(dir, id+".json") }
	start := func(s slotState, resume bool) error {
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		args := []string{"--worker", "--user-id", d.Profile.ID, "--username", d.Profile.Name, "--role", o.role, "--udp-port", strconv.Itoa(s.Port), "--game-port", strconv.Itoa(o.gamePort), "--local-port", strconv.Itoa(o.localPort), "--timeout", strconv.Itoa(o.timeout), "--state", workerFile(s.ID)}
		if o.role == "host" {
			args = append(args, "--room-id", d.ID)
		}
		if o.address != "" {
			args = append(args, "--address", o.address)
		}
		if o.networks != "" {
			args = append(args, "--networks", o.networks)
		}
		if o.discover && o.role == "guest" {
			args = append(args, "--discover")
		}
		if resume {
			args = append(args, "--resume")
		}
		cmd := exec.Command(exe, args...)
		in, e := cmd.StdinPipe()
		if e != nil {
			return e
		}
		out, e := cmd.StdoutPipe()
		if e != nil {
			return e
		}
		cmd.Stderr = os.Stderr
		if e = cmd.Start(); e != nil {
			return e
		}
		done := make(chan struct{})
		workers[s.ID] = &roomWorker{cmd: cmd, in: in, starting: true, done: done}
		go func(id string) {
			scan := bufio.NewScanner(out)
			scan.Buffer(make([]byte, 4096), controlLimit*2)
			for scan.Scan() {
				var m map[string]json.RawMessage
				if json.Unmarshal(scan.Bytes(), &m) == nil {
					select {
					case events <- workerEvent{slot: id, data: m}:
					case <-ctx.Done():
						return
					}
				}
			}
			err := cmd.Wait()
			close(done)
			select {
			case events <- workerEvent{slot: id, stopped: true, err: err}:
			case <-ctx.Done():
			}
		}(s.ID)
		return nil
	}
	sendTo := func(id, typ string, v any) bool {
		for _, s := range d.Slots {
			if s.Peer != nil && s.Peer.ID == id && s.Paired {
				if w := workers[s.ID]; w != nil && w.ready {
					return w.send(message(typ, v)) == nil
				}
			}
		}
		return false
	}
	guestSend := func(typ string, v any) bool {
		if len(d.Slots) != 1 {
			return false
		}
		w := workers[d.Slots[0].ID]
		return w != nil && w.ready && w.send(message(typ, v)) == nil
	}
	var currentCode string
	var guestInvite bool
	var guestRoster RoomRoster
	var accepted uint64
	var guestBusy bool
	modernHost := false
	if o.role == "guest" && len(d.Slots) == 1 && d.Slots[0].PeerCode != "" {
		if c, e := decode(d.Slots[0].PeerCode); e == nil {
			modernHost = c.V == 2
		}
	}
	publish := func() {
		var r RoomRoster
		if o.role == "host" {
			r = d.roster(workers)
			for _, s := range d.Slots {
				if w := workers[s.ID]; s.Paired && w != nil && w.ready {
					_ = w.send(message("roster", r))
				}
			}
		} else {
			r = guestRoster
			if len(r.Members) == 0 {
				r = RoomRoster{RoomID: d.ID, Members: []RoomMember{{Identity: d.Profile, Hue: memberColor(d.ID, d.Profile.ID)}}}
				if d.Host != nil && len(d.Slots) == 1 && workers[d.Slots[0].ID] != nil && workers[d.Slots[0].ID].ready {
					r.Members = []RoomMember{{Identity: *d.Host, Host: true, Connected: true, Hue: memberColor(d.ID, d.Host.ID)}, {Identity: d.Profile, Inviter: d.Host.ID, Connected: true, Hue: memberColor(d.ID, d.Profile.ID)}}
				}
			}
		}
		emit("roster", map[string]any{"room": r})
	}
	hostReady := func() bool {
		for _, s := range d.Slots {
			if s.Paired && workers[s.ID] != nil && workers[s.ID].ready {
				return true
			}
		}
		return false
	}
	hostState := func() {
		pending := d.pending(d.Profile.ID)
		waiting := pending != nil && pending.Code != "" && pending.Peer == nil && workers[pending.ID] != nil && !workers[pending.ID].starting
		ph := "exchange"
		if hostReady() {
			ph = "ready"
		} else if pending == nil && len(d.Slots) > 0 {
			ph = "reconnecting"
		}
		if pending != nil && pending.Peer != nil && !hostReady() {
			ph = "connecting"
		}
		emit("roomstate", map[string]any{"phase": ph, "waiting": waiting, "canInvite": pending == nil && len(d.Slots) < maxRoomMembers-1, "code": currentCode, "accepted": accepted})
	}
	guestState := func(ph string, waiting bool) {
		emit("roomstate", map[string]any{"phase": ph, "waiting": waiting, "canInvite": ph == "ready" && modernHost && !guestInvite && !guestBusy, "code": currentCode, "accepted": accepted, "inviting": guestInvite})
	}
	create := func(inviter string) error {
		s, e := d.nextSlot(inviter, o.port)
		if e != nil {
			return e
		}
		d.Slots = append(d.Slots, s)
		if e = save(); e != nil {
			return e
		}
		if e = start(s, false); e != nil {
			d.Slots = d.Slots[:len(d.Slots)-1]
			_ = save()
			return e
		}
		return nil
	}
	remove := func(id string) {
		if w := workers[id]; w != nil {
			w.stop()
			delete(workers, id)
		}
		for i, s := range d.Slots {
			if s.ID == id {
				d.Slots = append(d.Slots[:i], d.Slots[i+1:]...)
				break
			}
		}
		_ = os.Remove(workerFile(id))
		_ = save()
	}
	// Initial or restored workers. An invitation always owns its own credential and UDP port.
	if len(d.Slots) == 0 {
		if o.role == "host" {
			if e := create(d.Profile.ID); e != nil {
				return e
			}
		} else {
			s := slotState{ID: randomID(), Port: o.port}
			d.Slots = []slotState{s}
			if e := save(); e != nil {
				return e
			}
			if e := start(s, false); e != nil {
				return e
			}
		}
	} else {
		for _, s := range d.Slots {
			_, e := os.Stat(workerFile(s.ID))
			if e = start(s, e == nil); e != nil {
				return e
			}
		}
	}
	if e := save(); e != nil {
		return e
	}
	publish()
	submit := func(s *slotState, code string) error {
		if s == nil || s.Paired || s.Peer != nil {
			return errors.New("No unused invitation; generate a new code")
		}
		peer, e := decode(code)
		if e != nil {
			return e
		}
		if peer.V != 2 || peer.Role == o.role || len(peer.Candidates) == 0 {
			return errors.New("Invalid opposite-role credential")
		}
		p := codeIdentity(peer)
		if d.duplicate(p.ID, s.ID) {
			return errors.New("Member already exists")
		}
		for _, old := range d.Slots {
			if old.ID != s.ID && old.PeerCode != "" {
				if c, err := decode(old.PeerCode); err == nil && c.Nonce == peer.Nonce {
					return errors.New("Member already exists")
				}
			}
		}
		if o.role == "guest" {
			modernHost = true
		}
		w := workers[s.ID]
		if w == nil {
			return errors.New("Invitation engine unavailable")
		}
		s.Peer = &p
		s.PeerCode = code
		if e = save(); e != nil {
			s.Peer = nil
			s.PeerCode = ""
			return e
		}
		if e = w.code(code); e != nil {
			s.Peer = nil
			s.PeerCode = ""
			_ = save()
			return e
		}
		return nil
	}
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			publish()
		case line, ok := <-lines:
			if !ok {
				return nil
			}
			var req struct {
				Op   string `json:"op"`
				Code string `json:"code"`
				Name string `json:"name"`
			}
			if strings.HasPrefix(line, "{") {
				if json.Unmarshal([]byte(line), &req) != nil {
					continue
				}
			} else {
				req.Op = "peer"
				req.Code = line
			}
			var e error
			switch req.Op {
			case "stop":
				if o.role == "guest" {
					guestSend("leave", nil)
				} else {
					for _, s := range d.Slots {
						if s.Peer != nil {
							sendTo(s.Peer.ID, "closed", nil)
						}
					}
				}
				time.Sleep(1400 * time.Millisecond)
				_ = os.Remove(o.state)
				_ = os.RemoveAll(dir)
				return nil
			case "invite":
				if o.role == "host" {
					if d.pending(d.Profile.ID) != nil {
						e = errors.New("Finish the pending invitation first")
					} else {
						e = create(d.Profile.ID)
						if e == nil {
							currentCode = ""
							hostState()
						}
					}
				} else if guestInvite || guestBusy {
					e = errors.New("Invitation already pending")
				} else if !guestSend("invite", nil) {
					e = errors.New("Host not connected")
				} else {
					guestBusy = true
					guestState("ready", false)
				}
			case "peer":
				if o.role == "host" {
					e = submit(d.pending(d.Profile.ID), req.Code)
					if e == nil {
						hostState()
					}
				} else if guestInvite {
					if guestBusy {
						e = errors.New("Invitation processing")
					} else if !guestSend("submit", req.Code) {
						e = errors.New("Host not connected")
					} else {
						guestBusy = true
						guestState("ready", false)
					}
				} else if len(d.Slots) == 1 {
					e = submit(&d.Slots[0], req.Code)
					if e == nil {
						guestState("connecting", false)
					}
				}
			case "rename":
				p := Identity{d.Profile.ID, strings.TrimSpace(req.Name)}
				if !validIdentity(p) {
					e = errors.New("Invalid username")
				} else {
					d.Profile = p
					e = save()
					if o.role == "guest" {
						guestSend("rename", p.Name)
					}
					publish()
				}
			default:
				e = errors.New("Unknown room operation")
			}
			if e != nil {
				report("ERROR", e.Error())
				if o.role == "host" {
					hostState()
				} else if len(d.Slots) == 1 {
					s := d.Slots[0]
					w := workers[s.ID]
					if w != nil && w.ready {
						guestState("ready", guestInvite && !guestBusy)
					} else {
						guestState("exchange", w != nil && !w.starting && s.Peer == nil)
					}
				}
			}
		case ev := <-events:
			s := d.slot(ev.slot)
			if s == nil {
				continue
			}
			w := workers[ev.slot]
			if w == nil {
				continue
			}
			if ev.stopped {
				delete(workers, ev.slot)
				if s.Paired {
					if o.role == "guest" {
						if w.lastError != "" {
							return errors.New(w.lastError)
						}
						return errors.New("Session ended; disconnect and exchange new codes")
					}
					if w.lastError != "" {
						report("ERROR", w.lastError)
					} else {
						report("ERROR", "Member session ended")
					}
					remove(s.ID)
					hostState()
					publish()
					continue
				} // keep original credential and allow retry after failed probe
				msg := "Connection failed; retry the same credential"
				if w.lastError != "" {
					msg = w.lastError
				} else if ev.err != nil {
					msg += " (" + ev.err.Error() + ")"
				}
				if strings.Contains(msg, errNetworkChanged.Error()) {
					if o.role == "guest" {
						return errors.New(msg)
					}
					inv := s.Inviter
					remove(s.ID)
					if inv == d.Profile.ID {
						currentCode = ""
					} else {
						sendTo(inv, "invite_result", map[string]any{"ok": false, "message": msg, "reset": true})
					}
					hostState()
					report("ERROR", msg)
					continue
				}
				report("ERROR", msg)
				if o.role == "host" && s.Inviter != d.Profile.ID {
					sendTo(s.Inviter, "invite_result", map[string]any{"ok": false, "message": msg})
				}
				saved, e := loadSaved(workerFile(s.ID))
				if e == nil {
					saved.Peer = nil
					saved.Established = false
					e = saved.save(workerFile(s.ID))
				}
				s.Peer = nil
				s.PeerCode = ""
				_ = save()
				if e == nil {
					e = start(*s, true)
				}
				if e != nil {
					if o.role == "host" {
						inv := s.Inviter
						remove(s.ID)
						if inv != d.Profile.ID {
							sendTo(inv, "invite_result", map[string]any{"ok": false, "message": e.Error(), "reset": true})
						} else {
							currentCode = ""
						}
						hostState()
					} else {
						return e
					}
					report("ERROR", e.Error())
				}
				continue
			}
			kind := rawString(ev.data, "kind")
			ph := rawString(ev.data, "phase")
			msg := rawString(ev.data, "message")
			switch kind {
			case "code":
				c, e := decode(rawString(ev.data, "code"))
				if e != nil {
					report("ERROR", e.Error())
					continue
				}
				if c.V != 2 {
					report("ERROR", "CML2 required")
					continue
				}
				s.Code = compactCode(c)
				_ = save()
				if o.role == "host" {
					if !s.Paired {
						if s.Inviter == d.Profile.ID {
							currentCode = s.Code
							hostState()
						}
					}
				} else if !guestInvite {
					currentCode = s.Code
					guestState("exchange", !s.Paired && s.Peer == nil)
				}
			case "input":
				w.starting = false
				if o.role == "host" {
					if s.Inviter == d.Profile.ID {
						hostState()
					} else if s.Code != "" {
						sendTo(s.Inviter, "invite_code", s.Code)
					}
				} else if !s.Paired {
					guestState("exchange", true)
				}
			case "identity":
				h := rawValue[helloIdentity](ev.data, "identity")
				valid := validIdentity(h.Profile) && !d.duplicate(h.Profile.ID, s.ID)
				if s.Paired && s.Peer != nil && s.Peer.ID != h.Profile.ID {
					valid = false
				}
				if o.role == "guest" {
					b, e := hex.DecodeString(h.RoomID)
					valid = valid && e == nil && len(b) == 16
					if s.Paired && d.ID != h.RoomID {
						valid = false
					}
				} else {
					valid = valid && h.RoomID == ""
				}
				if valid {
					s.Peer = &h.Profile
					if o.role == "guest" {
						d.Host = &h.Profile
						d.ID = h.RoomID
						modernHost = true
					}
					if e := save(); e != nil {
						valid = false
						report("ERROR", e.Error())
					}
				}
				if !valid {
					report("ERROR", "Duplicate or invalid authenticated member identity")
				}
				_ = w.send(message("identity_accept", valid))
			case "metrics":
				rtt := rawValue[int64](ev.data, "rtt_ms")
				if w.ready && rtt > 0 && rtt <= 60000 {
					w.rtt = &rtt
				}
			case "phase":
				if ph == "ready" {
					if !w.ready {
						w.connectedSince = time.Now().Unix()
						w.rtt = nil
					}
					was := s.Paired
					w.ready = true
					w.lastError = ""
					w.starting = false
					s.Paired = true
					_ = save()
					if o.role == "host" {
						if !was {
							if s.Inviter == d.Profile.ID {
								accepted++
								currentCode = ""
							} else {
								sendTo(s.Inviter, "invite_result", map[string]any{"ok": true})
							}
						}
						hostState()
						publish()
					} else {
						if !was {
							accepted++
						}
						guestState("ready", guestInvite && !guestBusy)
						guestSend("rename", d.Profile.Name)
						publish()
					}
					report("OK", msg)
				} else if ph == "reconnecting" {
					w.ready = false
					w.rtt = nil
					w.connectedSince = 0
					if o.role == "host" {
						hostState()
						publish()
					} else {
						guestState("reconnecting", false)
						guestRoster = RoomRoster{}
						publish()
					}
				} else if ph == "error" {
					w.lastError = msg
					report("ERROR", msg)
				} else if o.role == "guest" {
					guestState(ph, false)
					if msg != "" {
						report("INFO", msg)
					}
				} else if !hostReady() && ph == "connecting" {
					hostState()
					if msg != "" {
						report("INFO", msg)
					}
				}
			case "status":
				if rawString(ev.data, "level") == "ERROR" {
					w.lastError = msg
				}
				report(rawString(ev.data, "level"), msg)
			case "control":
				m := rawValue[controlMessage](ev.data, "event")
				if !s.Paired || !w.ready {
					continue
				}
				if o.role == "host" && s.Peer != nil {
					who := s.Peer.ID
					switch m.Type {
					case "invite":
						if p := d.pending(who); p != nil {
							if p.Code != "" && p.Peer == nil {
								sendTo(who, "invite_code", p.Code)
							} else if p.Peer != nil {
								sendTo(who, "invite_result", map[string]any{"ok": false, "message": "Invitation is already connecting"})
							}
						} else if e := create(who); e != nil {
							sendTo(who, "invite_result", map[string]any{"ok": false, "message": e.Error()})
						}
					case "submit":
						var code string
						_ = json.Unmarshal(m.Data, &code)
						if e := submit(d.pending(who), code); e != nil {
							sendTo(who, "invite_result", map[string]any{"ok": false, "message": e.Error()})
						}
					case "rename":
						var name string
						_ = json.Unmarshal(m.Data, &name)
						p := Identity{who, strings.TrimSpace(name)}
						if validIdentity(p) {
							s.Peer = &p
							_ = save()
							publish()
						}
					case "leave":
						if p := d.pending(who); p != nil {
							remove(p.ID)
						}
						remove(ev.slot)
						publish()
						hostState()
					}
				} else if o.role == "guest" {
					switch m.Type {
					case "roster":
						var r RoomRoster
						if json.Unmarshal(m.Data, &r) == nil && len(r.Members) > 0 && len(r.Members) <= maxRoomMembers && r.Members[0].Host && d.Host != nil && r.Members[0].ID == d.Host.ID {
							guestRoster = r
							publish()
						}
					case "invite_code":
						var code string
						_ = json.Unmarshal(m.Data, &code)
						if c, e := decode(code); e == nil && c.V == 2 && c.Role == "host" && d.Host != nil {
							currentCode = code
							guestInvite = true
							guestBusy = false
							guestState("ready", true)
						}
					case "invite_result":
						var r struct {
							Ok      bool   `json:"ok"`
							Message string `json:"message"`
							Reset   bool   `json:"reset"`
						}
						_ = json.Unmarshal(m.Data, &r)
						guestBusy = false
						if r.Ok {
							guestInvite = false
							currentCode = s.Code
							accepted++
						} else {
							if r.Reset {
								guestInvite = false
								currentCode = s.Code
							}
							report("ERROR", r.Message)
						}
						guestState("ready", guestInvite)
					case "closed":
						_ = os.Remove(o.state)
						_ = os.RemoveAll(dir)
						return errors.New("Host closed the room")
					}
				}
			}
		}
	}
}
