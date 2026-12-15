package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"net"
	"reflect"
	"testing"
	"time"
)

func TestCode(t *testing.T) {
	a, cert, e := newCode("host", "192.168.1.3", 17801)
	if e != nil {
		t.Fatal(e)
	}
	b, e := decode(encode(a))
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM([]byte(a.CA))
	leaf, e := x509.ParseCertificate(cert.Certificate[0])
	if e != nil {
		t.Fatal(e)
	}
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: serverName}); e != nil {
		t.Fatal(e)
	}
	block, _ := pem.Decode([]byte(a.CA))
	if block == nil {
		t.Fatal("invalid PEM")
	}
	if _, e = decode("START:CML1.bad"); e == nil {
		t.Fatal("accepted incomplete")
	}
	if endpoint("fdfe:dcba:9876::1") || endpoint("fe80::1") || !endpoint("240a:42be::1") {
		t.Fatal("filter")
	}
}
func TestWire(t *testing.T) {
	a := Code{Role: "host", Nonce: hex.EncodeToString(bytes.Repeat([]byte{1}, 32))}
	b := Code{Role: "guest", Nonce: hex.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	k, e := pairKey(a, b)
	if e != nil {
		t.Fatal(e)
	}
	if hex.EncodeToString(k) != "11e08d3996698ed09c733dcda4e0cd3da6217bdf075c2456d8316d4555e15cc5" {
		t.Fatal("Python pair key mismatch")
	}
	other, _ := pairKey(b, a)
	if !bytes.Equal(k, other) {
		t.Fatal("key symmetry")
	}
	p := wrap(k, "host", 'C', []byte("hello"))
	if hex.EncodeToString(p) != "434c3148438468cd08b6c44c76fcf940e3c3e63f6e68656c6c6f" {
		t.Fatal("Python packet mismatch")
	}
	v, s, ok := unwrap(k, "guest", p)
	if !ok || v != 'C' || string(s) != "hello" {
		t.Fatal("wire")
	}
	p[21] ^= 1
	if _, _, ok = unwrap(k, "guest", p); ok {
		t.Fatal("tampered")
	}
}
func TestMux(t *testing.T) {
	a, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	b, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	k := bytes.Repeat([]byte{3}, 32)
	x := newMux(a, "host", k, b.LocalAddr().(*net.UDPAddr))
	y := newMux(b, "guest", k, a.LocalAddr().(*net.UDPAddr))
	defer x.close()
	defer y.close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go x.read()
	go y.read()
	go x.punch(ctx)
	go y.punch(ctx)
	for _, m := range []*mux{x, y} {
		select {
		case <-m.found:
		case <-ctx.Done():
			t.Fatal("punch timeout")
		}
	}
	if _, e = x.client.WriteTo([]byte("test"), x.getPeer()); e != nil {
		t.Fatal(e)
	}
	y.server.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 10)
	n, _, e := y.server.ReadFrom(buf)
	if e != nil || string(buf[:n]) != "test" {
		t.Fatal(e)
	}
	if _, e = y.server.WriteTo([]byte("back"), y.getPeer()); e != nil {
		t.Fatal(e)
	}
	x.client.SetReadDeadline(time.Now().Add(time.Second))
	n, _, e = x.client.ReadFrom(buf)
	if e != nil || string(buf[:n]) != "back" {
		t.Fatal(e)
	}
}
