package epp

import (
	"crypto/tls"
	"fmt"
	"os"
	"sync"
)

// CertificateLoader provides dynamic certificate loading capability for hot-reload scenarios.
// Thread-safe for concurrent access.
type CertificateLoader struct {
	mu       sync.RWMutex
	certPath string
	keyPath  string
	cert     *tls.Certificate
}

// NewCertificateLoader creates a new certificate loader with the specified certificate and key file paths.
func NewCertificateLoader(certPath, keyPath string) *CertificateLoader {
	return &CertificateLoader{
		certPath: certPath,
		keyPath:  keyPath,
	}
}

// Load reads and parses the certificate and key files, caching the result for subsequent GetClientCertificate calls.
func (cl *CertificateLoader) Load() error {
	if cl.certPath == "" || cl.keyPath == "" {
		return fmt.Errorf("certificate or key path not set")
	}

	if _, err := os.Stat(cl.certPath); os.IsNotExist(err) {
		return fmt.Errorf("certificate file not found: %s", cl.certPath)
	}

	if _, err := os.Stat(cl.keyPath); os.IsNotExist(err) {
		return fmt.Errorf("key file not found: %s", cl.keyPath)
	}

	cert, err := tls.LoadX509KeyPair(cl.certPath, cl.keyPath)
	if err != nil {
		return fmt.Errorf("failed to load certificate: %w", err)
	}

	cl.mu.Lock()
	cl.cert = &cert
	cl.mu.Unlock()

	return nil
}

// Reload re-reads the certificate and key files from disk, allowing certificate rotation without restart.
func (cl *CertificateLoader) Reload() error {
	return cl.Load()
}

// GetClientCertificate returns the currently loaded certificate.
// This method is designed to be used as tls.Config.GetClientCertificate callback for dynamic certificate loading.
// Returns error if certificate is not loaded or if files cannot be read.
func (cl *CertificateLoader) GetClientCertificate(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	cl.mu.RLock()
	defer cl.mu.RUnlock()

	if cl.cert == nil {
		return nil, fmt.Errorf("certificate not loaded")
	}

	return cl.cert, nil
}

// GetCertificate returns the currently loaded certificate without tls.CertificateRequestInfo parameter.
// Use this method when you need direct access to the certificate outside of TLS handshake context.
func (cl *CertificateLoader) GetCertificate() (*tls.Certificate, error) {
	cl.mu.RLock()
	defer cl.mu.RUnlock()

	if cl.cert == nil {
		return nil, fmt.Errorf("certificate not loaded")
	}

	return cl.cert, nil
}
