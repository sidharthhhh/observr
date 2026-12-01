package processor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/observer/backend/shared/models"
)

type mockWriter struct {
	mu      sync.Mutex
	batches [][]*models.MetricEvent
	err     error
}

func (m *mockWriter) setErr(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
}

func (m *mockWriter) WriteBatch(_ context.Context, events []*models.MetricEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	copied := make([]*models.MetricEvent, len(events))
	copy(copied, events)
	m.batches = append(m.batches, copied)
	return nil
}

func (m *mockWriter) Close() error                 { return nil }
func (m *mockWriter) Ping(_ context.Context) error { return nil }

func TestBatchProcessor_SizeFlushAndAckOnlyOnSuccess(t *testing.T) {
	writer := &mockWriter{}
	bp := NewBatchProcessor(writer, BatchConfig{MaxBatchSize: 2, FlushIntervalMs: 5000})
	defer bp.Close()

	var acked []string
	bp.SetAckFunc(func(_ context.Context, ids []string) error {
		acked = append(acked, ids...)
		return nil
	})

	evt := &models.MetricEvent{Service: "svc"}
	if err := bp.AddEventWithID(context.Background(), evt, "1-0"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(acked) != 0 {
		t.Fatalf("expected no ack before flush, got %v", acked)
	}

	if err := bp.AddEventWithID(context.Background(), evt, "2-0"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	writer.mu.Lock()
	batchLen := len(writer.batches)
	firstBatchLen := 0
	if batchLen > 0 {
		firstBatchLen = len(writer.batches[0])
	}
	writer.mu.Unlock()
	if batchLen != 1 || firstBatchLen != 2 {
		t.Fatalf("expected 1 batch of 2 events, got %d batches", batchLen)
	}
	if len(acked) != 2 || acked[0] != "1-0" || acked[1] != "2-0" {
		t.Fatalf("expected acked IDs [1-0 2-0], got %v", acked)
	}

	// Failure must NOT call ack
	writer.setErr(errors.New("db offline"))
	acked = nil
	_ = bp.AddEventWithID(context.Background(), evt, "3-0")
	err := bp.AddEventWithID(context.Background(), evt, "4-0")
	if err == nil {
		t.Fatal("expected error when writer fails")
	}
	if len(acked) != 0 {
		t.Fatalf("expected no acks when write fails, got %v", acked)
	}
}

func TestBatchProcessor_TimerAndCloseFlush(t *testing.T) {
	writer := &mockWriter{}
	bp := NewBatchProcessor(writer, BatchConfig{MaxBatchSize: 100, FlushIntervalMs: 50})

	if err := bp.AddEvent(context.Background(), &models.MetricEvent{Service: "svc"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	time.Sleep(150 * time.Millisecond)
	writer.mu.Lock()
	count := len(writer.batches)
	writer.mu.Unlock()
	if count == 0 {
		t.Fatal("expected timer-triggered flush")
	}

	if err := bp.AddEvent(context.Background(), &models.MetricEvent{Service: "svc-close"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := bp.Close(); err != nil {
		t.Fatalf("close flush failed: %v", err)
	}
}
