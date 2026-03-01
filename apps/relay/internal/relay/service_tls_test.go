package relay

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/un/portal/packages/control-backend/mock"
)

func TestConfigValidateTLSOptions(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.TLSCertFile = "server.crt"
	cfg.TLSKeyFile = ""
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected tls cert/key pair validation failure")
	}

	cfg = DefaultConfig()
	cfg.TLSCertFile = "server.crt"
	cfg.TLSKeyFile = "server.key"
	cfg.TLSRequireClient = true
	cfg.TLSClientCAFile = ""
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected mTLS client CA validation failure")
	}
}

func TestServiceSupportsTLSListener(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	caCertPEM, caKeyPEM, caCert, caKey := generateCertificateAuthority(t, "relay-ca")
	serverCertPEM, serverKeyPEM, _ := generateSignedCertificate(t, caCert, caKey, "relay.local", false)

	caPath := writePEMFile(t, dir, "ca.pem", caCertPEM)
	_ = writePEMFile(t, dir, "ca.key", caKeyPEM)
	certPath := writePEMFile(t, dir, "server.pem", serverCertPEM)
	keyPath := writePEMFile(t, dir, "server.key", serverKeyPEM)

	service := newTestServiceWithBackendConfig(t, mock.NewStorage(), ConfigMutator(func(cfg *Config) {
		cfg.TLSCertFile = certPath
		cfg.TLSKeyFile = keyPath
		cfg.TLSClientCAFile = caPath
		cfg.TLSReloadInterval = 100 * time.Millisecond
	}))

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(caCertPEM) {
		t.Fatalf("append CA cert")
	}

	httpClient := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: rootCAs, ServerName: "relay.local"}}}
	res, err := httpClient.Get("https://" + service.RelayAddr() + "/healthz")
	if err != nil {
		t.Fatalf("https healthz failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}

func TestServiceMTLSRejectsUnauthorizedClients(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	caCertPEM, _, caCert, caKey := generateCertificateAuthority(t, "relay-ca")
	serverCertPEM, serverKeyPEM, _ := generateSignedCertificate(t, caCert, caKey, "relay.local", false)
	clientCertPEM, clientKeyPEM, _ := generateSignedCertificate(t, caCert, caKey, "relay-client", true)

	caPath := writePEMFile(t, dir, "ca.pem", caCertPEM)
	certPath := writePEMFile(t, dir, "server.pem", serverCertPEM)
	keyPath := writePEMFile(t, dir, "server.key", serverKeyPEM)

	service := newTestServiceWithBackendConfig(t, mock.NewStorage(), ConfigMutator(func(cfg *Config) {
		cfg.TLSCertFile = certPath
		cfg.TLSKeyFile = keyPath
		cfg.TLSClientCAFile = caPath
		cfg.TLSRequireClient = true
		cfg.TLSReloadInterval = 100 * time.Millisecond
	}))

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(caCertPEM) {
		t.Fatalf("append CA cert")
	}

	unauthorized := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: rootCAs, ServerName: "relay.local"}}}
	if _, err := unauthorized.Get("https://" + service.RelayAddr() + "/healthz"); err == nil {
		t.Fatalf("expected mTLS handshake failure for missing client cert")
	}

	clientCert, err := tls.X509KeyPair(clientCertPEM, clientKeyPEM)
	if err != nil {
		t.Fatalf("load client cert: %v", err)
	}
	authorized := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: rootCAs, Certificates: []tls.Certificate{clientCert}, ServerName: "relay.local"}}}
	res, err := authorized.Get("https://" + service.RelayAddr() + "/healthz")
	if err != nil {
		t.Fatalf("authorized mTLS request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for authorized mTLS request, got %d", res.StatusCode)
	}
}

func TestTLSCertReloadUpdatesServedCertificate(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	caCertPEM, _, caCert, caKey := generateCertificateAuthority(t, "relay-ca")
	serverCertV1, serverKeyV1, certV1 := generateSignedCertificate(t, caCert, caKey, "relay.local", false)
	serverCertV2, serverKeyV2, certV2 := generateSignedCertificate(t, caCert, caKey, "relay.local", false)

	caPath := writePEMFile(t, dir, "ca.pem", caCertPEM)
	certPath := writePEMFile(t, dir, "server.pem", serverCertV1)
	keyPath := writePEMFile(t, dir, "server.key", serverKeyV1)

	service := newTestServiceWithBackendConfig(t, mock.NewStorage(), ConfigMutator(func(cfg *Config) {
		cfg.TLSCertFile = certPath
		cfg.TLSKeyFile = keyPath
		cfg.TLSClientCAFile = caPath
		cfg.TLSReloadInterval = 50 * time.Millisecond
	}))

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(caCertPEM) {
		t.Fatalf("append CA cert")
	}

	serialBefore := fetchServerCertSerial(t, service.RelayAddr(), rootCAs)
	if serialBefore != certV1.SerialNumber.String() {
		t.Fatalf("expected initial cert serial %s, got %s", certV1.SerialNumber.String(), serialBefore)
	}

	if err := os.WriteFile(certPath, serverCertV2, 0o600); err != nil {
		t.Fatalf("write rotated cert: %v", err)
	}
	if err := os.WriteFile(keyPath, serverKeyV2, 0o600); err != nil {
		t.Fatalf("write rotated key: %v", err)
	}

	if err := service.tlsReloader.Reload(); err != nil {
		t.Fatalf("reload tls cert: %v", err)
	}

	serialAfter := fetchServerCertSerial(t, service.RelayAddr(), rootCAs)
	if serialAfter != certV2.SerialNumber.String() {
		t.Fatalf("expected rotated cert serial %s, got %s", certV2.SerialNumber.String(), serialAfter)
	}
}

func generateCertificateAuthority(t *testing.T, commonName string) ([]byte, []byte, *x509.Certificate, *rsa.PrivateKey) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate ca key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create ca cert: %v", err)
	}

	caCert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse ca cert: %v", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	return certPEM, keyPEM, caCert, privateKey
}

func generateSignedCertificate(t *testing.T, caCert *x509.Certificate, caKey *rsa.PrivateKey, commonName string, client bool) ([]byte, []byte, *x509.Certificate) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{commonName},
	}
	if client {
		template.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		template.DNSNames = nil
	}

	der, err := x509.CreateCertificate(rand.Reader, template, caCert, &privateKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create signed cert: %v", err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse signed cert: %v", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	return certPEM, keyPEM, cert
}

func writePEMFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write pem file %s: %v", name, err)
	}
	return path
}

func fetchServerCertSerial(t *testing.T, addr string, rootCAs *x509.CertPool) string {
	t.Helper()
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("split addr: %v", err)
	}
	conn, err := tls.Dial("tcp", addr, &tls.Config{RootCAs: rootCAs, ServerName: "relay.local"})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}
	defer conn.Close()
	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		t.Fatalf("peer certificate missing for host %s", host)
	}
	return state.PeerCertificates[0].SerialNumber.String()
}
