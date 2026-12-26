package screenshot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/urlvet/urlvet/internal/constants"
	"github.com/urlvet/urlvet/internal/logger"
	"github.com/urlvet/urlvet/internal/service/checks"
)

const (
	// maxConcurrent is how many pages Chrome has open at once.
	maxConcurrent = 5
	// maxWait is how long a request waits for one of them to finish.
	maxWait = 15 * time.Second
)

// ErrBusy means every slot stayed taken; trying again shortly may work.
var ErrBusy = errors.New("too many screenshots in progress")

// Service manages screenshot operations with a shared browser allocator
type Service struct {
	allocCtx    context.Context
	allocCancel context.CancelFunc
	proxy       *egressProxy
	slots       chan struct{} // one per page open at a time
	stopPrune   chan struct{}
	mu          sync.RWMutex
	initialized bool
}

var (
	// Default service instance (singleton pattern)
	defaultService    *Service
	defaultServiceErr error
	serviceOnce       sync.Once
)

// NewService creates a new screenshot service with a shared browser allocator
func NewService(chromeURL string) (*Service, error) {
	// Chrome opens its own connections, so the SSRF checks on the backend's
	// fetches don't cover it. All of its traffic goes through this proxy.
	proxy, err := startEgressProxy(chromeURL)
	if err != nil {
		return nil, fmt.Errorf("starting screenshot proxy: %w", err)
	}

	var allocCtx context.Context
	var allocCancel context.CancelFunc

	if chromeURL != "" {
		// Use remote allocator for enhanced sandboxing (e.g., separate container)
		logger.Info("initializing remote screenshot service", "url", chromeURL)
		allocCtx, allocCancel = chromedp.NewRemoteAllocator(context.Background(), chromeURL)
	} else {
		// Fallback to local allocator
		logger.Info("initializing local screenshot service")
		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.NoSandbox,
			chromedp.Headless,
			chromedp.DisableGPU,
			// WebRTC would otherwise send UDP around the proxy. The Compose
			// files pass the same flag to the remote Chrome.
			chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
			chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		)
		allocCtx, allocCancel = chromedp.NewExecAllocator(context.Background(), opts...)
	}

	service := &Service{
		allocCtx:    allocCtx,
		allocCancel: allocCancel,
		proxy:       proxy,
		slots:       make(chan struct{}, maxConcurrent),
		stopPrune:   make(chan struct{}),
		initialized: true,
	}
	go service.pruneLoop()

	return service, nil
}

// GetService returns the default service instance (singleton)
func GetService() (*Service, error) {
	serviceOnce.Do(func() {
		chromeURL := os.Getenv("CHROME_URL")
		defaultService, defaultServiceErr = NewService(chromeURL)
	})
	return defaultService, defaultServiceErr
}

// Close shuts down the browser allocator
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.allocCancel != nil {
		s.allocCancel()
	}
	if s.proxy != nil {
		s.proxy.Close()
	}
	if s.stopPrune != nil {
		close(s.stopPrune)
		s.stopPrune = nil
	}
	return nil
}

// screenshotDir is where page screenshots are cached on disk.
var screenshotDir = filepath.Join(".", "tmp", "screenshots")

// pruneLoop deletes expired screenshots on start-up and then every hour.
func (s *Service) pruneLoop() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		PruneScreenshots(screenshotDir, constants.ScreenshotTTL)
		select {
		case <-ticker.C:
		case <-s.stopPrune:
			return
		}
	}
}

// PruneScreenshots removes screenshot files older than ttl from dir and
// returns how many were deleted. Screenshots name the pages they show, so
// they are kept no longer than other cached scan data.
func PruneScreenshots(dir string, ttl time.Duration) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	removed := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) < ttl {
			continue
		}
		if os.Remove(filepath.Join(dir, e.Name())) == nil {
			removed++
		}
	}
	return removed
}

// GetScreenshotPath returns the file path for a URL's screenshot. The name is
// a hash of the whole URL: a readable, shortened name would let two addresses
// share a file (my-bank.com and my.bank.com), so one could show the other's
// page.
func GetScreenshotPath(url string) string {
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(screenshotDir, "screenshot-"+hex.EncodeToString(sum[:])+".png")
}

