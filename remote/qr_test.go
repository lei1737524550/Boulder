package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestQRRoundTrip(t *testing.T) {
	c, _ := compactFixture(t, "host", []Candidate{{"192.168.1.3", 17801}, {"240a:42be::1", 17802}})
	s := compactCode(c)
	b, e := qrPNG(s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = png.Decode(bytes.NewReader(b)); e != nil {
		t.Fatal(e)
	}
	r, e := qrRead(b)
	if e != nil || r != s {
		t.Fatal(e, r)
	}
	if _, e = qrRead([]byte("not an image")); e == nil {
		t.Fatal("invalid QR accepted")
	}
}
