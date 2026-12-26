package checks

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestIsPublicAddr(t *testing.T) {
	blocked := []string{
		"169.254.169.254", // reported: DigitalOcean metadata through /screenshot
		"127.0.0.1", "0.0.0.0", "10.1.2.3", "172.17.0.1", "192.168.1.1",
		"100.100.100.200",      // Alibaba Cloud metadata
		"168.63.129.16",        // Azure wire server
		"::",                   // routed to loopback by Linux
		"::1",                  //
		"::ffff:127.0.0.1",     // IPv4-mapped
		"::127.0.0.1",          // IPv4-compatible
		"64:ff9b::a9fe:a9fe",   // NAT64 of 169.254.169.254
		"64:ff9b:1::a9fe:a9fe", // local-use NAT64
		"2002:7f00:1::",        // 6to4 of 127.0.0.1
		"fd00:ec2::254",        // AWS metadata
		"fe80::1", "fe80::1%eth0", "fec0::1", "ff02::1", "2001::1",
	}
	for _, s := range blocked {
		if IsPublicAddr(netip.MustParseAddr(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111", "2001:4860:4860::8888", "64:ff9b::808:808"} {
		if !IsPublicAddr(netip.MustParseAddr(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
	if IsPublicAddr(netip.Addr{}) {
		t.Error("the zero address should be blocked")
	}
}

// Every check that connects to a scanned host must refuse a private one.
func TestChecksRefusePrivateAddresses(t *testing.T) {
	hit := func(http.ResponseWriter, *http.Request) { t.Error("a check reached a loopback server") }
	plain := httptest.NewServer(http.HandlerFunc(hit))
	defer plain.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(hit))
	defer secure.Close()
	port := plain.URL[strings.LastIndex(plain.URL, ":"):]

	fetches := map[string]func(string) error{
		"content":   func(u string) error { _, err := GetPageFormInfo(u); return err },
		"redirects": func(u string) error { _, err := CheckRedirects(u); return err },
		"status":    func(u string) error { _, _, _, _, err := GetStatusCode(u); return err },
	}
	for name, fetch := range fetches {
		for _, u := range []string{plain.URL, "http://[::]" + port, "http://0.0.0.0" + port} {
			if err := fetch(u); !errors.Is(err, ErrBlockedAddress) {
				t.Errorf("%s of %s: got %v, want ErrBlockedAddress", name, u, err)
			}
		}
	}
	if _, err := SupportsHSTS(secure.URL); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("hsts: got %v, want ErrBlockedAddress", err)
	}
	if _, err := CheckHTTPCombined(plain.URL); err == nil {
		t.Error("combined HTTP check should fail")
	}

	host := strings.TrimPrefix(secure.URL, "https://")
	if _, err := dialTLS(host); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("tls: got %v, want ErrBlockedAddress", err)
	}
	if res, err := CheckTLSCombined(host); err == nil || res.TLSInfo.Present {
		t.Error("the TLS check read a private server's certificate")
	}
}

func TestBlockedAddressErrorHidesTheAddress(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := SafeDialContext(&net.Dialer{})(ctx, "tcp", "10.20.30.40:80")
	if !errors.Is(err, ErrBlockedAddress) || strings.Contains(err.Error(), "10.20.30.40") {
		t.Errorf("got %v", err)
	}
}
