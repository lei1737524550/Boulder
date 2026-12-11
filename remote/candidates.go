package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const maxCandidates = 16
const stunCookie uint32 = 0x2112a442

var errNetworkChanged = errors.New("Local network address changed; disconnect and exchange fresh credentials")

func hasCandidateOverlap(a, b []Candidate) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Port == y.Port {
				ax, ex := netip.ParseAddr(x.IP)
				ay, ey := netip.ParseAddr(y.IP)
				if ex == nil && ey == nil && ax == ay {
					return true
				}
			}
		}
	}
	return false
}

type Candidate struct {
	IP   string `json:"ip"`
	Port int    `json:"port"`
}
type networkSpec struct {
	IP     string `json:"ip"`
	Handle string `json:"handle"`
}

func validCandidate(c Candidate) bool { return endpoint(c.IP) && c.Port > 0 && c.Port <= 65535 }
func addCandidate(cs []Candidate, c Candidate) []Candidate {
	if ip, e := netip.ParseAddr(c.IP); e == nil {
		c.IP = ip.String()
	}
	if !validCandidate(c) || len(cs) >= maxCandidates {
		return cs
	}
	for _, old := range cs {
		if old == c {
			return cs
		}
	}
	return append(cs, c)
}
func usableLocal(ip string) bool {
	a, e := netip.ParseAddr(ip)
	return e == nil && (endpoint(a.String()) || netip.MustParsePrefix("100.64.0.0/10").Contains(a))
}
func candidateFamily(ip string) int {
	a, e := netip.ParseAddr(ip)
	if e == nil && a.Unmap().Is4() {
		return 4
	}
	return 6
}
func stunRequest() ([]byte, error) {
	b := make([]byte, 20)
	binary.BigEndian.PutUint16(b, 1)
	binary.BigEndian.PutUint32(b[4:], stunCookie)
	_, e := rand.Read(b[8:])
	return b, e
}
func parseSTUN(b, req []byte) (Candidate, error) {
	bad := errors.New("Invalid STUN response")
	if len(b) < 20 || len(req) != 20 || binary.BigEndian.Uint16(b) != 0x101 || binary.BigEndian.Uint32(b[4:]) != stunCookie || string(b[8:20]) != string(req[8:20]) {
		return Candidate{}, bad
	}
	end := 20 + int(binary.BigEndian.Uint16(b[2:]))
	if end > len(b) || end%4 != 0 {
		return Candidate{}, bad
	}
	for i := 20; i+4 <= end; {
		typ := binary.BigEndian.Uint16(b[i:])
		n := int(binary.BigEndian.Uint16(b[i+2:]))
		i += 4
		if i+n > end {
			return Candidate{}, bad
		}
		v := b[i : i+n]
		i += (n + 3) &^ 3
		if typ != 0x20 || n < 4 {
			continue
		}
		port := int(binary.BigEndian.Uint16(v[2:]) ^ uint16(stunCookie>>16))
		size := 4
		if v[1] == 2 {
			size = 16
		} else if v[1] != 1 {
			continue
		}
		if n != 4+size {
			continue
		}
		ip := make(net.IP, size)
		for j := range ip {
			ip[j] = v[4+j] ^ req[4+j]
		}
		c := Candidate{ip.String(), port}
		a, e := netip.ParseAddr(c.IP)
		if e == nil && publicIP(a) && validCandidate(c) {
			return c, nil
		}
	}
	return Candidate{}, bad
}
func sameUDP(a, b *net.UDPAddr) bool {
	return a != nil && b != nil && a.Port == b.Port && a.IP.Equal(b.IP) && a.Zone == b.Zone
}
func stunLookup(ctx context.Context, u *net.UDPConn, servers []*net.UDPAddr) (Candidate, error) {
	req, e := stunRequest()
	if e != nil {
		return Candidate{}, e
	}
	deadline := time.Now().Add(2500 * time.Millisecond)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	defer u.SetReadDeadline(time.Time{})
	buf := make([]byte, 2048)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		for _, s := range servers {
			_, _ = u.WriteToUDP(req, s)
		}
		d := time.Now().Add(450 * time.Millisecond)
		if d.After(deadline) {
			d = deadline
		}
		u.SetReadDeadline(d)
		for {
			n, a, e := u.ReadFromUDP(buf)
			if e != nil {
				break
			}
			for _, s := range servers {
				if sameUDP(a, s) {
					if c, e := parseSTUN(buf[:n], req); e == nil {
						return c, nil
					}
				}
			}
		}
	}
	return Candidate{}, errors.New("STUN timed out")
}
func stunServers(ctx context.Context) []*net.UDPAddr {
	var result []*net.UDPAddr
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, s := range []struct {
		host string
		port int
	}{{"stun.cloudflare.com", 3478}, {"stun.l.google.com", 19302}} {
		wg.Add(1)
		go func(host string, port int) {
			defer wg.Done()
			ips, e := net.DefaultResolver.LookupIP(ctx, "ip4", host)
			if e != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for i, ip := range ips {
				if i >= 2 {
					break
				}
				result = append(result, &net.UDPAddr{IP: ip, Port: port})
			}
		}(s.host, s.port)
	}
	wg.Wait()
	return result
}

