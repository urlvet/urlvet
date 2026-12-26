package domaininfo

import (
	"errors"
	"net"
	"testing"

	"github.com/urlvet/urlvet/internal/service/checks"
)

// A WHOIS answer can name any host as its referral server.
func TestWhoisDialerRefusesPrivateAddresses(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if _, err := (whoisDialer{}).Dial("tcp", ln.Addr().String()); !errors.Is(err, checks.ErrBlockedAddress) {
		t.Errorf("got %v, want ErrBlockedAddress", err)
	}
}
