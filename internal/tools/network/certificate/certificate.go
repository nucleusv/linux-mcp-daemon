package certificate

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/nucleusv/linux-mcp-daemon/internal/netpolicy"
)

type arguments struct {
	Host    string `json:"host"`
	Port    *int   `json:"port"`
	Timeout *int   `json:"timeout"`
	// The daemon injects this after stripping any caller-supplied value.
	NetworkPolicy *netpolicy.Policy `json:"_network_policy,omitempty"`
}

type names struct {
	DNS   []string `json:"dns,omitempty"`
	IP    []net.IP `json:"ip,omitempty"`
	Email []string `json:"email,omitempty"`
	URI   []string `json:"uri,omitempty"`
}

type verification struct {
	Verified        bool   `json:"verified"`
	HostnameMatches bool   `json:"hostname_matches"`
	ChainValid      bool   `json:"chain_valid"`
	Error           string `json:"error,omitempty"`
}

type report struct {
	Host         string       `json:"host"`
	Port         int          `json:"port"`
	Subject      string       `json:"subject"`
	Issuer       string       `json:"issuer"`
	SANs         names        `json:"sans"`
	NotBefore    time.Time    `json:"not_before"`
	NotAfter     time.Time    `json:"not_after"`
	CheckedAt    time.Time    `json:"checked_at"`
	Validity     string       `json:"validity"`
	Verification verification `json:"verification"`
}

// Inspect reports the certificate from a single TLS connection to the target.
func Inspect(argsJSON []byte) (string, error) {
	var args arguments
	if err := json.Unmarshal(argsJSON, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}

	host := strings.TrimSpace(args.Host)
	if host == "" {
		return "", errors.New("host argument is required")
	}
	if strings.ContainsAny(host, "[]/%\\?#@") ||
		strings.IndexFunc(host, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 ||
		strings.Contains(host, ":") && net.ParseIP(host) == nil {
		return "", errors.New("host must be a hostname or bare IP address")
	}
	port := 443
	if args.Port != nil {
		port = *args.Port
	}
	if port < 1 || port > 65535 {
		return "", errors.New("port must be an integer from 1 to 65535")
	}
	timeout := 5
	if args.Timeout != nil {
		timeout = *args.Timeout
	}
	if timeout < 1 || timeout > 20 {
		return "", errors.New("timeout must be an integer from 1 to 20 seconds")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	result, err := probe(ctx, host, port, args.NetworkPolicy, nil)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(result)
	return string(data), err
}

func probe(ctx context.Context, host string, port int, policy *netpolicy.Policy, roots *x509.CertPool) (report, error) {
	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := policy.DialContext(ctx, "tcp", target)
	if err != nil {
		return report{}, fmt.Errorf("connect to %s: %w", target, err)
	}
	defer conn.Close()

	tlsConn := tls.Client(conn, &tls.Config{ServerName: host, RootCAs: roots})
	handshakeErr := tlsConn.HandshakeContext(ctx)

	var chain []*x509.Certificate
	if handshakeErr == nil {
		chain = tlsConn.ConnectionState().PeerCertificates
	} else {
		var rejected *tls.CertificateVerificationError
		if !errors.As(handshakeErr, &rejected) {
			return report{}, fmt.Errorf("TLS handshake with %s: %w", target, handshakeErr)
		}
		// Read the rejected chain from the normal verifier's diagnostic error.
		// The connection was rejected and is never used for application data.
		chain = rejected.UnverifiedCertificates
	}
	if len(chain) == 0 {
		return report{}, fmt.Errorf("TLS handshake with %s returned no peer certificate", target)
	}

	now := time.Now().UTC()
	leaf := chain[0]
	sans := names{DNS: leaf.DNSNames, IP: leaf.IPAddresses, Email: leaf.EmailAddresses}
	for _, uri := range leaf.URIs {
		sans.URI = append(sans.URI, uri.String())
	}
	validity := "valid"
	switch {
	case now.Before(leaf.NotBefore):
		validity = "not_yet_valid"
	case now.After(leaf.NotAfter):
		validity = "expired"
	}
	result := report{
		Host: host, Port: port, Subject: leaf.Subject.String(), Issuer: leaf.Issuer.String(),
		SANs: sans, NotBefore: leaf.NotBefore.UTC(), NotAfter: leaf.NotAfter.UTC(),
		CheckedAt: now, Validity: validity,
		Verification: verification{Verified: true, HostnameMatches: true, ChainValid: true},
	}
	if handshakeErr != nil {
		intermediates := x509.NewCertPool()
		for _, cert := range chain[1:] {
			intermediates.AddCert(cert)
		}
		_, chainErr := leaf.Verify(x509.VerifyOptions{
			Roots: roots, Intermediates: intermediates, CurrentTime: now,
		})
		result.Verification = verification{
			HostnameMatches: leaf.VerifyHostname(host) == nil,
			ChainValid:      chainErr == nil,
			Error:           handshakeErr.Error(),
		}
	}
	return result, nil
}
