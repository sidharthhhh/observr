package middleware

import (
	"net/http"
	"time"

	"github.com/observer/go-sdk/observer"
)

// NetHTTP creates a middleware for net/http
func NetHTTP(client *observer.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Record start time
			start := time.Now()

			// Wrap ResponseWriter to capture status code
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Call next handler
			next.ServeHTTP(wrapped, r)

			// Calculate latency
			latency := time.Since(start)
			latencyMs := float64(latency) / float64(time.Millisecond)

			// Track metrics (non-blocking)
			go client.Track(
				r.Method,
				r.URL.Path,
				wrapped.statusCode,
				latencyMs,
			)
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write captures implicit 200 status
func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}
