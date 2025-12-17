package telemetry

import (
	"regexp"
	"strings"
)

// Sanitizer sanitizes input to prevent injection and remove sensitive data
type Sanitizer struct {
	// Patterns for sensitive data to remove
	sensitivePatterns []*regexp.Regexp
}

// NewSanitizer creates a new sanitizer
func NewSanitizer() *Sanitizer {
	return &Sanitizer{
		sensitivePatterns: []*regexp.Regexp{
			// Email addresses
			regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),

			// API keys (common patterns)
			regexp.MustCompile(`(?i)(api[_-]?key|token)[=:]\s*[a-zA-Z0-9_\-]+`),

			// Credit card numbers
			regexp.MustCompile(`\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`),

			// Social security numbers
			regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
		},
	}
}

// SanitizeRoute removes sensitive information from route
func (s *Sanitizer) SanitizeRoute(route string) string {
	// Remove query parameters (should be normalized already)
	if idx := strings.Index(route, "?"); idx != -1 {
		route = route[:idx]
	}

	// Remove fragments
	if idx := strings.Index(route, "#"); idx != -1 {
		route = route[:idx]
	}

	// Remove sensitive patterns
	for _, pattern := range s.sensitivePatterns {
		route = pattern.ReplaceAllString(route, "[REDACTED]")
	}

	return route
}

// SanitizeErrorClass removes sensitive information from error class
func (s *Sanitizer) SanitizeErrorClass(errorClass string) string {
	// Limit length
	maxLength := 200
	if len(errorClass) > maxLength {
		errorClass = errorClass[:maxLength]
	}

	// Remove sensitive patterns
	for _, pattern := range s.sensitivePatterns {
		errorClass = pattern.ReplaceAllString(errorClass, "[REDACTED]")
	}

	return errorClass
}

// TruncateString truncates a string to max length
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
