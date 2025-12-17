package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/observer/go-sdk/observer"
)

// Echo creates a middleware for Echo framework
func Echo(client *observer.Client) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Record start time
			start := time.Now()

			// Process request
			err := next(c)

			// Calculate latency
			latency := time.Since(start)
			latencyMs := float64(latency) / float64(time.Millisecond)

			// Get route pattern from Echo
			route := c.Path()
			if route == "" {
				route = c.Request().URL.Path
			}

			// Get status code
			statusCode := c.Response().Status
			if statusCode == 0 {
				statusCode = 200
			}

			// Track metrics (non-blocking)
			go client.Track(
				c.Request().Method,
				route,
				statusCode,
				latencyMs,
			)

			return err
		}
	}
}
