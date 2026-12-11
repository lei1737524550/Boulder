package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	quic "github.com/quic-go/quic-go"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var outMu sync.Mutex
var workerReady atomic.Bool

func emit(kind string, fields map[string]any) {
	outMu.Lock()
	defer outMu.Unlock()
	fields["kind"] = kind
	_ = json.NewEncoder(os.Stdout).Encode(fields)
}
func report(level, msg string) { emit("status", map[string]any{"level": level, "message": msg}) }
func phase(p, msg string)      { emit("phase", map[string]any{"phase": p, "message": msg}) }
func qconfig() *quic.Config {
	return &quic.Config{HandshakeIdleTimeout: 25 * time.Second, MaxIdleTimeout: 30 * time.Second, KeepAlivePeriod: 5 * time.Second, InitialPacketSize: 1200, DisablePathMTUDiscovery: true, MaxIncomingStreams: 16, MaxIncomingUniStreams: -1}
}

type paths struct {
	mu       sync.Mutex
	ready    []*quic.Conn
	changed  chan struct{}
	failures []string
}

func newPaths() *paths { return &paths{changed: make(chan struct{}, 1)} }
func (p *paths) notify() {
	select {
	case p.changed <- struct{}{}:
	default:
	}
}
func (p *paths) add(c *quic.Conn) {
	p.mu.Lock()
	p.ready = append(p.ready, c)
	p.mu.Unlock()
	p.notify()
	go func() { <-c.Context().Done(); p.remove(c) }()
}
func (p *paths) remove(c *quic.Conn) {
	p.mu.Lock()
	for i, x := range p.ready {
		if x == c {
			p.ready = append(p.ready[:i], p.ready[i+1:]...)
			break
		}
	}
	p.mu.Unlock()
	p.notify()
}
func (p *paths) list() []*quic.Conn {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]*quic.Conn(nil), p.ready...)
}
func (p *paths) failed(stage string, err error) {
	if err == nil {
		return
	}
	msg := stage + ": " + err.Error()
	p.mu.Lock()
	if len(p.failures) < 8 {
		p.failures = append(p.failures, msg)
	}
	p.mu.Unlock()
	report("INFO", msg)
}
func (p *paths) failureDetail() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.failures) == 0 {
		return "no QUIC identity handshake completed"
	}
	return strings.Join(p.failures, " | ")
}
func (p *paths) close() {
	for _, c := range p.list() {
		c.CloseWithError(0, "session closed")
	}
}
func readWord(s *quic.Stream, n int) (string, error) {
	b := make([]byte, n)
	_, e := io.ReadFull(s, b)
	return string(b), e
}
func bridge(ctx context.Context, t *net.TCPConn, s *quic.Stream) {
	defer t.Close()
	defer s.CancelRead(0)
	defer s.Close()
	done := make(chan error, 2)
	go func() { _, e := io.Copy(s, t); s.Close(); done <- e }()
	go func() { _, e := io.Copy(t, s); t.CloseWrite(); done <- e }()
	for i := 0; i < 2; i++ {
		select {
		case e := <-done:
			if e != nil {
				t.Close()
				s.CancelRead(0)
				s.CancelWrite(0)
				return
			}
		case <-ctx.Done():
			t.Close()
			s.CancelRead(0)
			s.CancelWrite(0)
			return
		}
	}
}
func incoming(ctx context.Context, c *quic.Conn, server bool, role string, p *paths, gamePort int, busy chan struct{}) {
	for {
		s, e := c.AcceptStream(ctx)
		if e != nil {
			return
		}
		go func(s *quic.Stream) {
			defer s.Close()
			defer s.CancelRead(0)
			s.SetDeadline(time.Now().Add(20 * time.Second))
			cmd, e := readWord(s, 4)
			if e != nil {
				return
			}
			if cmd == "HELO" && server {
				if e := exchangeIdentity(ctx, s, true); e != nil {
					p.failed("Incoming identity handshake", e)
					return
				}
				if e := writeAll(s, []byte("OK")); e != nil {
					p.failed("Incoming HELO response", e)
					return
				}
				if ack, e := readWord(s, 2); e != nil || ack != "OK" {
					if e == nil {
						e = errors.New("Invalid HELO acknowledgement")
					}
					p.failed("Incoming HELO acknowledgement", e)
					return
				}
				s.SetDeadline(time.Time{})
				p.add(c)
				report("OK", "Incoming QUIC path ready")
				defer p.remove(c)
				var b [1]byte
				_, _ = s.Read(b[:])
				return
			}
			if cmd == "CTRL" && role == "host" && workerReady.Load() {
				_ = workerControlServer(s)
				return
			}
			if cmd != "JOIN" || role != "host" || !workerReady.Load() {
				_ = writeAll(s, []byte("NO"))
				return
			}
			select {
			case busy <- struct{}{}:
				defer func() { <-busy }()
			default:
				_ = writeAll(s, []byte("NO"))
				return
			}
			conn, e := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", gamePort), 5*time.Second)
			if e != nil {
				report("ERROR", "Terraria host not ready")
				_ = writeAll(s, []byte("NO"))
				return
			}
			t := conn.(*net.TCPConn)
			if e = writeAll(s, []byte("OK")); e != nil {
				t.Close()
				return
			}
			s.SetDeadline(time.Time{})
			report("OK", "Game bridge connected")
			bridge(ctx, t, s)
		}(s)
	}
}
func dial(ctx context.Context, m *mux, peer Code, cert tls.Certificate, p *paths, role string, gamePort int, busy chan struct{}) {
	cfg := pinnedTLS(cert, peer, false)
	dctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	tr := &quic.Transport{Conn: m.client}
	defer tr.Close()
	c, e := tr.Dial(dctx, m.getPeer(), cfg, qconfig())
	if e != nil {
		p.failed("Outgoing QUIC TLS handshake", e)
		return
	}
	defer c.CloseWithError(0, "closed")
	s, e := c.OpenStreamSync(dctx)
	if e != nil {
		p.failed("Outgoing stream open", e)
		return
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(20 * time.Second))
	if e := writeAll(s, []byte("HELO")); e != nil {
		p.failed("Outgoing HELO write", e)
		return
	}
	if e := exchangeIdentity(ctx, s, false); e != nil {
		p.failed("Outgoing identity handshake", e)
		return
	}
	ok, e := readWord(s, 2)
	if e != nil || ok != "OK" {
		if e == nil {
			e = errors.New("Invalid HELO response")
		}
		p.failed("Outgoing HELO response", e)
		return
	}
	if e := writeAll(s, []byte("OK")); e != nil {
		p.failed("Outgoing HELO acknowledgement", e)
		return
	}
	s.SetDeadline(time.Time{})
	p.add(c)
	defer p.remove(c)
	report("OK", "Outgoing QUIC path ready")
	go incoming(ctx, c, false, role, p, gamePort, busy)
	select {
	case <-ctx.Done():
	case <-c.Context().Done():
	}
}
func game(ctx context.Context, t *net.TCPConn, p *paths, busy chan struct{}) {
	defer t.Close()
	select {
	case busy <- struct{}{}:
		defer func() { <-busy }()
	default:
		return
	}
	for _, c := range p.list() {
		s, e := c.OpenStream()
		if e != nil {
			continue
		}
		s.SetDeadline(time.Now().Add(8 * time.Second))
		e = writeAll(s, []byte("JOIN"))
		if e == nil {
			var r string
			r, e = readWord(s, 2)
			if e == nil && r == "OK" {
				s.SetDeadline(time.Time{})
				report("OK", "Game bridge connected")
				bridge(ctx, t, s)
				return
			}
		}
		s.CancelRead(0)
		s.CancelWrite(0)
	}
	report("ERROR", "No usable QUIC path or host world not open")
}
func discovery(ctx context.Context, port int) {
	s, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8888})
	if e != nil {
		return
	}
	defer s.Close()
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b, 1010)
	binary.LittleEndian.PutUint32(b[4:], uint32(port))
	for _, v := range []string{"Cain Room Link", "Cain Android"} {
		b = append(b, byte(len(v)))
		b = append(b, []byte(v)...)
	}
	b = append(b, 0x68, 0x10, 1, 0, 0, 0, 0, 4, 0, 0, 0)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		_, _ = s.Write(b)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
