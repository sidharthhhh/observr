package handlers

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/observer/backend/shared/models"
)

type mockProducer struct {
	pushed  []*models.MetricEvent
	pushErr error
	pingErr error
}

func (m *mockProducer) Push(_ context.Context, event *models.MetricEvent) error {
	if m.pushErr != nil {
		return m.pushErr
	}
	m.pushed = append(m.pushed, event)
	return nil
}

func (m *mockProducer) Close() error { return nil }
func (m *mockProducer) Ping(_ context.Context) error {
	return m.pingErr
}

func TestIngestHandler(t *testing.T) {
	producer := &mockProducer{}
	h := NewIngestHandler(producer)

	payload := `{"service":"orders-api","environment":"production","timestamp":1700000000000000000,"latency_ms":25.5,"http":{"method":"GET","route":"/orders/:id","status_code":200}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(payload))
	req = req.WithContext(context.WithValue(req.Context(), "organization_id", 42))
	rr := httptest.NewRecorder()

	h.Handle(rr, req)
	if rr.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d (%s)", rr.Code, rr.Body.String())
	}
	if len(producer.pushed) != 1 || producer.pushed[0].OrganizationID != 42 {
		t.Fatalf("expected 1 pushed event with orgID 42, got %+v", producer.pushed)
	}

	// Missing org ID in context -> 500
	reqNoOrg := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(payload))
	rrNoOrg := httptest.NewRecorder()
	h.Handle(rrNoOrg, reqNoOrg)
	if rrNoOrg.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 without orgID, got %d", rrNoOrg.Code)
	}

	// High cardinality route -> 400
	badPayload := `{"service":"orders-api","environment":"production","timestamp":1700000000000000000,"latency_ms":25.5,"http":{"method":"GET","route":"/orders/550e8400-e29b-41d4-a716-446655440000","status_code":200}}`
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(badPayload))
	reqBad = reqBad.WithContext(context.WithValue(reqBad.Context(), "organization_id", 42))
	rrBad := httptest.NewRecorder()
	h.Handle(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unnormalized UUID route, got %d", rrBad.Code)
	}

	// Queue unavailable -> 503
	producer.pushErr = errors.New("redis down")
	reqFail := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewBufferString(payload))
	reqFail = reqFail.WithContext(context.WithValue(reqFail.Context(), "organization_id", 42))
	rrFail := httptest.NewRecorder()
	h.Handle(rrFail, reqFail)
	if rrFail.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on queue failure, got %d", rrFail.Code)
	}
}

func TestHealthHandler(t *testing.T) {
	healthy := NewHealthHandler("ingestion-service", "1.0.0", func() bool { return true })
	rr := httptest.NewRecorder()
	healthy.Handle(rr, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	unhealthy := NewHealthHandler("ingestion-service", "1.0.0", func() bool { return false })
	rr2 := httptest.NewRecorder()
	unhealthy.Handle(rr2, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr2.Code)
	}
}
