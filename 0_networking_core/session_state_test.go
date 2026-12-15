package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestPersistIdentity(t *testing.T) {
	own, cert, e := newCode("host", "192.168.1.3", 17801)
	if e != nil {
		t.Fatal(e)
	}
	peer, _, e := newCode("guest", "192.168.1.4", 17801)
	if e != nil {
		t.Fatal(e)
	}
	s, e := makeSaved(own, cert)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "session.json")
	if e = s.save(path); e != nil {
		t.Fatal(e)
	}
	a, e := loadSaved(path)
	if e != nil || a.Peer != nil || !reflect.DeepEqual(a.Own, own) {
		t.Fatal("unpaired restore", e)
	}
	s.Peer = &peer
	if e = s.save(path); e != nil {
		t.Fatal(e)
	}
	b, e := loadSaved(path)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(b.Own, own) || b.Peer == nil || !reflect.DeepEqual(*b.Peer, peer) || !bytes.Equal(b.PrivateKey, s.PrivateKey) || !bytes.Equal(b.Leaf, cert.Certificate[0]) {
		t.Fatal("identity changed")
	}
	k, _ := pairKey(s.Own, *s.Peer)
	k2, _ := pairKey(b.Own, *b.Peer)
	if !bytes.Equal(k, k2) {
		t.Fatal("wire key changed")
	}
	fi, e := os.Stat(path)
	if e != nil || fi.Mode().Perm() != 0600 {
		t.Fatal("private permissions", e)
	}
	b.PrivateKey = []byte("corrupt")
	if _, e = b.certificate(); e == nil {
		t.Fatal("accepted corrupt key")
	}
}
func TestExpiredIdentity(t *testing.T) {
	own, cert, e := newCode("host", "192.168.1.3", 17801)
	if e != nil {
		t.Fatal(e)
	}
	own.Expires = time.Now().Unix() - 1
	s, e := makeSaved(own, cert)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.certificate(); e == nil {
		t.Fatal("accepted expired session")
	}
}
