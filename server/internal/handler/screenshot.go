package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/urlvet/urlvet/internal/logger"
	"github.com/urlvet/urlvet/internal/service/checks"
	"github.com/urlvet/urlvet/internal/service/screenshot"
)

func ScreenshotHandler(c *gin.Context) {
	rawURL := c.Query("url")
	if rawURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url query parameter is required"})
		return
	}

	// Basic URL validation (additional validation happens in TakeScreenshot)
	parsed, isValid, err := checks.IsValidURL(rawURL)
	if err != nil || !isValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid URL"})
		return
	}

	imageBytes, err := screenshot.TakeScreenshot(c.Request.Context(), parsed.String())
	switch {
	case errors.Is(err, checks.ErrBlockedAddress):
		c.JSON(http.StatusBadRequest, gin.H{"error": "this address is not on the public internet"})
		return
	case errors.Is(err, screenshot.ErrBusy):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "too many screenshots in progress, try again shortly"})
		return
	case err != nil:
		logger.Warn("screenshot failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to capture screenshot"})
		return
	}

	// Return the image as binary with proper content-type
	c.Data(http.StatusOK, "image/png", imageBytes)
}
