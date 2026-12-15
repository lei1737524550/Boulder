package main

// Control streams extend CML1 without altering the existing UDP envelope or JOIN streams.
import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

const controlLimit = 128 * 1024
const maxRoomMembers = 16 // includes the host; actual Terraria world limit may be lower

type controlMessage struct {
	ID   string          `json:"id"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}
type controlFrame struct {
	Messages []controlMessage `json:"messages,omitempty"`
	Ack      []string         `json:"ack,omitempty"`
}
type controlQueue struct {
	mu      sync.Mutex
	pending []controlMessage
	ack     map[string]bool
	seen    map[string]bool
}

func newControlQueue() *controlQueue {
	return &controlQueue{ack: map[string]bool{}, seen: map[string]bool{}}
}
func randomID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func message(typ string, v any) controlMessage {
	b, _ := json.Marshal(v)
	return controlMessage{randomID(), typ, b}
}
func (q *controlQueue) push(m controlMessage) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if m.Type == "roster" {
		for i := len(q.pending) - 1; i >= 0; i-- {
			if q.pending[i].Type == "roster" {
				q.pending = append(q.pending[:i], q.pending[i+1:]...)
			}
		}
	}
	if len(q.pending) >= 64 {
		return false
	}
	q.pending = append(q.pending, m)
	return true
}
func (q *controlQueue) frame() controlFrame {
	q.mu.Lock()
	defer q.mu.Unlock()
	f := controlFrame{}
	n := 0
	for _, m := range q.pending {
		if n+len(m.Data) > controlLimit/2 || len(f.Messages) >= 16 {
			break
		}
		n += len(m.Data)
		f.Messages = append(f.Messages, m)
	}
	for id := range q.ack {
		if len(f.Ack) >= 128 {
			break
		}
		f.Ack = append(f.Ack, id)
	}
	return f
}
func (q *controlQueue) receive(f controlFrame, sent controlFrame) []controlMessage {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, id := range sent.Ack {
		delete(q.ack, id)
	}
	a := map[string]bool{}
	for _, id := range f.Ack {
		a[id] = true
	}
	keep := q.pending[:0]
	for _, m := range q.pending {
		if !a[m.ID] {
			keep = append(keep, m)
		}
	}
	q.pending = keep
	var fresh []controlMessage
	for _, m := range f.Messages {
		if len(m.ID) != 32 || len(m.Type) > 32 || len(m.Data) > controlLimit/2 {
			continue
		}
		if len(q.ack) < 4096 {
			q.ack[m.ID] = true
		}
		if q.seen[m.ID] {
			continue
		}
		if len(q.seen) >= 65536 {
			continue
		}
		q.seen[m.ID] = true
		fresh = append(fresh, m)
	}
	return fresh
}
func sendFrame(w io.Writer, f controlFrame) error {
	b, e := json.Marshal(f)
	if e != nil {
		return e
	}
	if len(b) > controlLimit {
		return errors.New("Control frame too large")
	}
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], uint32(len(b)))
	if e = writeAll(w, h[:]); e != nil {
		return e
	}
	return writeAll(w, b)
}
func readFrame(r io.Reader) (controlFrame, error) {
	var f controlFrame
	var h [4]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return f, e
	}
	n := binary.BigEndian.Uint32(h[:])
	if n == 0 || n > controlLimit {
		return f, errors.New("Invalid control length")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return f, e
	}
	e := json.Unmarshal(b, &f)
	if len(f.Messages) > 16 || len(f.Ack) > 128 {
		return f, errors.New("Invalid control frame")
	}
	return f, e
}

func writeAll(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, e := w.Write(b)
		if e != nil {
			return e
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	return nil
}
