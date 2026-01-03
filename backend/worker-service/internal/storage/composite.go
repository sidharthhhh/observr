package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/observer/backend/shared/models"
)

// CompositeWriter implements Writer interface to write to multiple underlying writers
type CompositeWriter struct {
	writers []Writer
}

// NewCompositeWriter creates a new CompositeWriter
func NewCompositeWriter(writers ...Writer) *CompositeWriter {
	return &CompositeWriter{
		writers: writers,
	}
}

// WriteBatch writes to all underlying writers
// Returns error if ANY writer fails
func (w *CompositeWriter) WriteBatch(ctx context.Context, events []*models.MetricEvent) error {
	var errs []string

	for i, writer := range w.writers {
		if err := writer.WriteBatch(ctx, events); err != nil {
			errs = append(errs, fmt.Sprintf("writer %d failed: %v", i, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("composite write failed: %s", strings.Join(errs, "; "))
	}

	return nil
}

// Close closes all underlying writers
func (w *CompositeWriter) Close() error {
	var errs []string

	for i, writer := range w.writers {
		if err := writer.Close(); err != nil {
			errs = append(errs, fmt.Sprintf("writer %d close failed: %v", i, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("composite close failed: %s", strings.Join(errs, "; "))
	}

	return nil
}

// Ping checks if all underlying writers are accessible
func (w *CompositeWriter) Ping(ctx context.Context) error {
	var errs []string

	for i, writer := range w.writers {
		if err := writer.Ping(ctx); err != nil {
			errs = append(errs, fmt.Sprintf("writer %d ping failed: %v", i, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("composite ping failed: %s", strings.Join(errs, "; "))
	}

	return nil
}
