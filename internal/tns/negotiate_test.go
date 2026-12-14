package tns

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log/slog"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/xo/oracle/internal/config"
)

// TestNegotiate does the TLS handshake of negotiate against a server whose
// certificate names one host. It is sijms/go-ora#757: negotiate wrote
// ServerName into the *tls.Config of the caller. It is also sijms/go-ora#765:
// after a listener redirect, TLS checked the certificate against the address
// of the redirect, where it must check the host of the DSN, which the
// configuration names as its ServerName.
func TestNegotiate(t *testing.T) {
	cert, roots := testCertificate(t, "db.test")
	tests := []struct {
		name       string
		addr       string
		serverName string
		ok         bool
	}{
		{"the host of the DSN", "db.test", "", true},
		{"a redirect, with the host of the DSN", "10.0.0.5", "db.test", true},
		{"a redirect, with no host", "10.0.0.5", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tlsConfig := &tls.Config{RootCAs: roots, ServerName: test.serverName}
			session := NewSession(&config.ConnectionConfig{
				DatabaseInfo: config.DatabaseInfo{Servers: []config.ServerAddr{{Addr: test.addr, Port: 1521}}},
				SessionInfo:  config.SessionInfo{TLSConfig: tlsConfig},
			}, slog.New(slog.DiscardHandler))
			// a connection over TCP, whose buffers let the client write
			// its alert while the server writes the rest of its flight
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			done := make(chan error, 1)
			go func() {
				server, err := l.Accept()
				if err != nil {
					done <- err
					return
				}
				defer server.Close()
				_ = server.SetDeadline(time.Now().Add(10 * time.Second))
				done <- tls.Server(server, &tls.Config{Certificates: []tls.Certificate{cert}}).Handshake()
			}()
			client, err := net.Dial("tcp", l.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			_ = client.SetDeadline(time.Now().Add(10 * time.Second))
			session.conn = client
			session.negotiate()
			err = session.sslConn.Handshake()
			if test.ok && err != nil {
				t.Errorf("got %v, want no error", err)
			}
			if !test.ok && err == nil {
				t.Error("the handshake took a certificate for another host")
			}
			client.Close()
			<-done
			if tlsConfig.ServerName != test.serverName {
				t.Errorf("the ServerName of the caller is %q, want %q", tlsConfig.ServerName, test.serverName)
			}
		})
	}
}

// testCertificate returns a self-signed certificate for host, and a pool
// that holds it.
func testCertificate(t *testing.T, host string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: host},
		DNSNames:              []string{host},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, roots
}
