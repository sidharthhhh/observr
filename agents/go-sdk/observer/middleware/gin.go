package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/observer/go-sdk/observer"
)

// Gin creates a middleware for Gin framework
func Gin(client *observer.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Record start time
		start := time.Now()

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)
		latencyMs := float64(latency) / float64(time.Millisecond)

		// Get route pattern (e.g., /users/:id instead of /users/123)
		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		// Track metrics (non-blocking)
		go client.Track(
			c.Request.Method,
			route,
			c.Writer.Status(),
			latencyMs,
		)
	}
}
