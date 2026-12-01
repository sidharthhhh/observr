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

// AckFunc is invoked with the message IDs of a batch only after storage write succeeds.
type AckFunc func(ctx context.Context, messageIDs []string) error

type batchEntry struct {
	event     *models.MetricEvent
	messageID string
}

// BatchProcessor accumulates events and flushes them in batches
type BatchProcessor struct {
	writer storage.Writer
	config BatchConfig
	onAck  AckFunc

	mu     sync.Mutex
	batch  []batchEntry
	timer  *time.Timer
	closed bool
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(writer storage.Writer, config BatchConfig) *BatchProcessor {
	ctx, cancel := context.WithCancel(context.Background())

	if config.MaxBatchSize <= 0 {
		config.MaxBatchSize = 1000
	}
	if config.FlushIntervalMs <= 0 {
		config.FlushIntervalMs = 1000
	}

	p := &BatchProcessor{
		writer: writer,
		config: config,
		batch:  make([]batchEntry, 0, config.MaxBatchSize),
		ctx:    ctx,
		cancel: cancel,
	}

	// Start flush timer under lock
	p.mu.Lock()
	p.resetTimerLocked()
	p.mu.Unlock()

	return p
}

// SetAckFunc registers a callback executed after a batch is durably written.
func (p *BatchProcessor) SetAckFunc(fn AckFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onAck = fn
}

// AddEvent adds an event without a stream message ID to the batch.
func (p *BatchProcessor) AddEvent(ctx context.Context, event *models.MetricEvent) error {
	return p.AddEventWithID(ctx, event, "")
}

// AddEventWithID adds an event and its stream message ID to the batch.
// Flushes automatically when batch is full.
func (p *BatchProcessor) AddEventWithID(ctx context.Context, event *models.MetricEvent, messageID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.batch = append(p.batch, batchEntry{event: event, messageID: messageID})

	if len(p.batch) >= p.config.MaxBatchSize {
		log.Info().
			Int("batch_size", len(p.batch)).
			Msg("Batch full, flushing")

		return p.flushLocked(ctx)
	}

	return nil
}

// flushLocked flushes the current batch (must be called with p.mu held)
func (p *BatchProcessor) flushLocked(ctx context.Context) error {
	if len(p.batch) == 0 {
		return nil
	}

	entries := make([]batchEntry, len(p.batch))
	copy(entries, p.batch)
	p.batch = p.batch[:0]

	if !p.closed {
		p.resetTimerLocked()
	}

	ackFn := p.onAck

	// Release lock before writing
	p.mu.Unlock()
	defer p.mu.Lock()

	events := make([]*models.MetricEvent, len(entries))
	messageIDs := make([]string, 0, len(entries))
	for i, entry := range entries {
		events[i] = entry.event
		if entry.messageID != "" {
			messageIDs = append(messageIDs, entry.messageID)
		}
	}

	startTime := time.Now()
	log.Info().Int("batch_size", len(events)).Msg("Attempting to write batch to storage...")

	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := p.writer.WriteBatch(writeCtx, events); err != nil {
		log.Error().
			Err(err).
			Int("batch_size", len(events)).
			Msg("Failed to write batch")
		return err
	}

	if ackFn != nil && len(messageIDs) > 0 {
		if err := ackFn(writeCtx, messageIDs); err != nil {
			log.Error().Err(err).Int("ack_count", len(messageIDs)).Msg("Failed to acknowledge written batch")
		}
	}

	duration := time.Since(startTime)
	log.Info().
		Int("batch_size", len(events)).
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

// resetTimerLocked resets the flush timer (must be called with p.mu held)
func (p *BatchProcessor) resetTimerLocked() {
	if p.timer != nil {
		p.timer.Stop()
	}

	p.timer = time.AfterFunc(time.Duration(p.config.FlushIntervalMs)*time.Millisecond, func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		if p.closed {
			return
		}

		if len(p.batch) > 0 {
			log.Debug().
				Int("batch_size", len(p.batch)).
				Msg("Flush timer expired, flushing batch")

			if err := p.flushLocked(p.ctx); err != nil {
				log.Error().Err(err).Msg("Timer-triggered flush failed")
			}
		} else {
			p.resetTimerLocked()
		}
	})
}

// Close stops the processor and flushes remaining events
func (p *BatchProcessor) Close() error {
	p.cancel()

	p.mu.Lock()
	p.closed = true
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := p.flushLocked(ctx)
	p.mu.Unlock()

	return err
}

// Config returns the batch configuration
func (p *BatchProcessor) Config() BatchConfig {
	return p.config
}
