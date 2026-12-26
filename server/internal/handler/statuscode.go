package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/urlvet/urlvet/internal/logger"
	"github.com/urlvet/urlvet/internal/service/checks"
)

// CheckStatusCodeHandler fetches the URL and returns its HTTP status code.
//
//	@Summary		HTTP status code check
//	@Tags			Security
//	@Produce		json
//	@Param			url	query		string	true	"URL to check"
//	@Success		200	{object}	map[string]any
//	@Failure		400	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/status-code [get]
func CheckStatusCodeHandler(c *gin.Context) {
	rawURL := c.Query("url")
	if rawURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url query param is required"})
		return
	}

	_, isValid, err := checks.IsValidURL(rawURL)
	if err != nil || !isValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url"})
		return
	}

	statusCode, statusText, isSuccess, isRedirect, err := checks.GetStatusCode(rawURL)
	if err != nil {
		logger.Warn("status code check failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reach the site"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status_code": statusCode,
		"status_text": statusText,
		"is_success":  isSuccess,
		"is_redirect": isRedirect,
	})
}
