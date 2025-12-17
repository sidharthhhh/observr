package processor

import (
	"context"
	"sync"
	"time"

	"github.com/observer/backend/shared/models"
	"github.com/observer/backend/worker-service/internal/storage"
	"github.com/rs/zerolog/log"
)

// BatchConfig holds batch processing configuration
type BatchConfig struct {
	MaxBatchSize    int // Maximum number of events in a batch
	FlushIntervalMs int // Maximum time to wait before flushing (milliseconds)
}

// BatchProcessor accumulates events and flushes them in batches
type BatchProcessor struct {
	writer storage.Writer
	config BatchConfig

	mu     sync.Mutex
	batch  []*models.MetricEvent
	timer  *time.Timer
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(writer storage.Writer, config BatchConfig) *BatchProcessor {
	ctx, cancel := context.WithCancel(context.Background())

	p := &BatchProcessor{
		writer: writer,
		config: config,
		batch:  make([]*models.MetricEvent, 0, config.MaxBatchSize),
		ctx:    ctx,
		cancel: cancel,
	}

	// Start flush timer
	p.resetTimer()

	return p
}

// AddEvent adds an event to the batch
// Flushes automatically when batch is full
func (p *BatchProcessor) AddEvent(ctx context.Context, event *models.MetricEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Add to batch
	p.batch = append(p.batch, event)

	// Check if batch is full
	if len(p.batch) >= p.config.MaxBatchSize {
		log.Info().
			Int("batch_size", len(p.batch)).
			Msg("Batch full, flushing")

		return p.flushLocked(ctx)
	}

	return nil
}

// flushLocked flushes the current batch (must be called with lock held)
func (p *BatchProcessor) flushLocked(ctx context.Context) error {
	if len(p.batch) == 0 {
		return nil
	}

	// Copy batch for writing
	toWrite := make([]*models.MetricEvent, len(p.batch))
	copy(toWrite, p.batch)

	// Clear current batch
	p.batch = p.batch[:0]

	// Reset timer
	p.resetTimer()

	// Release lock before writing
	p.mu.Unlock()
	defer p.mu.Lock()

	// Write batch to storage
	startTime := time.Now()
	log.Info().Int("batch_size", len(toWrite)).Msg("Attempting to write batch to storage...")

	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := p.writer.WriteBatch(writeCtx, toWrite); err != nil {
		log.Error().
			Err(err).
			Int("batch_size", len(toWrite)).
			Msg("Failed to write batch")
		return err
	}

	duration := time.Since(startTime)
	log.Info().
		Int("batch_size", len(toWrite)).
		Dur("duration_ms", duration).
		Msg("Batch written successfully")

	return nil
}

// Flush manually flushes the current batch
func (p *BatchProcessor) Flush(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.flushLocked(ctx)
}

// resetTimer resets the flush timer
func (p *BatchProcessor) resetTimer() {
	if p.timer != nil {
		p.timer.Stop()
	}

	p.timer = time.AfterFunc(time.Duration(p.config.FlushIntervalMs)*time.Millisecond, func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		if len(p.batch) > 0 {
			log.Debug().
				Int("batch_size", len(p.batch)).
				Msg("Flush timer expired, flushing batch")

			if err := p.flushLocked(p.ctx); err != nil {
				log.Error().Err(err).Msg("Timer-triggered flush failed")
			}
		} else {
			p.resetTimer()
		}
	})
}

// Close stops the processor and flushes remaining events
func (p *BatchProcessor) Close() error {
	p.cancel()

	if p.timer != nil {
		p.timer.Stop()
	}

	// Flush any remaining events
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return p.Flush(ctx)
}

// Config returns the batch configuration
func (p *BatchProcessor) Config() BatchConfig {
	return p.config
}
