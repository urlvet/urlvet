package screenshot

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/urlvet/urlvet/internal/service/checks"
)

func startTestProxy(t *testing.T) (*egressProxy, *http.Client) {
	t.Helper()
	p, err := startEgressProxy("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	raw, err := p.URL()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(raw)
	tr := &http.Transport{Proxy: func(*http.Request) (*url.URL, error) { return u, nil }}
	t.Cleanup(tr.CloseIdleConnections)
	return p, &http.Client{Transport: tr, Timeout: 5 * time.Second}
}

func TestProxyRefusesPrivateAddresses(t *testing.T) {
	secret := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the proxy reached a loopback server")
	}))
	defer secret.Close()
	port := secret.URL[strings.LastIndex(secret.URL, ":"):]

	_, client := startTestProxy(t)
	for _, u := range []string{
		"http://169.254.169.254/metadata/v1/public-keys", // as reported
		secret.URL, "http://[::]" + port, "http://0.0.0.0" + port,
		"https://127.0.0.1" + port, // CONNECT
	} {
		if resp, err := client.Get(u); err == nil {
			resp.Body.Close()
			t.Errorf("%s: got HTTP %d, want a dropped connection", u, resp.StatusCode)
		}
	}
}

func TestProxyForwards(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Forwarded-For") != "" {
			t.Error("the proxy gave itself away")
		}
		io.WriteString(w, "hello from "+r.Host)
	}))
	defer site.Close()

	p, client := startTestProxy(t)
	p.dial = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, site.Listener.Addr().String())
	}

	resp, err := client.Get("http://example.com/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "hello from example.com" {
		t.Errorf("plain: got %q", body)
	}

	// The same through a tunnel, as for HTTPS.
	conn, err := net.Dial("tcp", "127.0.0.1:"+p.port)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(conn, "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n\r\n")
	br := bufio.NewReader(conn)
	if resp, err = http.ReadResponse(br, &http.Request{Method: http.MethodConnect}); err != nil || resp.StatusCode != 200 {
		t.Fatalf("CONNECT: %v %v", resp, err)
	}
	io.WriteString(conn, "GET / HTTP/1.1\r\nHost: tunnelled\r\nConnection: close\r\n\r\n")
	if resp, err = http.ReadResponse(br, nil); err != nil {
		t.Fatal(err)
	}
	if body, _ = io.ReadAll(resp.Body); string(body) != "hello from tunnelled" {
		t.Errorf("tunnel: got %q", body)
	}
}

func TestProxyOnlyServesChrome(t *testing.T) {
	local := &egressProxy{}
	remote := &egressProxy{chromeHost: "172.20.0.5:9222"}
	tests := []struct {
		p    *egressProxy
		peer string
		want bool
	}{
		{local, "127.0.0.1:5000", true},
		{local, "172.20.0.5:5000", false},
		{remote, "172.20.0.5:5000", true},
		{remote, "[::ffff:172.20.0.5]:5000", true},
		{remote, "172.20.0.6:5000", false},
		{remote, "8.8.8.8:5000", false},
		{remote, "nonsense", false},
	}
	for _, tt := range tests {
		if got := tt.p.fromChrome(context.Background(), tt.peer); got != tt.want {
			t.Errorf("chrome %q, peer %s: got %v, want %v", tt.p.chromeHost, tt.peer, got, tt.want)
		}
	}
}

func TestTakeScreenshotRefusesPrivateAddresses(t *testing.T) {
	s := &Service{} // refused before Chrome is needed
	for _, u := range []string{"http://169.254.169.254/metadata/v1/public-keys", "http://127.0.0.1:8080/", "http://[::1]/"} {
		if _, err := s.TakeScreenshot(context.Background(), u); !errors.Is(err, checks.ErrBlockedAddress) {
			t.Errorf("%s: got %v, want ErrBlockedAddress", u, err)
		}
	}
}

func TestScreenshotPathsDontCollide(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("a", 120)
	for _, pair := range [][2]string{
		{"https://my-bank.com", "https://my.bank.com"},
		{"https://a.com/b/c", "https://a.com/b-c"},
		{long + "?token=1", long + "?token=2"},
	} {
		if GetScreenshotPath(pair[0]) == GetScreenshotPath(pair[1]) {
			t.Errorf("%s and %s share a screenshot", pair[0], pair[1])
		}
	}
}

// Drives a real Chrome. Run with TEST_CHROME_URL=ws://host:9222 and
// TEST_PAGE_DIAL=host:port of a server standing in for every public site.
func TestChromeCannotReachPrivateAddresses(t *testing.T) {
	chromeURL, site := os.Getenv("TEST_CHROME_URL"), os.Getenv("TEST_PAGE_DIAL")
	if chromeURL == "" || site == "" {
		t.Skip("TEST_CHROME_URL and TEST_PAGE_DIAL not set")
	}
	screenshotDir = t.TempDir()
	s, err := NewService(chromeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	safe := s.proxy.dial
	s.proxy.dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if strings.HasPrefix(addr, "1.1.1.1:") {
			return (&net.Dialer{}).DialContext(ctx, network, site)
		}
		return safe(ctx, network, addr)
	}

	if png, err := s.TakeScreenshot(context.Background(), "http://1.1.1.1/page"); err != nil || len(png) == 0 {
		t.Fatalf("public page: %d bytes, %v", len(png), err)
	}
	if _, err := s.TakeScreenshot(context.Background(), "http://1.1.1.1/redirect"); err == nil {
		t.Error("a redirect to a private address was followed")
	}
}
