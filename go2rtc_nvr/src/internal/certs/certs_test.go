package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func write(t *testing.T, dir, name string, until time.Time) (cert, key string) {
	t.Helper()
	private, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: until}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := x509.MarshalECPrivateKey(private)
	cert, key = filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	for path, block := range map[string]*pem.Block{cert: {Type: "CERTIFICATE", Bytes: der}, key: {Type: "EC PRIVATE KEY", Bytes: raw}} {
		if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return cert, key
}

// A renewed certificate is used without a restart, and a broken one does not replace a good one.
func TestFiles(t *testing.T) {
	dir := t.TempDir()
	c, err := New(Options{CertFile: filepath.Join(dir, "cert.pem"), KeyFile: filepath.Join(dir, "key.pem")})
	if err != nil {
		t.Fatal(err)
	}
	get := c.TLSConfig().GetCertificate
	if _, err := get(&tls.ClientHelloInfo{}); err == nil || c.State().Error == "" {
		t.Errorf("missing files: %v, %+v", err, c.State())
	}
	first, second := time.Now().Add(24*time.Hour).Truncate(time.Second), time.Now().Add(90*24*time.Hour).Truncate(time.Second)
	write(t, dir, "nvr.test", first)
	if _, err := get(&tls.ClientHelloInfo{}); err != nil {
		t.Fatal(err)
	}
	if s := c.State(); s.Error != "" || !s.Until.Equal(first) || !slices.Equal(s.Names, []string{"nvr.test"}) {
		t.Errorf("state = %+v", s)
	}
	later := func(change func()) {
		change()
		c.times = [2]time.Time{}
		c.looked = time.Time{}
	}
	later(func() { _ = os.WriteFile(c.files[0], []byte("half"), 0o600) })
	if cert, err := get(&tls.ClientHelloInfo{}); err != nil || cert == nil || c.State().Error == "" {
		t.Errorf("a broken file: %v, %+v", err, c.State())
	}
	later(func() { write(t, dir, "new.test", second) })
	if _, err := get(&tls.ClientHelloInfo{}); err != nil || !c.State().Until.Equal(second) || c.State().Error != "" {
		t.Errorf("renewed: %v, %+v", err, c.State())
	}
}

func TestOptions(t *testing.T) {
	if c, err := New(Options{}); c != nil || err != nil || c.State() != nil {
		t.Errorf("nothing wanted: %v, %v", c, err)
	}
	if got := Domains(" NVR.example.com, b.example.com;c.example.com "); !slices.Equal(got, []string{"nvr.example.com", "b.example.com", "c.example.com"}) {
		t.Errorf("domains = %q", got)
	}
	for _, o := range []Options{
		{Domains: []string{"192.0.2.1"}}, {Domains: []string{"localhost"}}, {Domains: []string{"https://nvr.example.com"}}, {Domains: []string{"*.example.com"}},
		{Domains: []string{"nvr.example.com"}, CertFile: "a", KeyFile: "b"}, {CertFile: "a"}, {KeyFile: "b"},
	} {
		if _, err := New(o); err == nil {
			t.Errorf("%+v was accepted", o)
		}
	}
	c, err := New(Options{Domains: []string{"nvr.example.com"}, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	// Other names are refused before anybody is asked.
	if _, err := c.TLSConfig().GetCertificate(&tls.ClientHelloInfo{ServerName: "other.example.com"}); err == nil || c.State().Error != "" {
		t.Errorf("another name: %v, %+v", err, c.State())
	}
}
