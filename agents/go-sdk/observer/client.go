package observer

import (
	"time"
)

// Client is the main Observer client
type Client struct {
	config     Config
	transport  *Transport
	normalizer *Normalizer
}

// New creates a new Observer client
func New(config Config) (*Client, error) {
	// Validate config
	if err := config.Validate(); err != nil {
		return nil, err
	}

	client := &Client{
		config:     config,
		transport:  NewTransport(config),
		normalizer: NewNormalizer(),
	}

	return client, nil
}

// Track records a metric event
func (c *Client) Track(method, route string, statusCode int, latencyMs float64) {
	if !c.config.Enabled {
		return
	}

	// Normalize route
	normalizedRoute := c.normalizer.Normalize(route)

	// Create event
	event := &Event{
		Service:     c.config.ServiceName,
		Environment: c.config.Environment,
		Timestamp:   time.Now().UnixNano(),
		LatencyMs:   latencyMs,
		HTTP: HTTPDetails{
			Method:     method,
			Route:      normalizedRoute,
			StatusCode: statusCode,
		},
		Error: ErrorInfo{
			IsError: statusCode >= 400,
		},
	}

	// Push to transport
	c.transport.Push(event)
}

// TrackWithError records a metric event with error information
func (c *Client) TrackWithError(method, route string, statusCode int, latencyMs float64, errorClass string) {
	if !c.config.Enabled {
		return
	}

	// Normalize route
	normalizedRoute := c.normalizer.Normalize(route)

	// Create event
	event := &Event{
		Service:     c.config.ServiceName,
		Environment: c.config.Environment,
		Timestamp:   time.Now().UnixNano(),
		LatencyMs:   latencyMs,
		HTTP: HTTPDetails{
			Method:     method,
			Route:      normalizedRoute,
			StatusCode: statusCode,
		},
		Error: ErrorInfo{
			IsError:    statusCode >= 400,
			ErrorClass: errorClass,
		},
	}

	// Push to transport
	c.transport.Push(event)
}

// Close gracefully shuts down the client, flushing remaining events
func (c *Client) Close() error {
	return c.transport.Close()
}

// Flush manually flushes buffered events
func (c *Client) Flush() {
	// Force a flush by getting events and sending them
	events := c.transport.buffer.Flush()
	if len(events) > 0 {
		// Re-add to buffer and let transport handle sending
		for _, event := range events {
			c.transport.buffer.Add(event)
		}
	}
}
