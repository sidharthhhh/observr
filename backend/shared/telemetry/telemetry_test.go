package telemetry

import "testing"

func TestValidator_ValidateRoute(t *testing.T) {
	v := NewValidator()

	valid := []string{"/", "/health", "/api/users/:id", "/api/orders/:id/items"}
	for _, route := range valid {
		if err := v.ValidateRoute(route); err != nil {
			t.Errorf("expected route %q to be valid, got %v", route, err)
		}
	}

	invalid := []string{
		"/users/550e8400-e29b-41d4-a716-446655440000",
		"/users/123456/profile",
		"/users/alice@example.com",
	}
	for _, route := range invalid {
		if err := v.ValidateRoute(route); err == nil {
			t.Errorf("expected route %q to be rejected for high cardinality", route)
		}
	}
}

func TestValidator_ValidateFields(t *testing.T) {
	v := NewValidator()

	if err := v.ValidateHTTPMethod("get"); err != nil {
		t.Errorf("expected lowercase get to normalize and pass, got %v", err)
	}
	if err := v.ValidateHTTPMethod("TRACE"); err == nil {
		t.Error("expected TRACE to be rejected")
	}
	if err := v.ValidateStatusCode(200); err != nil {
		t.Errorf("unexpected error for 200: %v", err)
	}
	if err := v.ValidateStatusCode(99); err == nil {
		t.Error("expected 99 to be rejected")
	}
	if err := v.ValidateLatency(-1); err == nil {
		t.Error("expected negative latency to be rejected")
	}
	if err := v.ValidateLatency(300001); err == nil {
		t.Error("expected excessive latency to be rejected")
	}
	if err := v.ValidateServiceName("my-service_1"); err != nil {
		t.Errorf("unexpected error for valid service name: %v", err)
	}
	if err := v.ValidateServiceName("bad service!"); err == nil {
		t.Error("expected invalid service name to be rejected")
	}
}

func TestSanitizer(t *testing.T) {
	s := NewSanitizer()

	if got := s.SanitizeRoute("/api/users?token=secret#frag"); got != "/api/users" {
		t.Errorf("expected /api/users, got %q", got)
	}
	if got := s.SanitizeRoute("/users/alice@example.com"); got != "/users/[REDACTED]" {
		t.Errorf("expected redacted email, got %q", got)
	}
	if got := s.SanitizeErrorClass("api_key=supersecret123"); got != "[REDACTED]" {
		t.Errorf("expected redacted api_key, got %q", got)
	}
}