func round(ctx context.Context, role, address, networkSpecs string, udpPort, gamePort, localPort int, timeout time.Duration, discover bool, lines <-chan string, state **savedSession, statePath string, announce bool, recovering bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	workerReady.Store(false)
	defer workerReady.Store(false)
	paths, candidates, e := openPaths(ctx, address, udpPort, networkSpecs)
	if e != nil {
		return e
	}
	defer closePaths(paths, nil)
	v4, v6 := 0, 0
	for _, c := range candidates {
		if candidateFamily(c.IP) == 4 {
			v4++
		} else {
			v6++
		}
	}
	report("INFO", fmt.Sprintf("Candidates: %d IPv4 / %d IPv6", v4, v6))
	if *state == nil {
		// Favor a public address as legacy primary; all candidates are exchanged.
		primary := candidates[0]
		for _, c := range candidates {
			if ip := net.ParseIP(c.IP); ip.To4() == nil {
				primary = c
				break
			}
		}
		own, cert, e := newCode(role, primary.IP, primary.Port)
		if e != nil {
			return e
		}
		own.Candidates = candidates
		own.V = 2
		own.Pin = certificatePin(cert.Certificate[0])
		own.CA = ""
		saved, e := makeSaved(own, cert)
		if e != nil {
			return e
		}
		if e = saved.save(statePath); e != nil {
			return e
		}
		*state = saved
	}
	saved := *state
	if saved.Own.V != 2 || saved.Own.Role != role || len(saved.Own.Candidates) == 0 {
		return errors.New("Saved session is from an older protocol; disconnect and exchange new codes")
	}
	own := saved.Own
	if !hasCandidateOverlap(own.Candidates, candidates) {
		return errNetworkChanged
	}
	cert, e := saved.certificate()
	if e != nil {
		return e
	}
	if announce {
		emit("code", map[string]any{"code": compactCode(own)})
	}
	var peer Code
	mappingCtx, stopMapping := context.WithCancel(ctx)
	defer stopMapping()
	if saved.Peer == nil {
		go keepMappings(mappingCtx, paths)
	}
	if saved.Peer != nil {
		peer = *saved.Peer
		if announce {
			emit("paired", map[string]any{"code": compactCode(peer)})
		}
		goto accepted
	}
	for {
		emit("input", map[string]any{})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case line, ok := <-lines:
			if !ok {
				return io.EOF
			}
			peer, e = decode(line)
			if e == nil && peer.V == 2 && peer.Role != own.Role && len(peer.Candidates) > 0 {
				if time.Now().Unix() >= own.Expires {
					return errors.New("Local code expired")
				}
				candidate := *saved
				candidate.Peer = &peer
				if e = candidate.save(statePath); e != nil {
					return e
				}
				*saved = candidate
				emit("paired", map[string]any{"code": compactCode(peer)})
				goto accepted
			}
			if e == nil {
				e = errors.New("Paste opposite role CML2 code from V1.20 or later")
			}
			report("ERROR", "Invalid peer code: "+e.Error())
		}
	}

