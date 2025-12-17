package observer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Transport handles sending events to the ingestion service
type Transport struct {
	client *http.Client
	config Config
	buffer *Buffer
	stopCh chan struct{}
	doneCh chan struct{}
}

// NewTransport creates a new transport
func NewTransport(config Config) *Transport {
	t := &Transport{
		client: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
		buffer: NewBuffer(config.BufferSize),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}

	// Start background flusher
	go t.flusher()

	return t
}

// Push adds an event to the buffer
func (t *Transport) Push(event *Event) {
	if !t.config.Enabled {
		return
	}
	t.buffer.Add(event)
}

// flusher periodically flushes events from the buffer
func (t *Transport) flusher() {
	ticker := time.NewTicker(t.config.FlushInterval)
	defer ticker.Stop()
	defer close(t.doneCh)

	for {
		select {
		case <-ticker.C:
			t.flush()
		case <-t.stopCh:
			// Final flush before stopping
			t.flush()
			return
		}
	}
}

// flush sends buffered events to ingestion service
func (t *Transport) flush() {
	events := t.buffer.Flush()
	if len(events) == 0 {
		return
	}

	// Send events with retry logic
	for attempt := 0; attempt <= t.config.MaxRetries; attempt++ {
		err := t.sendBatch(events)
		if err == nil {
			return // Success
		}

		// Log error using callback if provided
		if t.config.OnError != nil && attempt == t.config.MaxRetries {
			t.config.OnError(fmt.Errorf("failed to send batch after %d attempts: %w", attempt+1, err))
		}

		// Exponential backoff
		if attempt < t.config.MaxRetries {
			backoff := time.Duration(1<<uint(attempt)) * 100 * time.Millisecond
			time.Sleep(backoff)
		}
	}

	// Events are dropped after max retries (fail-open design)
}

// sendBatch sends a batch of events to the ingestion service
func (t *Transport) sendBatch(events []*Event) error {
	if len(events) == 0 {
		return nil
	}

	// For simplicity, send events one by one
	// In production, you might want to batch them into a single request
	for _, event := range events {
		if err := t.sendEvent(event); err != nil {
			return err
		}
	}

	return nil
}

// sendEvent sends a single event to the ingestion service
func (t *Transport) sendEvent(event *Event) error {
	// Marshal event to JSON
	jsonData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		t.config.IngestURL+"/api/v1/ingest",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Observer-API-Key", t.config.APIKey)

	// Send request
	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ingestion service returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Close stops the transport and flushes remaining events
func (t *Transport) Close() error {
	close(t.stopCh)
	<-t.doneCh
	return nil
}
