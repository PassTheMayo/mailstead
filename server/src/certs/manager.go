package certs

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// issueTimeout is how long getting a certificate may take, including the certificate authority checking the domain
const issueTimeout = 3 * time.Minute

// ecdsaHello is a TLS handshake that supports ECDSA certificates, used to ask for a certificate outside a real handshake
var ecdsaHello = tls.ClientHelloInfo{
	SignatureSchemes: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256},
	SupportedCurves:  []tls.CurveID{tls.CurveP256},
	CipherSuites:     []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256},
}

// Manager provides the TLS certificates of every service. Certificates come from an ACME certificate authority (Let's
// Encrypt by default) for the names they have been issued for, and are renewed before they expire; any other name,
// and clients that send no name, get the server hostname's certificate or else a self-signed one, which mail servers
// accept for opportunistic encryption.
type Manager struct {
	acme     *autocert.Manager
	fallback *tls.Certificate

	mutex    sync.RWMutex
	hostname string
	allowed  map[string]bool
	issued   map[string]bool
}

// New creates a manager keeping its certificates in directory, which it creates when missing
func New(directory, hostname, email, directoryURL string) (*Manager, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	fallback, err := loadOrCreateSelfSigned(filepath.Join(directory, "self-signed.pem"), hostname)

	if err != nil {
		return nil, err
	}

	m := &Manager{
		fallback: fallback,
		hostname: strings.ToLower(hostname),
		allowed:  make(map[string]bool),
		issued:   make(map[string]bool),
	}

	m.acme = &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		Cache:      autocert.DirCache(directory),
		HostPolicy: m.hostPolicy,
		Email:      email,
		Client:     &acme.Client{DirectoryURL: directoryURL},
	}

	return m, nil
}

// SetHostname changes the name used for clients that send no name in their handshake
func (m *Manager) SetHostname(hostname string) {
	m.mutex.Lock()
	m.hostname = strings.ToLower(hostname)
	m.mutex.Unlock()
}

// Load serves a certificate issued earlier, from the cache, and starts renewing it before it expires. It returns when
// the certificate expires, and an error when none is cached for the name.
func (m *Manager) Load(name string) (time.Time, error) {
	name = strings.ToLower(name)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	if _, err := m.acme.Cache.Get(ctx, name); err != nil {
		return time.Time{}, err
	}

	return m.Issue(name)
}

// Issue gets a certificate for name from the certificate authority, or from the cache when one was issued before, and
// serves it from then on. It returns when the certificate expires.
func (m *Manager) Issue(name string) (time.Time, error) {
	name = strings.ToLower(name)

	m.mutex.Lock()
	m.allowed[name] = true
	m.mutex.Unlock()

	hello := ecdsaHello
	hello.ServerName = name

	type result struct {
		certificate *tls.Certificate
		err         error
	}

	done := make(chan result, 1)

	go func() {
		certificate, err := m.acme.GetCertificate(&hello)
		done <- result{certificate, err}
	}()

	select {
	case r := <-done:
		if r.err != nil {
			return time.Time{}, cleanError(r.err)
		}

		leaf := r.certificate.Leaf

		if leaf == nil {
			var err error

			if leaf, err = x509.ParseCertificate(r.certificate.Certificate[0]); err != nil {
				return time.Time{}, err
			}
		}

		m.mutex.Lock()
		m.issued[name] = true
		m.mutex.Unlock()

		return leaf.NotAfter, nil
	case <-time.After(issueTimeout):
		return time.Time{}, errors.New("the certificate authority did not answer in time")
	}
}

// Forget stops serving a name's certificate, for a domain that was deleted
func (m *Manager) Forget(name string) {
	name = strings.ToLower(name)

	m.mutex.Lock()
	delete(m.allowed, name)
	delete(m.issued, name)
	m.mutex.Unlock()
}

// IsIssued reports whether a certificate is served for name
func (m *Manager) IsIssued(name string) bool {
	m.mutex.RLock()

	defer m.mutex.RUnlock()

	return m.issued[strings.ToLower(name)]
}

// GetCertificate picks the certificate for a TLS handshake
func (m *Manager) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	// Answers to the certificate authority's TLS-ALPN-01 challenges
	if slices.Contains(hello.SupportedProtos, acme.ALPNProto) {
		return m.acme.GetCertificate(hello)
	}

	m.mutex.RLock()
	name := strings.ToLower(strings.TrimSuffix(hello.ServerName, "."))

	if !m.issued[name] {
		name = m.hostname
	}

	issued := m.issued[name]
	m.mutex.RUnlock()

	if issued {
		named := *hello
		named.ServerName = name

		if certificate, err := m.acme.GetCertificate(&named); err == nil {
			return certificate, nil
		}
	}

	return m.fallback, nil
}

// TLSConfig is the TLS configuration of the mail services
func (m *Manager) TLSConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: m.GetCertificate,
		MinVersion:     tls.VersionTLS12,
	}
}

// HTTPSConfig is the TLS configuration of the web server, which also answers TLS-ALPN-01 challenges
func (m *Manager) HTTPSConfig() *tls.Config {
	config := m.TLSConfig()
	config.NextProtos = []string{"h2", "http/1.1", acme.ALPNProto}

	return config
}

// HTTPHandler answers the certificate authority's HTTP-01 challenges on port 80 and passes every other request to
// fallback
func (m *Manager) HTTPHandler(fallback http.Handler) http.Handler {
	return m.acme.HTTPHandler(fallback)
}

func (m *Manager) hostPolicy(_ context.Context, host string) error {
	m.mutex.RLock()

	defer m.mutex.RUnlock()

	if !m.allowed[strings.ToLower(host)] {
		return errors.New("no certificate is wanted for " + host)
	}

	return nil
}

// cleanError shortens the certificate authority's errors to their detail, which says what went wrong
func cleanError(err error) error {
	var acmeError *acme.Error

	if errors.As(err, &acmeError) && len(acmeError.Detail) > 0 {
		return errors.New(acmeError.Detail)
	}

	var authorizationError *acme.AuthorizationError

	if errors.As(err, &authorizationError) {
		for _, authorizationErr := range authorizationError.Errors {
			if errors.As(authorizationErr, &acmeError) && len(acmeError.Detail) > 0 {
				return errors.New(acmeError.Detail)
			}
		}
	}

	return errors.New(strings.TrimPrefix(err.Error(), "acme/autocert: "))
}

// loadOrCreateSelfSigned reads the self-signed certificate from file, creating it first when missing
func loadOrCreateSelfSigned(file, hostname string) (*tls.Certificate, error) {
	if data, err := os.ReadFile(file); err == nil {
		certificate, err := tls.X509KeyPair(data, data)

		if err == nil {
			return &certificate, nil
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	if err != nil {
		return nil, err
	}

	name := hostname

	if len(name) < 1 {
		name = "mailstead"
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))

	if err != nil {
		return nil, err
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: name, Organization: []string{"Mailstead"}},
		DNSNames:     []string{name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)

	if err != nil {
		return nil, err
	}

	keyDER, err := x509.MarshalECPrivateKey(key)

	if err != nil {
		return nil, err
	}

	data := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	data = append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)

	if err = os.WriteFile(file, data, 0o600); err != nil {
		return nil, err
	}

	certificate, err := tls.X509KeyPair(data, data)

	if err != nil {
		return nil, err
	}

	return &certificate, nil
}
