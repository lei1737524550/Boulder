package main

import (
	"context"
	"io"
	"sync"
	"time"
)

var workerControl = newControlQueue()

// Only one poll at a time; both QUIC directions may carry this stream.
var controlPollMu sync.Mutex

func workerControlServer(s io.ReadWriter) error {
	controlPollMu.Lock()
	defer controlPollMu.Unlock()
	f, e := readFrame(s)
	if e != nil {
		return e
	} // process inbound before preparing response so ACK can be sent immediately
	for _, m := range workerControl.receive(f, controlFrame{}) {
		emit("control", map[string]any{"event": m})
	}
	out := workerControl.frame()
	if e = sendFrame(s, out); e != nil {
		return e
	} // ACKs remain until a later poll; repeated ACKs are harmless
	workerControl.mu.Lock()
	for _, id := range out.Ack {
		delete(workerControl.ack, id)
	}
	workerControl.mu.Unlock()
	return nil
}
func workerControlClient(ctx context.Context, p *paths) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		for _, c := range p.list() {
			s, e := c.OpenStream()
			if e != nil {
				continue
			}
			s.SetDeadline(time.Now().Add(4 * time.Second))
			f := workerControl.frame()
			e = writeAll(s, []byte("CTRL"))
			if e == nil {
				e = sendFrame(s, f)
			}
			if e == nil {
				var r controlFrame
				r, e = readFrame(s)
				if e == nil {
					for _, m := range workerControl.receive(r, f) {
						emit("control", map[string]any{"event": m})
					}
				}
			}
			s.CancelRead(0)
			s.Close()
			if e == nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
