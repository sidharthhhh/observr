package telemetry

import (
	"fmt"
	"regexp"
	"strings"
)

// Validator validates metric events for cardinality and safety
type Validator struct {
	maxRouteLength     int
	allowedHTTPMethods map[string]bool
	disallowedPatterns []*regexp.Regexp
}

// NewValidator creates a new event validator
func NewValidator() *Validator {
	return &Validator{
		maxRouteLength: 200,
		allowedHTTPMethods: map[string]bool{
			"GET":     true,
			"POST":    true,
			"PUT":     true,
			"PATCH":   true,
			"DELETE":  true,
			"HEAD":    true,
			"OPTIONS": true,
		},
		disallowedPatterns: []*regexp.Regexp{
			// Detect UUID patterns in routes (high cardinality)
			regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`),

			// Detect numeric IDs that weren't normalized
			regexp.MustCompile(`/\d{4,}/`), // 4+ consecutive digits

			// Detect email addresses
			regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
		},
	}
}

// ValidateRoute checks if a route is acceptable
// Returns error if route contains high-cardinality data
func (v *Validator) ValidateRoute(route string) error {
	// Check length
	if len(route) > v.maxRouteLength {
		return fmt.Errorf("route too long: %d characters (max %d)", len(route), v.maxRouteLength)
	}

	// Check for disallowed patterns
	for _, pattern := range v.disallowedPatterns {
		if pattern.MatchString(route) {
			return fmt.Errorf("route contains high-cardinality pattern: %s", pattern.String())
		}
	}

	return nil
}

// ValidateHTTPMethod checks if HTTP method is allowed
func (v *Validator) ValidateHTTPMethod(method string) error {
	method = strings.ToUpper(method)
	if !v.allowedHTTPMethods[method] {
		return fmt.Errorf("invalid HTTP method: %s", method)
	}
	return nil
}

// ValidateStatusCode checks if status code is valid
func (v *Validator) ValidateStatusCode(code int) error {
	if code < 100 || code > 599 {
		return fmt.Errorf("invalid status code: %d", code)
	}
	return nil
}

// ValidateLatency checks if latency value is reasonable
func (v *Validator) ValidateLatency(latencyMs float64) error {
	if latencyMs < 0 {
		return fmt.Errorf("negative latency: %f", latencyMs)
	}

	// Warn about extremely high latency (probably a bug)
	if latencyMs > 300000 { // 5 minutes
		return fmt.Errorf("suspiciously high latency: %f ms", latencyMs)
	}

	return nil
}

// ValidateServiceName checks if service name is acceptable
func (v *Validator) ValidateServiceName(service string) error {
	if service == "" {
		return fmt.Errorf("service name cannot be empty")
	}

	if len(service) > 100 {
		return fmt.Errorf("service name too long: %d characters", len(service))
	}

	// Service names should be alphanumeric with hyphens/underscores
	if !regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(service) {
		return fmt.Errorf("invalid service name format: %s", service)
	}

	return nil
}

// ValidateEnvironment checks if environment is acceptable
func (v *Validator) ValidateEnvironment(env string) error {
	if env == "" {
		return fmt.Errorf("environment cannot be empty")
	}

	allowedEnvs := map[string]bool{
		"production":  true,
		"staging":     true,
		"development": true,
		"test":        true,
		"local":       true,
	}

	if !allowedEnvs[strings.ToLower(env)] {
		// Allow it but it's unusual
		// In production, you might want to enforce strict environments
	}

	return nil
}
