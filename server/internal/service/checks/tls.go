package checks

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

// PageFormResult summarizes page-level findings
type TLSResult struct {
	Present          bool
	Issuer           string
	AgeDays          int
	HostnameMismatch bool
}

// dialTLS opens a TLS connection to host (port 443 unless it names one) for
// reading its certificate, which callers verify themselves. The host comes
// from a scanned link, so it goes through the same SSRF checks as page fetches.
func dialTLS(host string) (*tls.Conn, error) {
	name, port, err := net.SplitHostPort(host)
	if err != nil {
		name, port = host, "443"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	raw, err := SafeDialContext(&net.Dialer{Timeout: 5 * time.Second})(ctx, "tcp", net.JoinHostPort(name, port))
	if err != nil {
		return nil, err
	}
	conn := tls.Client(raw, &tls.Config{
		ServerName:         name,
		InsecureSkipVerify: true, // callers validate the chain and hostname
	})
	if err := conn.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, err
	}
	return conn, nil
}

func GetTLSInfo(domain string) (TLSResult, error) {
	res := TLSResult{}
	conn, err := dialTLS(domain)
	if err != nil {
		return res, fmt.Errorf("TLS connection failed: %v", err)
	}
	defer conn.Close()

	// Grab peer certificates
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return res, nil
	}
	cert := certs[0]

	// Presence
	present := true
	var issuer string
	var hostnameMismatch bool

	// Issuer
	if len(cert.Issuer.Organization) > 0 {
		issuer = cert.Issuer.Organization[0]
	} else {
		issuer = cert.Issuer.CommonName
	}

	// Age (in days since NotBefore)
	ageDays := int(time.Since(cert.NotBefore).Hours() / 24)

	// Hostname mismatch
	if err := cert.VerifyHostname(domain); err != nil {
		hostnameMismatch = true
	} else {
		hostnameMismatch = false
	}

	res = TLSResult{
		Present:          present,
		Issuer:           issuer,
		AgeDays:          ageDays,
		HostnameMismatch: hostnameMismatch,
	}

	return res, nil
}
