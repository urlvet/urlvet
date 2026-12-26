package screenshot

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"time"

	"github.com/urlvet/urlvet/internal/service/checks"
)

// egressProxy is the HTTP proxy Chrome loads pages through. It opens every
// connection with the SSRF-safe dialer, so nothing a page does (redirects,
// frames, fetch, WebSockets, a name that later resolves elsewhere) can reach
// a private address. Checking the submitted URL alone can't promise that.
type egressProxy struct {
	server     *http.Server
	port       string
	chromeHost string // host:port of a remote Chrome; "" when Chrome runs here
	dial       func(ctx context.Context, network, addr string) (net.Conn, error)
	forward    *httputil.ReverseProxy
}

// maxTunnelTime closes tunnels a page leaves open; a screenshot is over by then.
const maxTunnelTime = time.Minute

// startEgressProxy starts the proxy on a free port. chromeURL is the remote
// Chrome's DevTools address, or "" for a local one.
func startEgressProxy(chromeURL string) (*egressProxy, error) {
	p := &egressProxy{dial: checks.SafeDialContext(&net.Dialer{Timeout: 10 * time.Second})}
	listen := "127.0.0.1:0"
	if chromeURL != "" {
		u, err := url.Parse(chromeURL)
		if err != nil {
			return nil, err
		}
		port := u.Port()
		if port == "" {
			port = "80"
		}
		p.chromeHost = net.JoinHostPort(u.Hostname(), port)
		listen = ":0" // Chrome connects from its own container; see fromChrome
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return nil, err
	}
	_, p.port, _ = net.SplitHostPort(ln.Addr().String())

	quiet := log.New(io.Discard, "", 0) // these logs would name the pages scanned
	p.forward = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {}, // sent on as is, with no X-Forwarded-For
		Transport: &http.Transport{
			DialContext:           func(ctx context.Context, n, a string) (net.Conn, error) { return p.dial(ctx, n, a) },
			ResponseHeaderTimeout: 25 * time.Second,
			IdleConnTimeout:       10 * time.Second,
			DisableCompression:    true,
		},
		// Drop the connection rather than answer: Chrome would show an error
		// body as if the site had sent it, and we'd screenshot that.
		ErrorHandler: func(http.ResponseWriter, *http.Request, error) { panic(http.ErrAbortHandler) },
		ErrorLog:     quiet,
	}
	p.server = &http.Server{Handler: p, ReadHeaderTimeout: 10 * time.Second, ErrorLog: quiet}
	go p.server.Serve(ln)
	return p, nil
}

// URL is the proxy's address as Chrome sees it: the address this machine uses
// to reach Chrome. Looked up each time, since containers can change address.
func (p *egressProxy) URL() (string, error) {
	host := "127.0.0.1"
	if p.chromeHost != "" {
		// Connecting a UDP socket sends nothing; it only picks the route.
		conn, err := net.Dial("udp", p.chromeHost)
		if err != nil {
			return "", err
		}
		host, _, err = net.SplitHostPort(conn.LocalAddr().String())
		conn.Close()
		if err != nil {
			return "", err
		}
	}
	return "http://" + net.JoinHostPort(host, p.port), nil
}

func (p *egressProxy) Close() error { return p.server.Close() }

// fromChrome reports whether a connection comes from Chrome (or this machine).
// The port listens on every interface when Chrome is remote, and must not be
// an open proxy for anyone else who can reach it.
func (p *egressProxy) fromChrome(ctx context.Context, remoteAddr string) bool {
	peer, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return false
	}
	ip := peer.Addr().Unmap().WithZone("")
	if ip.IsLoopback() {
		return true
	}
	if p.chromeHost == "" {
		return false
	}
	host, _, _ := net.SplitHostPort(p.chromeHost)
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if a.Unmap() == ip {
			return true
		}
	}
	return false
}

func (p *egressProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !p.fromChrome(r.Context(), r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	switch {
	case r.Method == http.MethodConnect:
		p.tunnel(w, r)
	case r.URL.Scheme == "http" && r.URL.Host != "":
		p.forward.ServeHTTP(w, r)
	default:
		http.Error(w, "not a proxy request", http.StatusBadRequest)
	}
}

// tunnel passes HTTPS and WebSocket connections through untouched.
func (p *egressProxy) tunnel(w http.ResponseWriter, r *http.Request) {
	upstream, err := p.dial(r.Context(), "tcp", r.Host)
	if err != nil {
		http.Error(w, "cannot connect", http.StatusBadGateway)
		return
	}
	defer upstream.Close()
	client, buffered, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "cannot connect", http.StatusInternalServerError)
		return
	}
	defer client.Close()

	deadline := time.Now().Add(maxTunnelTime)
	_ = client.SetDeadline(deadline)
	_ = upstream.SetDeadline(deadline)
	if _, err := io.WriteString(client, "HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		return
	}

	done := make(chan struct{}, 2)
	go func() { io.Copy(upstream, buffered); done <- struct{}{} }()
	go func() { io.Copy(client, upstream); done <- struct{}{} }()
	<-done // either side closing ends the tunnel
}
