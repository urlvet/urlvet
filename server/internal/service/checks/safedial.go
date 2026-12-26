package checks

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// SSRF protection. Every connection whose address comes from outside (a
// scanned link, a redirect, a WHOIS referral, a page open in Chrome) must be
// opened with SafeDialContext, which refuses addresses that aren't on the
// public internet: cloud metadata services, the cache, the local network.

// ErrBlockedAddress means a host leads to a private or reserved address. It
// doesn't say which: errors can reach users, and that would let them look up
// internal names.
var ErrBlockedAddress = errors.New("address is not on the public internet")

// blockedPrefixes are the ranges that must never be dialed.
var blockedPrefixes = func() []netip.Prefix {
	cidrs := []string{
		"0.0.0.0/8",        // "this" network; Linux routes 0.0.0.0 to loopback
		"10.0.0.0/8",       // RFC 1918 private
		"100.64.0.0/10",    // shared address space (CGN), Alibaba Cloud metadata
		"127.0.0.0/8",      // loopback
		"168.63.129.16/32", // Azure's internal wire server, on a public address
		"169.254.0.0/16",   // link-local: AWS, GCP, Azure, DigitalOcean metadata
		"172.16.0.0/12",    // RFC 1918 private
		"192.0.0.0/24",     // IETF protocol assignments
		"192.0.2.0/24",     // documentation
		"192.88.99.0/24",   // 6to4 relays
		"192.168.0.0/16",   // RFC 1918 private
		"198.18.0.0/15",    // benchmark testing
		"198.51.100.0/24",  // documentation
		"203.0.113.0/24",   // documentation
		"224.0.0.0/4",      // multicast
		"240.0.0.0/4",      // reserved, broadcast

		// All of IPv6 outside 2000::/3 is refused by IsPublicAddr. These are
		// the special ranges inside it.
		"2001::/23",     // IETF protocol assignments, including Teredo
		"2001:db8::/32", // documentation
		"2002::/16",     // 6to4: carries an IPv4 address, private ones too
		"3fff::/20",     // documentation
	}
	out := make([]netip.Prefix, len(cidrs))
	for i, c := range cidrs {
		out[i] = netip.MustParsePrefix(c)
	}
	return out
}()

// globalUnicast6 is the only IPv6 space given out for the public internet.
// Everything else is loopback, "::" (which Linux also routes to loopback),
// private, link-local or multicast.
var globalUnicast6 = netip.MustParsePrefix("2000::/3")

// nat64 wraps an IPv4 address in its last four bytes. IPv6-only servers reach
// ordinary IPv4 sites this way, so the address inside is what gets judged.
var nat64 = netip.MustParsePrefix("64:ff9b::/96")

// IsPublicAddr reports whether an address is on the public internet.
func IsPublicAddr(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("") // ::ffff:127.0.0.1 is 127.0.0.1
	if nat64.Contains(addr) {
		b := addr.As16()
		addr = netip.AddrFrom4([4]byte(b[12:]))
	}
	if !addr.IsValid() || (addr.Is6() && !globalUnicast6.Contains(addr)) {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(addr) {
			return false
		}
	}
	return true
}

// ResolvePublic looks a host up and returns its addresses, or
// ErrBlockedAddress if any of them isn't public.
func ResolvePublic(ctx context.Context, host string) ([]netip.Addr, error) {
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, &net.DNSError{Err: "no addresses", Name: host, IsNotFound: true}
	}
	for _, a := range addrs {
		if !IsPublicAddr(a) {
			return nil, ErrBlockedAddress
		}
	}
	return addrs, nil
}

// SafeDialContext wraps a Dialer's DialContext to refuse addresses that aren't
// public. The name is resolved once and the checked address is dialed
// directly, so a second DNS answer can't swap in a private one (rebinding).
func SafeDialContext(d *net.Dialer) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := ResolvePublic(ctx, host)
		if err != nil {
			return nil, err
		}
		return d.DialContext(ctx, network, net.JoinHostPort(ips[0].Unmap().String(), port))
	}
}

// idleConnTimeout closes kept-alive connections soon after a check: transports
// here last for one scan, and Go keeps idle connections forever by default.
const idleConnTimeout = 10 * time.Second

// NewSafeHTTPClient returns an *http.Client that blocks SSRF.
// Use for plain fetches that don't need a custom CheckRedirect or transport.
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: newSafeTransport(),
	}
}

// newSafeTransport returns an *http.Transport with SSRF-safe DialContext.
// Use when building a custom http.Client (e.g. one with a CheckRedirect hook).
func newSafeTransport() *http.Transport {
	return &http.Transport{
		DialContext:           SafeDialContext(&net.Dialer{Timeout: 5 * time.Second}),
		ResponseHeaderTimeout: 5 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		IdleConnTimeout:       idleConnTimeout,
	}
}
