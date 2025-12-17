package observer

import (
	"time"
)

// Config holds configuration for the Observer client
type Config struct {
	// IngestURL is the URL of the ingestion service
	IngestURL string

	// APIKey is the API key for authentication
	APIKey string

	// ServiceName is the name of the service being monitored
	ServiceName string

	// Environment is the environment (production, staging, development, etc.)
	Environment string

	// BufferSize is the maximum number of events to buffer (default: 1000)
	BufferSize int

	// FlushInterval is how often to flush buffered events (default: 1s)
	FlushInterval time.Duration

	// MaxRetries is the maximum number of retry attempts for failed requests (default: 3)
	MaxRetries int

	// Timeout is the HTTP request timeout (default: 5s)
	Timeout time.Duration

	// Enabled determines if the observer is active (default: true)
	// Set to false to disable instrumentation
	Enabled bool

	// OnError is called when an error occurs (optional)
	// This allows custom error handling without panicking
	OnError func(error)
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig(ingestURL, apiKey, serviceName, environment string) Config {
	return Config{
		IngestURL:     ingestURL,
		APIKey:        apiKey,
		ServiceName:   serviceName,
		Environment:   environment,
		BufferSize:    1000,
		FlushInterval: 1 * time.Second,
		MaxRetries:    3,
		Timeout:       5 * time.Second,
		Enabled:       true,
		OnError:       nil, // Default: no error callback
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.IngestURL == "" {
		return ErrInvalidConfig("IngestURL is required")
	}
	if c.APIKey == "" {
		return ErrInvalidConfig("APIKey is required")
	}
	if c.ServiceName == "" {
		return ErrInvalidConfig("ServiceName is required")
	}
	if c.Environment == "" {
		return ErrInvalidConfig("Environment is required")
	}
	if c.BufferSize <= 0 {
		c.BufferSize = 1000
	}
	if c.FlushInterval <= 0 {
		c.FlushInterval = 1 * time.Second
	}
	if c.MaxRetries < 0 {
		c.MaxRetries = 3
	}
	if c.Timeout <= 0 {
		c.Timeout = 5 * time.Second
	}
	return nil
}

// ErrInvalidConfig represents a configuration error
type ErrInvalidConfig string

func (e ErrInvalidConfig) Error() string {
	return "observer: invalid config: " + string(e)
}
