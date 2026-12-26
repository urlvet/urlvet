package domaininfo

import (
	"context"
	"io"
	"net"
	"time"

	"github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
	"github.com/urlvet/urlvet/internal/service/checks"
)

const whoisTimeout = 10 * time.Second

// whoisDialer connects to WHOIS servers. The library follows whatever referral
// server a WHOIS answer names, so the address can't be trusted: private
// addresses are refused and the size of the answer is bounded.
type whoisDialer struct{}

func (whoisDialer) Dial(network, addr string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), whoisTimeout)
	defer cancel()
	conn, err := checks.SafeDialContext(&net.Dialer{Timeout: whoisTimeout})(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	return &limitedConn{Conn: conn, r: io.LimitReader(conn, maxResponseSize)}, nil
}

type limitedConn struct {
	net.Conn
	r io.Reader
}

func (c *limitedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

var whoisClient = whois.NewClient().SetDialer(whoisDialer{}).SetTimeout(whoisTimeout)

func GetWhoisData(domain string) (*RegistrationData, error) {
	raw, err := whoisClient.Whois(domain)
	if err != nil {
		return nil, err
	}

	whoisData, err := whoisparser.Parse(raw)
	if err != nil {
		return nil, err
	}

	if whoisData.Domain == nil {
		return nil, err
	}

	var registrarName string
	if whoisData.Registrar != nil {
		registrarName = whoisData.Registrar.Name
	}

	// Parse WHOIS date strings to time.Time
	createdDate := parseWhoisDate(whoisData.Domain.CreatedDate)
	updatedDate := parseWhoisDate(whoisData.Domain.UpdatedDate)
	expiryDate := parseWhoisDate(whoisData.Domain.ExpirationDate)

	// Convert WHOIS data to RegistrationData format
	registrationData := &RegistrationData{
		Domain:      whoisData.Domain.Domain,
		Registrar:   registrarName,
		CreatedDate: createdDate,
		UpdatedDate: updatedDate,
		ExpiryDate:  expiryDate,
		Nameservers: whoisData.Domain.NameServers,
		Status:      whoisData.Domain.Status,
		DNSSEC:      whoisData.Domain.DNSSec,
		Raw:         raw,
		Source:      "WHOIS",
	}

	return registrationData, nil
}

// parseWhoisDate attempts to parse WHOIS date strings into time.Time
func parseWhoisDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}

	// Common WHOIS date formats
	layouts := []string{
		"2006-01-02T15:04:05Z",      // ISO8601
		"2006-01-02 15:04:05",       // Common format
		"2006-01-02",                // Date only
		"02-Jan-2006",               // WHOIS format
		"2006.01.02",                // Alternative
		"2006-01-02T15:04:05-07:00", // ISO8601 with timezone
		"2006-01-02T15:04:05",       // ISO8601 without timezone
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, dateStr); err == nil {
			return parsed
		}
	}

	// Return zero time if parsing fails
	return time.Time{}
}
