package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"
)

type helloIdentity struct {
	Profile Identity `json:"profile"`
	RoomID  string   `json:"room_id,omitempty"`
}

var workerProfile helloIdentity
var identityMu sync.Mutex
var admitted *helloIdentity
var identityReply = make(chan bool, 1)

func exchangeIdentity(ctx context.Context, s io.ReadWriter, server bool) error {
	return handshakeIdentity(s, server, workerProfile, func(h helloIdentity) error {
		identityMu.Lock()
		defer identityMu.Unlock()
		if admitted != nil {
			if admitted.Profile.ID != h.Profile.ID || admitted.RoomID != h.RoomID {
				return errors.New("Peer identity changed")
			}
			return nil
		}
		emit("identity", map[string]any{"identity": h})
		select {
		case ok := <-identityReply:
			if !ok {
				return errors.New("Peer identity rejected")
			}
			admitted = &h
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(8 * time.Second):
			return errors.New("Identity approval timed out")
		}
	})
}

// Shared by both QUIC directions and the transport-level regression test.
func handshakeIdentity(s io.ReadWriter, server bool, local helloIdentity, approve func(helloIdentity) error) error {
	send := func() error {
		return sendFrame(s, controlFrame{Messages: []controlMessage{message("identity", local)}})
	}
	receive := func() (helloIdentity, error) {
		var h helloIdentity
		f, e := readFrame(s)
		if e != nil {
			return h, e
		}
		if len(f.Messages) != 1 || f.Messages[0].Type != "identity" || json.Unmarshal(f.Messages[0].Data, &h) != nil || !validIdentity(h.Profile) {
			return h, errors.New("Invalid authenticated identity")
		}
		return h, nil
	}
	var h helloIdentity
	var e error
	if server {
		h, e = receive()
		if e == nil {
			e = send()
		}
	} else {
		e = send()
		if e == nil {
			h, e = receive()
		}
	}
	if e != nil {
		return e
	}
	return approve(h)
}
