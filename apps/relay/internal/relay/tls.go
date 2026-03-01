package relay

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"sync"
)

type tlsReloader struct {
	certFile      string
	keyFile       string
	clientCAFile  string
	requireClient bool

	mu         sync.RWMutex
	cert       *tls.Certificate
	clientCAs  *x509.CertPool
	clientAuth tls.ClientAuthType
}

func newTLSReloader(config Config) (*tlsReloader, error) {
	if config.TLSCertFile == "" || config.TLSKeyFile == "" {
		return nil, nil
	}

	reloader := &tlsReloader{
		certFile:      config.TLSCertFile,
		keyFile:       config.TLSKeyFile,
		clientCAFile:  config.TLSClientCAFile,
		requireClient: config.TLSRequireClient,
	}
	if err := reloader.Reload(); err != nil {
		return nil, err
	}

	return reloader, nil
}

func (r *tlsReloader) Reload() error {
	if r == nil {
		return nil
	}

	cert, err := tls.LoadX509KeyPair(r.certFile, r.keyFile)
	if err != nil {
		return fmt.Errorf("load tls keypair: %w", err)
	}

	var clientCAs *x509.CertPool
	clientAuth := tls.NoClientCert
	if r.clientCAFile != "" {
		pem, err := os.ReadFile(r.clientCAFile)
		if err != nil {
			return fmt.Errorf("read tls client CA file: %w", err)
		}
		clientCAs = x509.NewCertPool()
		if !clientCAs.AppendCertsFromPEM(pem) {
			return fmt.Errorf("parse tls client CA file")
		}
		if r.requireClient {
			clientAuth = tls.RequireAndVerifyClientCert
		} else {
			clientAuth = tls.VerifyClientCertIfGiven
		}
	}

	r.mu.Lock()
	r.cert = &cert
	r.clientCAs = clientCAs
	r.clientAuth = clientAuth
	r.mu.Unlock()

	return nil
}

func (r *tlsReloader) TLSConfig() *tls.Config {
	if r == nil {
		return nil
	}

	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		GetCertificate:     r.getCertificate,
		GetConfigForClient: r.getConfigForClient,
	}
}

func (r *tlsReloader) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.cert == nil {
		return nil, fmt.Errorf("tls certificate not loaded")
	}
	return r.cert, nil
}

func (r *tlsReloader) getConfigForClient(*tls.ClientHelloInfo) (*tls.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.cert == nil {
		return nil, fmt.Errorf("tls certificate not loaded")
	}

	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{*r.cert},
		ClientAuth:   r.clientAuth,
		ClientCAs:    r.clientCAs,
	}, nil
}
