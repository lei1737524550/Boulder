package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// The private key stays local; the nonce is exchanged inside the credential.
// Android passes a path in getNoBackupFilesDir().
type savedSession struct {
	Established bool   `json:"established,omitempty"`
	Own         Code   `json:"own"`
	Peer        *Code  `json:"peer,omitempty"`
	Leaf        []byte `json:"leaf"`
	PrivateKey  []byte `json:"private_key"`
}

func makeSaved(own Code, cert tls.Certificate) (*savedSession, error) {
	key, e := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if e != nil {
		return nil, e
	}
	if len(cert.Certificate) != 1 {
		return nil, errors.New("Unexpected certificate chain")
	}
	return &savedSession{Own: own, Leaf: cert.Certificate[0], PrivateKey: key}, nil
}
func (s *savedSession) certificate() (tls.Certificate, error) {
	var empty tls.Certificate
	if _, e := decode(compactCode(s.Own)); e != nil {
		return empty, e
	}
	if s.Peer != nil {
		if _, e := decode(compactCode(*s.Peer)); e != nil {
			return empty, e
		}
		if _, e := pairKey(s.Own, *s.Peer); e != nil {
			return empty, e
		}
	}
	if time.Now().Unix() >= s.Own.Expires || (s.Peer != nil && time.Now().Unix() >= s.Peer.Expires) {
		return empty, errors.New("Session expired; exchange new codes")
	}
	cert, e := tls.X509KeyPair(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Leaf}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: s.PrivateKey}))
	if e != nil {
		return empty, e
	}
	if s.Own.V == 2 {
		if e := checkPinnedCert([][]byte{s.Leaf}, s.Own.Pin); e != nil {
			return empty, e
		}
		return cert, nil
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(s.Own.CA)) {
		return empty, errors.New("Invalid saved CA")
	}
	leaf, e := x509.ParseCertificate(s.Leaf)
	if e != nil {
		return empty, e
	}
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: serverName}); e != nil {
		return empty, e
	}
	return cert, nil
}
func (s *savedSession) save(path string) error {
	if path == "" {
		return nil
	}
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".cain-session-*")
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
func loadSaved(path string) (*savedSession, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if len(b) > 65536 {
		return nil, errors.New("Session file too large")
	}
	var s savedSession
	if e = json.Unmarshal(b, &s); e != nil {
		return nil, e
	}
	if _, e = s.certificate(); e != nil {
		return nil, e
	}
	return &s, nil
}