accepted:
	stopMapping()
	if time.Now().Unix() > own.Expires {
		return errors.New("Local code expired")
	}
	key, e := pairKey(own, peer)
	if e != nil {
		return e
	}
	if len(peer.Candidates) == 0 {
		return errors.New("Peer uses older protocol; exchange CML2 codes")
	}
	if recovering {
		phase("reconnecting", "Checking IPv4/IPv6 paths again")
	} else {
		phase("connecting", "Checking IPv4/IPv6 UDP paths")
	}
	selected, e := selectPath(ctx, paths, role, key, peer.Candidates, timeout)
	if e != nil {
		return e
	}
	closePaths(paths, selected.u)
	report("OK", fmt.Sprintf("UDP path selected: IPv%d", candidateFamily(selected.peer.IP.String())))
	phase("connecting", "UDP path selected; establishing QUIC TLS and identity")
	m := newMux(selected.u, role, key, selected.peer)
	m.peer = selected.peer
	m.nomination = selected.nomination
	close(m.found)
	defer m.close()
	p := newPaths()
	defer p.close()
	busy := make(chan struct{}, 1)
	go m.read()
	scfg := pinnedTLS(cert, peer, true)
	tr := &quic.Transport{Conn: m.server}
	defer tr.Close()
	listener, e := tr.Listen(scfg, qconfig())
	if e != nil {
		return e
	}
	defer listener.Close()
	go func() {
		for {
			c, e := listener.Accept(ctx)
			if e != nil {
				return
			}
			go incoming(ctx, c, true, role, p, gamePort, busy)
		}
	}()
	go m.punch(ctx)
	report("OK", "Peer UDP path detected")
	go dial(ctx, m, peer, cert, p, role, gamePort, busy)
	deadline := time.NewTimer(50 * time.Second)
	defer deadline.Stop()
	for len(p.list()) == 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("UDP path found, but QUIC handshake timed out: %s", p.failureDetail())
		case <-p.changed:
		}
	}
	if role == "guest" {
		l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: localPort})
		if e != nil {
			return e
		}
		defer l.Close()
		go func() {
			for {
				t, e := l.AcceptTCP()
				if e != nil {
					return
				}
				go game(ctx, t, p, busy)
			}
		}()
		if discover {
			go discovery(ctx, localPort)
		}
	}
	if !saved.Established {
		saved.Established = true
		if e := saved.save(statePath); e != nil {
			return e
		}
	}
	phase("ready", fmt.Sprintf("P2P session ready | IPv%d", candidateFamily(selected.peer.IP.String())))
	workerReady.Store(true)
	if role == "guest" {
		go workerControlClient(ctx, p)
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.done:
			return errors.New("UDP socket closed")
		case <-tick.C:
			cs := p.list()
			if len(cs) == 0 {
				return errors.New("All QUIC paths closed")
			}
			var best time.Duration
			for _, c := range cs {
				rtt := c.ConnectionStats().SmoothedRTT
				if rtt > 0 && (best == 0 || rtt < best) {
					best = rtt
				}
			}
			if best > 0 {
				emit("metrics", map[string]any{"rtt_ms": max(1, best.Milliseconds())})
			}
		}
	}
}
func session(ctx context.Context, role, address, networkSpecs string, udpPort, gamePort, localPort int, timeout time.Duration, discover bool, lines <-chan string, statePath string, resume bool) error {
	var saved *savedSession
	if resume {
		var e error
		saved, e = loadSaved(statePath)
		if e != nil {
			return e
		}
		if saved.Own.Role != role {
			return errors.New("Saved role mismatch")
		}
	}
	announce, recovering := !resume, resume && saved.Peer != nil
	if resume && (len(saved.Own.Candidates) == 0 || (saved.Peer != nil && len(saved.Peer.Candidates) == 0)) {
		return errors.New("Old cached session; disconnect and generate new codes")
	}
	if resume {
		emit("code", map[string]any{"code": compactCode(saved.Own)})
		if saved.Peer != nil {
			emit("paired", map[string]any{"code": compactCode(*saved.Peer)})
			phase("reconnecting", "Restoring saved session")
		}
	}
	for {
		if saved != nil {
			if _, e := saved.certificate(); e != nil {
				return e
			}
		}
		limit := timeout
		if recovering {
			limit = 20 * time.Second
		}
		e := round(ctx, role, address, networkSpecs, udpPort, gamePort, localPort, limit, discover, lines, &saved, statePath, announce, recovering)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(e, errNetworkChanged) || saved == nil || saved.Peer == nil || (!recovering && !saved.Established) {
			return e
		}
		if _, err := saved.certificate(); err != nil {
			return err
		}
		report("ERROR", e.Error())
		phase("reconnecting", e.Error()+" | Retrying")
		announce = false
		recovering = true
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
func main() {
	worker := flag.Bool("worker", false, "internal per-peer process")
	profileID := flag.String("user-id", "", "device identity")
	roomID := flag.String("room-id", "", "internal host room identity")
	profileName := flag.String("username", "", "display name")
	role := flag.String("role", "host", "host or guest")
	addr := flag.String("address", "", "numeric advertised IP")
	udp := flag.Int("udp-port", 17801, "UDP port")
	gp := flag.Int("game-port", 7777, "Terraria port")
	lp := flag.Int("local-port", 17777, "local proxy port")
	networkSpecs := flag.String("networks", "", "Android network address/handle list")
	timeout := flag.Int("timeout", 20, "UDP timeout seconds")
	discover := flag.Bool("discover", false, "LAN discovery")
	statePath := flag.String("state", "", "private session file")
	resume := flag.Bool("resume", false, "restore saved session")
	qrEncode := flag.Bool("qr-encode", false, "encode stdin credential as PNG")
	qrDecode := flag.Bool("qr-decode", false, "decode stdin QR image")
	flag.Parse()
	if _, err := credentialKey(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *qrEncode || *qrDecode {
		if e := qrCommand(*qrEncode, *qrDecode); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	workerProfile = helloIdentity{Identity{*profileID, *profileName}, *roomID}
	if (*role != "host" && *role != "guest") || *udp < 1 || *udp > 65535 || *gp < 1 || *gp > 65535 || *lp < 1 || *lp > 65535 || *timeout < 5 || *timeout > 600 {
		phase("error", "Invalid arguments")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	lines := make(chan string, 1)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 4096), controlLimit*2)
		for scanner.Scan() {
			line := scanner.Text()
			if *worker && len(line) > 0 && line[0] == '{' {
				var m controlMessage
				if json.Unmarshal([]byte(line), &m) == nil && m.Type == "identity_accept" {
					var ok bool
					_ = json.Unmarshal(m.Data, &ok)
					select {
					case identityReply <- ok:
					default:
					}
					continue
				}
				if json.Unmarshal([]byte(line), &m) == nil && !workerControl.push(m) {
					report("ERROR", "Control queue full")
				}
				continue
			}
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
		cancel()
	}()
	if !*worker {
		if e := runRoom(ctx, roomOptions{role: *role, address: *addr, networks: *networkSpecs, port: *udp, gamePort: *gp, localPort: *lp, timeout: *timeout, discover: *discover, state: *statePath, resume: *resume, profile: Identity{*profileID, *profileName}}, lines); e != nil && ctx.Err() == nil {
			phase("error", e.Error())
			os.Exit(1)
		}
		return
	}
	if e := session(ctx, *role, *addr, *networkSpecs, *udp, *gp, *lp, time.Duration(*timeout)*time.Second, *discover, lines, *statePath, *resume); e != nil && ctx.Err() == nil {
		phase("error", e.Error())
		os.Exit(1)
	}
}
