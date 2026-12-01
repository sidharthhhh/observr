package evaluator

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/observer/backend/alert-service/internal/notifier"
	"github.com/observer/backend/alert-service/internal/store"
	"github.com/rs/zerolog/log"
)

type Evaluator struct {
	store         *store.Store
	notifier      *notifier.Notifier
	conn          driver.Conn
	mu            sync.Mutex
	lastTriggered map[int64]time.Time
}

func NewEvaluator(store *store.Store, notifier *notifier.Notifier, clickhouseURL string) (*Evaluator, error) {
	var conn driver.Conn
	if clickhouseURL != "" {
		dbName := getEnv("CLICKHOUSE_DATABASE", "observer")
		user := getEnv("CLICKHOUSE_USER", "observer")
		pass := getEnv("CLICKHOUSE_PASSWORD", "observer123")

		var err error
		conn, err = clickhouse.Open(&clickhouse.Options{
			Addr: []string{clickhouseURL},
			Auth: clickhouse.Auth{
				Database: dbName,
				Username: user,
				Password: pass,
			},
			DialTimeout: 5 * time.Second,
		})
		if err != nil {
			log.Warn().Err(err).Msg("Failed to initialize ClickHouse connection for alerts")
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			if pingErr := conn.Ping(ctx); pingErr != nil {
				log.Warn().Err(pingErr).Msg("ClickHouse ping failed during alert evaluator init; will retry on evaluation")
			}
			cancel()
		}
	}

	return &Evaluator{
		store:         store,
		notifier:      notifier,
		conn:          conn,
		lastTriggered: make(map[int64]time.Time),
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
	if e.conn == nil {
		return
	}

	rules, err := e.store.ListAllRules()
	if err != nil {
		log.Error().Err(err).Msg("Failed to list alert rules")
		return
	}

	for _, rule := range rules {
		if e.inCooldown(rule.ID, rule.Duration) {
			continue
		}

		value, ok, err := e.evaluateRule(ctx, rule)
		if err != nil {
			log.Error().Err(err).Int64("rule_id", rule.ID).Str("rule", rule.Name).Msg("Failed to evaluate rule")
			continue
		}
		if !ok {
			continue
		}

		if value > rule.Threshold {
			log.Warn().
				Int64("rule_id", rule.ID).
				Int("organization_id", rule.OrganizationID).
				Str("rule", rule.Name).
				Float64("value", value).
				Float64("threshold", rule.Threshold).
				Msg("Alert threshold exceeded")

			err := e.notifier.SendEmail(
				rule.Email,
				fmt.Sprintf("[Observr Alert] %s triggered", rule.Name),
				fmt.Sprintf(
					"Alert rule '%s' (%s) exceeded threshold.\nCurrent value: %.2f\nThreshold: %.2f\nWindow: %s\n",
					rule.Name, rule.Query, value, rule.Threshold, rule.Duration,
				),
			)
			if err != nil {
				log.Error().Err(err).Str("rule", rule.Name).Msg("Failed to send alert email")
				continue
			}

			e.markTriggered(rule.ID)
		}
	}
}

func (e *Evaluator) evaluateRule(ctx context.Context, rule store.AlertRule) (float64, bool, error) {
	windowSeconds := parseWindowSeconds(rule.Duration)

	var query string
	switch rule.Query {
	case "LATENCY_HIGH":
		query = `
			SELECT if(count() = 0, 0.0, quantile(0.95)(latency_ms))
			FROM api_metrics_raw
			WHERE organization_id = ? AND timestamp >= now() - INTERVAL ? SECOND
		`
	case "ERROR_RATE":
		query = `
			SELECT if(count() = 0, 0.0, (countIf(is_error) * 100.0) / count())
			FROM api_metrics_raw
			WHERE organization_id = ? AND timestamp >= now() - INTERVAL ? SECOND
		`
	case "REQUEST_LIMIT":
		query = `
			SELECT toFloat64(count())
			FROM api_metrics_raw
			WHERE organization_id = ? AND timestamp >= now() - INTERVAL ? SECOND
		`
	default:
		return 0, false, nil
	}

	evalCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var value float64
	if err := e.conn.QueryRow(evalCtx, query, rule.OrganizationID, windowSeconds).Scan(&value); err != nil {
		return 0, false, err
	}
	return value, true, nil
}

func (e *Evaluator) inCooldown(ruleID int64, durationStr string) bool {
	cooldown := 5 * time.Minute
	if d, err := time.ParseDuration(durationStr); err == nil && d > cooldown {
		cooldown = d
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	last, exists := e.lastTriggered[ruleID]
	return exists && time.Since(last) < cooldown
}

func (e *Evaluator) markTriggered(ruleID int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lastTriggered[ruleID] = time.Now()
}

func parseWindowSeconds(durationStr string) uint64 {
	d, err := time.ParseDuration(durationStr)
	if err != nil || d <= 0 {
		return 300
	}
	secs := uint64(d.Seconds())
	if secs == 0 {
		return 60
	}
	return secs
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
