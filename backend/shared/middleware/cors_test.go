package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSMiddleware_RestrictedOrigins(t *testing.T) {
	cfg := CORSConfig{
		AllowedOrigins: []string{"https://app.observr.io"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}

	handler := CORSMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Allowed origin
	reqAllowed := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqAllowed.Header.Set("Origin", "https://app.observr.io")
	rrAllowed := httptest.NewRecorder()
	handler.ServeHTTP(rrAllowed, reqAllowed)
	if got := rrAllowed.Header().Get("Access-Control-Allow-Origin"); got != "https://app.observr.io" {
		t.Fatalf("expected origin https://app.observr.io, got %q", got)
	}

	// Disallowed origin must NOT fall back to "*"
	reqDenied := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqDenied.Header.Set("Origin", "https://evil.example.com")
	rrDenied := httptest.NewRecorder()
	handler.ServeHTTP(rrDenied, reqDenied)
	if got := rrDenied.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty Access-Control-Allow-Origin for disallowed origin, got %q", got)
	}

	// Preflight OPTIONS
	reqOpt := httptest.NewRequest(http.MethodOptions, "/test", nil)
	rrOpt := httptest.NewRecorder()
	handler.ServeHTTP(rrOpt, reqOpt)
	if rrOpt.Code != http.StatusOK {
		t.Fatalf("expected 200 for OPTIONS preflight, got %d", rrOpt.Code)
	}
}
