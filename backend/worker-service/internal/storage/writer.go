package storage

import (
	"context"

	"github.com/observer/backend/shared/models"
)

// Writer defines the interface for writing metric events to storage
type Writer interface {
	// WriteBatch writes a batch of events to storage
	WriteBatch(ctx context.Context, events []*models.MetricEvent) error

	// Close closes the writer and releases resources
	Close() error

	// Ping checks if the storage is accessible
	Ping(ctx context.Context) error
}