type localPath struct {
	u      *net.UDPConn
	family int
	stun   []*net.UDPAddr
}

func openPaths(ctx context.Context, explicit string, port int, specsJSON string) ([]localPath, []Candidate, error) {
	var specs []networkSpec
	if specsJSON != "" {
		if e := json.Unmarshal([]byte(specsJSON), &specs); e != nil {
			return nil, nil, e
		}
		if len(specs) == 0 {
			return nil, nil, errors.New("No usable Wi-Fi/mobile network")
		}
	}
	if specsJSON == "" { // CLI fallback: bind each physical address, without Android network handles.
		if explicit != "" {
			specs = append(specs, networkSpec{IP: explicit})
		} else {
			ifs, _ := net.Interfaces()
			for _, i := range ifs {
				if i.Flags&net.FlagUp == 0 || skipInterface(i.Name) {
					continue
				}
				as, _ := i.Addrs()
				for _, raw := range as {
					p, e := netip.ParsePrefix(raw.String())
					if e == nil && usableLocal(p.Addr().String()) {
						specs = append(specs, networkSpec{IP: p.Addr().String()})
					}
				}
			}
		}
	}
	var paths []localPath
	var candidates []Candidate
	seen := map[string]bool{}
	var errs []string
	for _, s := range specs {
		if len(paths) >= 8 || !usableLocal(s.IP) || seen[s.IP] {
			continue
		}
		seen[s.IP] = true
		f := candidateFamily(s.IP)
		handle, e := strconv.ParseUint(s.Handle, 10, 64)
		if s.Handle == "" {
			handle = 0
			e = nil
		}
		if e != nil {
			continue
		}
		lc := net.ListenConfig{}
		if handle != 0 {
			lc.Control = func(_, _ string, raw syscall.RawConn) error {
				var e error
				if err := raw.Control(func(fd uintptr) { e = bindNetwork(handle, fd) }); err != nil {
					return err
				}
				return e
			}
		}
		pc, e := lc.ListenPacket(ctx, fmt.Sprintf("udp%d", f), net.JoinHostPort(s.IP, strconv.Itoa(port)))
		if e != nil {
			errs = append(errs, e.Error())
			continue
		}
		u := pc.(*net.UDPConn)
		paths = append(paths, localPath{u: u, family: f})
		candidates = addCandidate(candidates, Candidate{s.IP, u.LocalAddr().(*net.UDPAddr).Port})
	}
	if len(paths) == 0 {
		return nil, nil, fmt.Errorf("No usable UDP socket: %v", errs)
	}
	// STUN must use the very socket used for peer traffic. Resolve once, then probe IPv4 sockets concurrently.
	dnsCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	servers := stunServers(dnsCtx)
	cancel()
	var wg sync.WaitGroup
	var mu sync.Mutex
	if len(servers) > 0 {
		for i, p := range paths {
			if p.family != 4 {
				continue
			}
			paths[i].stun = servers
			wg.Add(1)
			go func(p localPath) {
				defer wg.Done()
				if c, e := stunLookup(ctx, p.u, servers); e == nil {
					mu.Lock()
					candidates = addCandidate(candidates, c)
					mu.Unlock()
				}
			}(p)
		}
		wg.Wait()
	}
	if len(candidates) == 0 {
		closePaths(paths, nil)
		return nil, nil, errors.New("No usable address; IPv4 STUN failed")
	}
	return paths, candidates, nil
}
func closePaths(paths []localPath, keep *net.UDPConn) {
	for _, p := range paths {
		if p.u != keep {
			p.u.Close()
		}
	}
}

// skipInterface shares the filtering policy with the legacy selector.
func skipInterface(name string) bool { return skipName(name) }

// Refresh STUN mappings only while waiting for manual exchange; no game data is sent.
func keepMappings(ctx context.Context, paths []localPath) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			for _, p := range paths {
				if len(p.stun) == 0 {
					continue
				}
				req, e := stunRequest()
				if e == nil {
					for _, server := range p.stun {
						_, _ = p.u.WriteToUDP(req, server)
					}
				}
			}
		}
	}
}
