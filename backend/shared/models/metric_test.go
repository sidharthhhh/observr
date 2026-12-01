package models

import "testing"

func TestMetricEvent_ValidateAndToClickHouseRow(t *testing.T) {
	evt := &MetricEvent{
		Service:        "auth-api",
		Environment:    "production",
		OrganizationID: 7,
		Timestamp:      1700000000000000000,
		LatencyMs:      12.5,
		HTTP: HTTPDetails{
			Method:     "GET",
			Route:      "/users/:id",
			StatusCode: 502,
		},
	}

	if err := evt.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if !evt.Error.IsError {
		t.Fatal("expected IsError=true for status 502")
	}

	row := evt.ToClickHouseRow()
	if row["organization_id"] != uint32(7) {
		t.Fatalf("expected organization_id=7, got %v", row["organization_id"])
	}
	if row["http_route"] != "/users/:id" {
		t.Fatalf("expected route /users/:id, got %v", row["http_route"])
	}
}
