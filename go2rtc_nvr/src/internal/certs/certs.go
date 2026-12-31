// Package certs has the certificate for https: from files, or from Let's Encrypt.
package certs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// Options of the certificate. Either Domains or both files are needed.
type Options struct {
	Domains   []string // names that Let's Encrypt gives a certificate to
	Email     string   // where it may write, not needed
	Directory string   // address of another authority with ACME
	Dir       string   // where these certificates and the key of the account are kept

	CertFile, KeyFile string // made by somebody else
}

// Certs has the present certificate.
type Certs struct {
	manager *autocert.Manager // nil with files
	domains []string
	files   [2]string

	mu     sync.Mutex
	own    *tls.Certificate
	looked time.Time    // when the files were checked
	times  [2]time.Time // of their last change
	state  State
}

// State is what the owner can see in the settings.
type State struct {
	Names []string  `json:"names"`
	Until time.Time `json:"until,omitzero"`
	Error string    `json:"error,omitempty"`
	Renew bool      `json:"renews"` // by the NVR
}

const lookEvery = time.Minute

// New returns nil when no certificate is wanted.
func New(o Options) (*Certs, error) {
	switch {
	case len(o.Domains) == 0 && o.CertFile == "" && o.KeyFile == "":
		return nil, nil
	case len(o.Domains) > 0 && o.CertFile != "":
		return nil, errors.New("choose either a domain or the files of a certificate, not both")
	case (o.CertFile == "") != (o.KeyFile == ""):
		return nil, errors.New("both the certificate and its key are needed")
	case o.CertFile != "":
		return &Certs{files: [2]string{o.CertFile, o.KeyFile}, state: State{Names: []string{}}}, nil
	}
	for _, name := range o.Domains {
		if net.ParseIP(name) != nil || !strings.Contains(name, ".") || strings.ContainsAny(name, "/:*@ ") {
			return nil, fmt.Errorf("%q is not a name such as nvr.example.com", name)
		}
	}
	m := &autocert.Manager{Prompt: autocert.AcceptTOS, Cache: autocert.DirCache(o.Dir), HostPolicy: autocert.HostWhitelist(o.Domains...), Email: o.Email}
	if o.Directory != "" {
		m.Client = &acme.Client{DirectoryURL: o.Directory}
	}
	return &Certs{manager: m, domains: o.Domains, state: State{Names: o.Domains, Renew: true}}, nil
}

// Domains splits what the user has typed.
func Domains(list string) []string {
	return strings.FieldsFunc(strings.ToLower(list), func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
}

// TLSConfig is for a server. The authority checks the domain over the same port.
func (c *Certs) TLSConfig() *tls.Config {
	conf := &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}, GetCertificate: c.get}
	if c.manager != nil {
		conf.NextProtos = append(conf.NextProtos, acme.ALPNProto)
	}
	return conf
}

func (c *Certs) get(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if c.manager == nil {
		return c.fromFiles()
	}
	cert, err := c.manager.GetCertificate(hello)
	// Strangers ask for other names all the time, and the authority looks at a
	// certificate of its own.
	if slices.Contains(c.domains, strings.TrimSuffix(strings.ToLower(hello.ServerName), ".")) && !slices.Contains(hello.SupportedProtos, acme.ALPNProto) {
		c.mu.Lock()
		c.note(cert, err)
		c.mu.Unlock()
	}
	return cert, err
}

// note remembers how it went. An error is logged once.
func (c *Certs) note(cert *tls.Certificate, err error) {
	if err != nil {
		if text := err.Error(); text != c.state.Error {
			log.Printf("https: %v", err)
			c.state.Error = text
		}
		return
	}
	c.state.Error = ""
	leaf := cert.Leaf
	if leaf == nil && len(cert.Certificate) > 0 {
		leaf, _ = x509.ParseCertificate(cert.Certificate[0])
	}
	if leaf == nil {
		return
	}
	if !leaf.NotAfter.Equal(c.state.Until) {
		log.Printf("https: certificate for %s is valid until %s", strings.Join(leaf.DNSNames, ", "), leaf.NotAfter.Format(time.DateOnly))
	}
	c.state.Until = leaf.NotAfter
	if c.manager == nil {
		c.state.Names = append([]string{}, leaf.DNSNames...)
	}
}

// fromFiles reads them again after they have changed, so that a renewed certificate needs no restart.
func (c *Certs) fromFiles() (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.own != nil && time.Since(c.looked) < lookEvery {
		return c.own, nil
	}
	c.looked = time.Now()
	var changed [2]time.Time
	for i, path := range c.files {
		if info, err := os.Stat(path); err == nil {
			changed[i] = info.ModTime()
		}
	}
	if c.own != nil && changed == c.times {
		return c.own, nil
	}
	cert, err := tls.LoadX509KeyPair(c.files[0], c.files[1])
	c.note(&cert, err)
	if err != nil {
		if c.own != nil { // perhaps only one of the files is new yet
			return c.own, nil
		}
		return nil, err
	}
	c.own, c.times = &cert, changed
	return c.own, nil
}

// Begin gets the certificates now, not only for the first visitor, and keeps them renewed.
// The server has to listen already.
func (c *Certs) Begin(ctx context.Context) {
	if c.manager == nil {
		_, _ = c.fromFiles()
		return
	}
	for _, name := range c.domains {
		if ctx.Err() != nil {
			return
		}
		_, _ = c.get(&tls.ClientHelloInfo{ // like a browser of today
			ServerName: name, SupportedVersions: []uint16{tls.VersionTLS13, tls.VersionTLS12}, SupportedCurves: []tls.CurveID{tls.CurveP256},
			SignatureSchemes: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256}, CipherSuites: []uint16{tls.TLS_AES_128_GCM_SHA256, tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256},
		})
	}
}

// State returns what is known now; nil without https.
func (c *Certs) State() *State {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.state
	return &s
}
