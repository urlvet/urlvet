package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/urlvet/urlvet/internal/metrics"
)

// PrometheusMiddleware records per-request latency and request counts.
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		elapsed := time.Since(start).Seconds()

		path := c.FullPath() // matched route pattern, e.g. /api/v1/analyze
		if path == "" {
			// Never the raw path: each new label value is kept in memory
			// forever, so made-up paths could exhaust it.
			path = "unmatched"
		}
		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method
		switch method {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions:
		default:
			method = "other" // clients can send any word as a method
		}

		metrics.HTTPRequests.WithLabelValues(method, path, status).Inc()
		metrics.HTTPDuration.WithLabelValues(method, path).Observe(elapsed)
	}
}
