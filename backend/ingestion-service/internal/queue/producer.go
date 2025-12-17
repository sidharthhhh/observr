package queue

import (
	"context"

	"github.com/observer/backend/shared/models"
)

// Producer defines the interface for enqueueing metric events
// This abstraction allows for different queue implementations
type Producer interface {
	// Push enqueues a metric event to the queue
	Push(ctx context.Context, event *models.MetricEvent) error

	// Close closes the producer and releases resources
	Close() error

	// Ping checks if the queue is accessible
	Ping(ctx context.Context) error
}
