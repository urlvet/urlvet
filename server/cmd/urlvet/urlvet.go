// Package main is the entrypoint for the url.vet API.
//
//	@title			url.vet API
//	@version		1.0
//	@description	URL safety analysis API. Checks phishing signals, redirects, TLS, DNS, brand mismatches, and more.
//	@license.name	AGPL-3.0
//
//	@BasePath	/api/v1
//
//	@tag.name			Analysis
//	@tag.description	Full URL analysis
//	@tag.name			URL
//	@tag.description	URL structure checks
//	@tag.name			DNS
//	@tag.description	DNS and infrastructure checks
//	@tag.name			Security
//	@tag.description	Security protocol checks
//	@tag.name			Threat Intel
//	@tag.description	Threat intelligence lookups
//	@tag.name			Utility
//	@tag.description	Utility and administrative endpoints
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/urlvet/urlvet/internal/admintoken"
	_ "github.com/urlvet/urlvet/internal/docs" // swagger docs registration
	"github.com/urlvet/urlvet/internal/handler"
	"github.com/urlvet/urlvet/internal/logger"
	"github.com/urlvet/urlvet/internal/service/rank"
	"github.com/urlvet/urlvet/internal/service/screenshot"
	"github.com/urlvet/urlvet/internal/service/threatfeeds"
	"github.com/urlvet/urlvet/internal/service/typosquat"
)

func main() {
	// Load .env file if it exists (non-fatal if missing)
	dotenvErr := godotenv.Load("/app/.env")

	logger.Init()

	if dotenvErr != nil {
		logger.Info("no .env file found, using environment variables or defaults")
	}

	// Fail fast if required secrets are missing, before serving any requests.
	admintoken.Preload()

	// Initialize screenshot service (shared browser allocator)
	_, err := screenshot.GetService()
	if err != nil {
		logger.Warn("screenshot service init failed, continuing without it", "err", err)
	} else {
		logger.Info("screenshot service initialized")
		// Ensure cleanup on shutdown
		defer func() {
			service, _ := screenshot.GetService()
			if service != nil {
				service.Close()
			}
		}()
	}

	r := handler.SetupRouter()

	err = rank.LoadDomainRanks()
	if err != nil {
		logger.Fatal("failed to load domain ranks", "err", err)
	}

	if err := typosquat.LoadTopDomains(); err != nil {
		logger.Fatal("failed to load top domains", "err", err)
	}

	// Phishing and malware lists, loaded from disk now and refreshed in the background.
	feedsCtx, stopFeeds := context.WithCancel(context.Background())
	defer stopFeeds()
	threatfeeds.StartLocalFeeds(feedsCtx)

	// Get port from environment variable, default to 8080
	port := getEnv("PORT", "8080")
	addr := ":" + port

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Info("starting server", "addr", addr)
		// Not r.Run: it sets no timeouts, so clients that send their request
		// a byte at a time could hold connections open for free.
		srv := &http.Server{
			Addr:              addr,
			Handler:           r,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      90 * time.Second, // a slow scan plus its redirect, or a screenshot
			IdleTimeout:       2 * time.Minute,
			MaxHeaderBytes:    64 << 10,
		}
		if err := srv.ListenAndServe(); err != nil {
			logger.Fatal("server error", "err", err)
		}
	}()

	// Wait for interrupt signal
	<-sigChan
	logger.Info("shutting down server")

	// Cleanup screenshot service
	service, _ := screenshot.GetService()
	if service != nil {
		service.Close()
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