// validateURL ensures the URL is safe to navigate to
func validateURL(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", errors.New("invalid URL format")
	}

	// Enforce scheme allowlist (security critical)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("only http and https schemes are allowed")
	}

	return parsed.String(), nil
}

// TakeScreenshot takes a screenshot and returns the image bytes
// It first checks if a cached screenshot exists, otherwise takes a new one
func (s *Service) TakeScreenshot(ctx context.Context, rawURL string) ([]byte, error) {
	// Validate and normalize URL
	validatedURL, err := validateURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("URL validation failed: %w", err)
	}

	// Refuse private addresses up front, so callers get a clear error. The
	// proxy is what enforces it: it also sees redirects, frames and scripts.
	if err := checkPublic(ctx, validatedURL); err != nil {
		return nil, err
	}

	// Check if cached screenshot exists
	filePath := GetScreenshotPath(validatedURL)
	if fileInfo, err := os.Stat(filePath); err == nil && !fileInfo.IsDir() &&
		time.Since(fileInfo.ModTime()) < constants.ScreenshotTTL {
		// File exists, read and return it
		imageBytes, err := os.ReadFile(filePath)
		if err == nil {
			return imageBytes, nil
		}
		// If read fails, continue to take new screenshot
	}

	// Ensure service is initialized
	s.mu.RLock()
	if !s.initialized {
		s.mu.RUnlock()
		return nil, errors.New("screenshot service not initialized")
	}
	allocCtx := s.allocCtx
	s.mu.RUnlock()

	// Each open page costs Chrome a lot of memory, so only a few at a time.
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-time.After(maxWait):
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	proxyURL, err := s.proxy.URL()
	if err != nil {
		return nil, fmt.Errorf("screenshot proxy: %w", err)
	}

	// Connect to the browser first; a browser context can only be made on an
	// open connection.
	browserCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Timeout to prevent hanging (increased for slow pages)
	browserCtx, cancel = context.WithTimeout(browserCtx, 30*time.Second)
	defer cancel()
	if err := chromedp.Run(browserCtx); err != nil {
		return nil, fmt.Errorf("connecting to chrome: %w", err)
	}

	// A browser context of its own, like an incognito window: cookies and
	// storage don't carry over between scans, and everything in it, pop-ups
	// included, goes through the proxy. "<-loopback>" removes Chrome's built-in
	// exception that would send localhost around the proxy.
	pageCtx, cancel := chromedp.NewContext(browserCtx, chromedp.WithNewBrowserContext(
		func(p *target.CreateBrowserContextParams) *target.CreateBrowserContextParams {
			return p.WithProxyServer(proxyURL).WithProxyBypassList("<-loopback>")
		}))
	defer cancel()

	var buf []byte

	// Configure viewport and anti-bot measures
	err = chromedp.Run(pageCtx,
		// Set desktop viewport for consistent screenshots
		chromedp.EmulateViewport(1366, 768),
		// Anti-bot hardening
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Remove webdriver flag
			return chromedp.Evaluate(`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`, nil).Do(ctx)
		}),
		// Navigate to URL
		chromedp.Navigate(validatedURL),
		// Wait for page to be ready (better than Sleep)
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Wait for network idle (more reliable for JS-heavy pages)
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Wait a bit for dynamic content, but with timeout
			select {
			case <-time.After(2 * time.Second):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}),
		// Take screenshot with quality 90, but limit height to prevent memory issues
		// Using viewport screenshot instead of full page for memory safety
		chromedp.CaptureScreenshot(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("screenshot capture failed: %w", err)
	}

	// Save screenshot to cache for future use
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		// If we can't create directory, still return the screenshot
		return buf, nil
	}

	// Try to save, but don't fail if save fails
	if err := os.WriteFile(filePath, buf, 0o600); err != nil {
		logger.Warn("failed to cache screenshot", "err", err)
	}

	return buf, nil
}

// checkPublic returns checks.ErrBlockedAddress if the URL's host leads to a
// private address.
func checkPublic(ctx context.Context, rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err = checks.ResolvePublic(ctx, parsed.Hostname())
	return err
}

// TakeScreenshot is a convenience function that uses the default service
func TakeScreenshot(ctx context.Context, rawURL string) ([]byte, error) {
	service, err := GetService()
	if err != nil {
		return nil, fmt.Errorf("failed to get screenshot service: %w", err)
	}
	return service.TakeScreenshot(ctx, rawURL)
}
