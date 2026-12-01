package observer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNormalizer(t *testing.T) {
	n := NewNormalizer()
	cases := map[string]string{
		"/users/12345?active=true":                   "/users/:id",
		"/orders/550e8400-e29b-41d4-a716-446655440000": "/orders/:id",
		"/posts/5f8a7b2c3d/":                         "/posts/:id",
		"/accounts/user@example.com#top":             "/accounts/:email",
		"health":                                     "/health",
	}
	for input, want := range cases {
		if got := n.Normalize(input); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuffer_RingOverflowAndFlush(t *testing.T) {
	b := NewBuffer(2)
	b.Add(&Event{Service: "s1"})
	b.Add(&Event{Service: "s2"})
	b.Add(&Event{Service: "s3"}) // drops s1

	if b.Len() != 2 {
		t.Fatalf("expected buffer len 2, got %d", b.Len())
	}

	events := b.Flush()
	if len(events) != 2 || events[0].Service != "s2" || events[1].Service != "s3" {
		t.Fatalf("expected [s2 s3], got %+v", events)
	}
	if b.Len() != 0 {
		t.Fatalf("expected empty buffer after flush, got %d", b.Len())
	}
}

func TestClient_TrackFlushClose(t *testing.T) {
	var received int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ingest" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("X-Observer-API-Key") != "obs_test_key" {
			t.Errorf("missing/wrong API key header: %q", r.Header.Get("X-Observer-API-Key"))
		}
		var evt Event
		if err := json.NewDecoder(r.Body).Decode(&evt); err != nil {
			t.Errorf("invalid JSON body: %v", err)
		}
		atomic.AddInt32(&received, 1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	cfg := DefaultConfig(srv.URL, "obs_test_key", "billing-api", "test")
	cfg.FlushInterval = 5 * time.Second
	client, err := New(cfg)
	if err != nil {
		t.Fatalf("New client failed: %v", err)
	}

	client.Track("GET", "/invoices/42", 200, 14.2)
	client.Flush()
	if got := atomic.LoadInt32(&received); got != 1 {
		t.Fatalf("expected 1 ingested event after Flush(), got %d", got)
	}

	client.TrackWithError("POST", "/invoices", 500, 99.1, "TimeoutError")
	if err := client.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if got := atomic.LoadInt32(&received); got != 2 {
		t.Fatalf("expected 2 ingested events after Close(), got %d", got)
	}
}
