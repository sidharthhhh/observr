package evaluator

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/observer/backend/alert-service/internal/notifier"
	"github.com/observer/backend/alert-service/internal/store"
	"github.com/rs/zerolog/log"
)

type Evaluator struct {
	store    *store.Store
	notifier *notifier.Notifier
	db       *sql.DB // ClickHouse connection
}

func NewEvaluator(store *store.Store, notifier *notifier.Notifier, clickhouseURL string) (*Evaluator, error) {
	// Simple ClickHouse connection for now (using standard sql with clickhouse-go driver)
	// In a real app, we might use the shared library or a proper CH driver
	// For this prototype, we'll assume the driver is registered in main

	// db, err := sql.Open("clickhouse", clickhouseURL)
	// For simplicity in this step, we will defer CH connection to the Run loop or inject it
	// Re-using the logic from query-service would be best, but let's keep it decoupled.

	return &Evaluator{
		store:    store,
		notifier: notifier,
	}, nil
}

func (e *Evaluator) Run(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.evaluateRules(ctx)
		}
	}
}

func (e *Evaluator) evaluateRules(ctx context.Context) {
	rules, err := e.store.ListRules()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list alert rules")
		return
	}

	for _, rule := range rules {
		// Mock Evaluation Logic for Prototype
		// Real implementation would query ClickHouse here using rule.Query
		log.Info().Str("rule", rule.Name).Msg("Evaluating rule...")

		// Mock Trigger Logic for Prototype Testing
		triggered := false

		// In a real scenario, we would execute: e.db.Query(rule.Query)
		// For now, checks based on Name or Query field to simulate behavior
		if rule.Query == "LATENCY_HIGH" || rule.Query == "REQUEST_LIMIT" || rule.Query == "ERROR_RATE" {
			// Always trigger for test purposes immediately, or maybe alternating?
			// Let's make it always trigger for now to satisfy "i wanted to test"
			triggered = true
			log.Info().Str("rule", rule.Name).Msg("Rule condition met (Mocked)")
		} else if rule.Name == "Test Rule" {
			triggered = true
		}

		if triggered {
			err := e.notifier.SendEmail(
				rule.Email,
				fmt.Sprintf("Alert Triggered: %s", rule.Name),
				fmt.Sprintf("The rule %s has been triggered. Threshold: %f", rule.Name, rule.Threshold),
			)
			if err != nil {
				log.Error().Err(err).Str("rule", rule.Name).Msg("Failed to send alert email")
			}
		}
	}
}
