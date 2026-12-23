package certificate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/netpolicy"
)

func TestProbeVerifiesAndReportsCertificates(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	for _, tc := range []struct {
		name, certName, validity           string
		notBefore, notAfter                time.Time
		trustedRoot, verified, nameMatches bool
		chainValid                         bool
	}{
		{"valid", "localhost", "valid", now.Add(-time.Hour), now.Add(time.Hour), true, true, true, true},
		{"expired", "localhost", "expired", now.Add(-2 * time.Hour), now.Add(-time.Hour), true, false, true, false},
		{"wrong name", "other.example", "valid", now.Add(-time.Hour), now.Add(time.Hour), true, false, false, true},
		{"untrusted", "localhost", "valid", now.Add(-time.Hour), now.Add(time.Hour), false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port, roots, sni := startFixture(t, tc.certName, tc.notBefore, tc.notAfter)
			if !tc.trustedRoot {
				roots = x509.NewCertPool()
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			result, err := probe(ctx, "localhost", port, nil, roots)
			if err != nil {
				t.Fatal(err)
			}
			select {
			case name := <-sni:
				if name != "localhost" {
					t.Fatalf("SNI = %q, want localhost", name)
				}
			default:
				t.Fatal("server did not receive SNI")
			}
			if result.Subject != "CN="+tc.certName || result.Issuer != "CN=fixture CA" ||
				len(result.SANs.DNS) != 1 || result.SANs.DNS[0] != tc.certName ||
				!result.NotBefore.Equal(tc.notBefore) || !result.NotAfter.Equal(tc.notAfter) {
				t.Fatalf("unexpected certificate report: %+v", result)
			}
			if result.Validity != tc.validity || result.Verification.Verified != tc.verified ||
				result.Verification.HostnameMatches != tc.nameMatches ||
				result.Verification.ChainValid != tc.chainValid ||
				(result.Verification.Error == "") != tc.verified {
				t.Fatalf("unexpected verification: %+v, validity %q", result.Verification, result.Validity)
			}
		})
	}
}

func TestProbeDeniesTargetBeforeTLS(t *testing.T) {
	now := time.Now()
	port, roots, sni := startFixture(t, "localhost", now.Add(-time.Hour), now.Add(time.Hour))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := probe(ctx, "localhost", port, &netpolicy.Policy{DenyPrivate: true}, roots)
	if err == nil || !strings.Contains(err.Error(), "network policy") {
		t.Fatalf("expected a network policy error, got %v", err)
	}
	select {
	case name := <-sni:
		t.Fatalf("server unexpectedly received TLS SNI %q", name)
	default:
	}
}

func TestProbeHandshakeTimeout(t *testing.T) {
	// The listener accepts TCP at the kernel, but never completes TLS.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	port := listener.Addr().(*net.TCPAddr).Port
	_, err = probe(ctx, "127.0.0.1", port, nil, x509.NewCertPool())
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "TLS handshake") {
		t.Fatalf("expected a TLS handshake timeout, got %v", err)
	}
}

func TestInspectRejectsInvalidArguments(t *testing.T) {
	for _, raw := range []string{
		`{}`, `{"host":"https://localhost"}`, `{"host":"localhost:443"}`,
		`{"host":"localhost","port":0}`, `{"host":"localhost","port":65536}`,
		`{"host":"localhost","timeout":0}`, `{"host":"localhost","timeout":21}`,
	} {
		if _, err := Inspect([]byte(raw)); err == nil {
			t.Errorf("allowed invalid arguments: %s", raw)
		}
	}
}

func startFixture(t *testing.T, name string, notBefore, notAfter time.Time) (int, *x509.CertPool, <-chan string) {
	t.Helper()
	now := time.Now()
	caSpec := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fixture CA"},
		NotBefore: now.Add(-24 * time.Hour), NotAfter: now.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caPub, caKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caSpec, caSpec, caPub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	leafSpec := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: name},
		DNSNames: []string{name}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore: notBefore, NotAfter: notAfter,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafPub, leafKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafSpec, ca, leafPub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafKey}
	sni := make(chan string, 1)
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{
		Certificates: []tls.Certificate{cert},
		GetCertificate: func(client *tls.ClientHelloInfo) (*tls.Certificate, error) {
			select {
			case sni <- client.ServerName:
			default:
			}
			return &cert, nil
		},
	}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server.Listener.Addr().(*net.TCPAddr).Port, roots, sni
}
