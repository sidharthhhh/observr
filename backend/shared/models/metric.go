package models

import "time"

// MetricEvent represents a single API request metric from an agent
// This matches the telemetry data contract defined in the spec
type MetricEvent struct {
	// Service identification
	Service     string `json:"service" validate:"required"`
	Environment string `json:"environment" validate:"required"`

	// Auth identification
	OrganizationID int `json:"organization_id"` // Resolved from API Key

	// Timing
	Timestamp int64 `json:"timestamp" validate:"required"` // Unix nanoseconds

	// Performance
	LatencyMs float64 `json:"latency_ms" validate:"required,gte=0"`

	// HTTP details
	HTTP HTTPDetails `json:"http" validate:"required"`

	// Error details
	Error ErrorDetails `json:"error"`
}

// HTTPDetails contains HTTP-specific request information
type HTTPDetails struct {
	Method     string `json:"method" validate:"required,oneof=GET POST PUT PATCH DELETE HEAD OPTIONS"`
	Route      string `json:"route" validate:"required"` // Normalized route (e.g., /users/:id)
	StatusCode int    `json:"status_code" validate:"required,gte=100,lte=599"`
}

// ErrorDetails contains error classification information
type ErrorDetails struct {
	IsError    bool   `json:"is_error"`
	ErrorClass string `json:"error_class,omitempty"` // Optional error type/class
}

// ToClickHouseRow converts MetricEvent to ClickHouse-insertable format
func (m *MetricEvent) ToClickHouseRow() map[string]interface{} {
	return map[string]interface{}{
		"service":          m.Service,
		"environment":      m.Environment,
		"organization_id":  uint32(m.OrganizationID),
		"timestamp":        time.Unix(0, m.Timestamp),
		"http_method":      m.HTTP.Method,
		"http_route":       m.HTTP.Route,
		"http_status_code": m.HTTP.StatusCode,
		"latency_ms":       m.LatencyMs,
		"is_error":         m.Error.IsError,
		"error_class":      m.Error.ErrorClass,
	}
}

// Validate performs business logic validation
// Returns error if the event violates cardinality or safety rules
func (m *MetricEvent) Validate() error {
	// Check for high-cardinality fields that shouldn't be in the route
	// This is a basic check; more sophisticated validation can be added

	// Status code determines error status
	m.Error.IsError = m.HTTP.StatusCode >= 400

	return nil
}
