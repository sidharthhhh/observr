package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestSQLiteStore_OrganizationIsolation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "alerts.db")
	s, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer s.Close()

	rule1 := &AlertRule{
		OrganizationID: 1,
		Name:           "Org 1 Latency",
		Query:          "LATENCY_HIGH",
		Threshold:      250,
		Duration:       "5m",
		Email:          "ops@org1.test",
	}
	rule2 := &AlertRule{
		OrganizationID: 2,
		Name:           "Org 2 Errors",
		Query:          "ERROR_RATE",
		Threshold:      5,
		Duration:       "5m",
		Email:          "ops@org2.test",
	}

	if err := s.CreateRule(rule1); err != nil {
		t.Fatalf("CreateRule 1 failed: %v", err)
	}
	if err := s.CreateRule(rule2); err != nil {
		t.Fatalf("CreateRule 2 failed: %v", err)
	}

	org1Rules, err := s.ListRules(1)
	if err != nil || len(org1Rules) != 1 || org1Rules[0].Name != "Org 1 Latency" {
		t.Fatalf("unexpected org1 rules: %+v, err=%v", org1Rules, err)
	}

	// Cross-tenant delete must fail with ErrNoRows
	if err := s.DeleteRule(rule1.ID, 2); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows on cross-org delete, got %v", err)
	}

	// Same-org delete succeeds
	if err := s.DeleteRule(rule1.ID, 1); err != nil {
		t.Fatalf("expected same-org delete to succeed, got %v", err)
	}
}
