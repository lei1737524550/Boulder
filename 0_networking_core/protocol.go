package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/netip"
	"strings"
	"time"
)

const serverName = "cain-test.local"
const alpn = "cain-manual-link-v1"

type Code struct {
	V          int         `json:"v"`
	Role       string      `json:"role"`
	IP         string      `json:"ip"`
	Port       int         `json:"port"`
	Nonce      string      `json:"nonce"`
	Expires    int64       `json:"expires"`
	CA         string      `json:"ca,omitempty"`
	Pin        string      `json:"pin,omitempty"`
	Candidates []Candidate `json:"candidates,omitempty"`
	Identity   *Identity   `json:"identity,omitempty"`
	RoomID     string      `json:"room_id,omitempty"`
	InviteID   string      `json:"invite_id,omitempty"`
}

func publicIP(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() {
		return false
	}
	if a.Is6() {
		return netip.MustParsePrefix("2000::/3").Contains(a) && !netip.MustParsePrefix("2001:db8::/32").Contains(a)
	}
	for _, p := range []string{"100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "0.0.0.0/8"} {
		if netip.MustParsePrefix(p).Contains(a) {
			return false
		}
	}
	return true
}
func endpoint(s string) bool {
	a, e := netip.ParseAddr(s)
	if e != nil || a.Zone() != "" || a.Is4In6() {
		return false
	}
	return publicIP(a) || (a.Is4() && a.IsPrivate())
}
func encode(c Code) string {
	b, _ := json.Marshal(c)
	return "START:CML1." + base64.RawURLEncoding.EncodeToString(b) + ":END"
}
func decode(s string) (Code, error) {
	var c Code
	s = strings.Join(strings.Fields(s), "")
	if strings.HasPrefix(s, "START:") {
		if !strings.HasSuffix(s, ":END") {
			return c, errors.New("Missing :END")
		}
		s = strings.TrimSuffix(strings.TrimPrefix(s, "START:"), ":END")
		if !strings.HasPrefix(s, "CML1.") && !strings.HasPrefix(s, "CML2.") {
			return c, errors.New("Invalid legacy credential")
		}
	}
	if strings.HasPrefix(s, "CML2.") {
		return decodeCompact(s)
	}
	if !strings.ContainsAny(s, ".:") {
		return openCredential(s)
	}
	if !strings.HasPrefix(s, "CML1.") || len(s) > 12000 {
		return c, errors.New("Invalid CML1 code")
	}
	b, e := base64.RawURLEncoding.DecodeString(s[5:])
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	n, e := hex.DecodeString(c.Nonce)
	now := time.Now().Unix()
	if c.V != 1 || (c.Role != "host" && c.Role != "guest") || !endpoint(c.IP) || c.Port < 1 || c.Port > 65535 || e != nil || len(n) != 32 || c.Expires < now-30 || c.Expires > now+3700 || len(c.CA) > 5000 || !strings.HasPrefix(c.CA, "-----BEGIN CERTIFICATE-----") {
		return c, errors.New("Invalid or expired connection code")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(c.CA)) {
		return c, errors.New("Invalid certificate")
	}
	if len(c.Candidates) > maxCandidates {
		return c, errors.New("Too many candidates")
	}
	for _, candidate := range c.Candidates {
		if !validCandidate(candidate) {
			return c, errors.New("Invalid candidate")
		}
	}
	return c, nil
}
func pairKey(a, b Code) ([]byte, error) {
	if a.Role == b.Role {
		return nil, errors.New("Paste the opposite role code")
	}
	if a.Role == "guest" {
		a, b = b, a
	}
	h, e := hex.DecodeString(a.Nonce)
	if e != nil || len(h) != 32 {
		return nil, errors.New("Invalid host nonce")
	}
	g, e := hex.DecodeString(b.Nonce)
	if e != nil || len(g) != 32 {
		return nil, errors.New("Invalid guest nonce")
	}
	v := sha256.New()
	v.Write([]byte("Cain Manual Link v1\x00"))
	v.Write(h)
	v.Write(g)
	return v.Sum(nil), nil
}
func roleByte(role string) byte {
	if role == "host" {
		return 'H'
	}
	return 'G'
}
func wrap(key []byte, role string, kind byte, p []byte) []byte {
	h := []byte{'C', 'L', '1', roleByte(role), kind}
	m := hmac.New(sha256.New, key)
	m.Write(h)
	m.Write(p)
	r := append(h, m.Sum(nil)[:16]...)
	return append(r, p...)
}
func unwrap(key []byte, role string, b []byte) (byte, []byte, bool) {
	if len(b) < 21 || string(b[:3]) != "CL1" || b[3] == roleByte(role) || (b[3] != 'H' && b[3] != 'G') || !strings.ContainsRune("PACSNK", rune(b[4])) {
		return 0, nil, false
	}
	m := hmac.New(sha256.New, key)
	m.Write(b[:5])
	m.Write(b[21:])
	return b[4], b[21:], hmac.Equal(b[5:21], m.Sum(nil)[:16])
}
func credentials() (string, tls.Certificate, error) {
	var empty tls.Certificate
	ca, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return "", empty, e
	}
	leaf, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return "", empty, e
	}
	serial := func() (*big.Int, error) { return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128)) }
	a, e := serial()
	if e != nil {
		return "", empty, e
	}
	b, e := serial()
	if e != nil {
		return "", empty, e
	}
	now := time.Now()
	ct := &x509.Certificate{SerialNumber: a, Subject: pkix.Name{CommonName: "Cain temporary CA"}, NotBefore: now.Add(-5 * time.Minute), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, MaxPathLen: 0, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	cd, e := x509.CreateCertificate(rand.Reader, ct, ct, &ca.PublicKey, ca)
	if e != nil {
		return "", empty, e
	}
	lt := &x509.Certificate{SerialNumber: b, Subject: pkix.Name{CommonName: serverName}, DNSNames: []string{serverName}, NotBefore: ct.NotBefore, NotAfter: ct.NotAfter, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	ld, e := x509.CreateCertificate(rand.Reader, lt, ct, &leaf.PublicKey, ca)
	if e != nil {
		return "", empty, e
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cd})), tls.Certificate{Certificate: [][]byte{ld}, PrivateKey: leaf}, nil
}
func newCode(role, ip string, port int) (Code, tls.Certificate, error) {
	ca, cert, e := credentials()
	if e != nil {
		return Code{}, cert, e
	}
	n := make([]byte, 32)
	if _, e = rand.Read(n); e != nil {
		return Code{}, cert, e
	}
	return Code{V: 1, Role: role, IP: ip, Port: port, Nonce: hex.EncodeToString(n), Expires: time.Now().Unix() + 3600, CA: ca}, cert, nil
}
func selectIP(explicit string) (string, error) {
	if explicit != "" {
		if !endpoint(explicit) {
			return "", errors.New("Invalid numeric public IP or LAN IPv4")
		}
		return explicit, nil
	}
	ifs, e := net.Interfaces()
	if e != nil {
		return "", e
	}
	var v4 string
	for _, i := range ifs {
		if skipName(i.Name) || i.Flags&net.FlagUp == 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			p, e := netip.ParsePrefix(a.String())
			if e != nil || !publicIP(p.Addr()) {
				continue
			}
			if p.Addr().Is6() {
				return p.Addr().String(), nil
			}
			v4 = p.Addr().String()
		}
	}
	if v4 != "" {
		return v4, nil
	}
	return "", errors.New("No public IP found; specify a numeric address")
}

func skipName(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"tun", "tap", "wg", "utun", "vpn", "clat", "dummy", "docker", "veth", "lo", "ppp", "ipsec", "tailscale", "wireguard", "zt", "virbr"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}
