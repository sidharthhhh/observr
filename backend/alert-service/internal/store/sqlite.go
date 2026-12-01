package store

import (
	"database/sql"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type AlertRule struct {
	ID             int64     `json:"id"`
	OrganizationID int       `json:"organization_id"`
	Name           string    `json:"name"`
	Query          string    `json:"query"` // e.g., LATENCY_HIGH, ERROR_RATE, REQUEST_LIMIT
	Threshold      float64   `json:"threshold"`
	Duration       string    `json:"duration"` // e.g., "5m"
	Email          string    `json:"email"`
	CreatedAt      time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Init schema
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS alert_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			organization_id INTEGER NOT NULL DEFAULT 0,
			name TEXT NOT NULL,
			query TEXT NOT NULL,
			threshold REAL NOT NULL,
			duration TEXT NOT NULL,
			email TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return nil, err
	}

	// Idempotent migration for pre-existing databases without organization_id
	_, err = db.Exec(`ALTER TABLE alert_rules ADD COLUMN organization_id INTEGER NOT NULL DEFAULT 0;`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return nil, err
	}

	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_alert_rules_org ON alert_rules(organization_id);`)
	if err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Ping() error {
	return s.db.Ping()
}

func (s *Store) CreateRule(rule *AlertRule) error {
	now := time.Now().UTC()
	res, err := s.db.Exec(`
		INSERT INTO alert_rules (organization_id, name, query, threshold, duration, email, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, rule.OrganizationID, rule.Name, rule.Query, rule.Threshold, rule.Duration, rule.Email, now)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		rule.ID = id
	}
	rule.CreatedAt = now
	return nil
}

func (s *Store) DeleteRule(id int64, orgID int) error {
	res, err := s.db.Exec("DELETE FROM alert_rules WHERE id = ? AND organization_id = ?", id, orgID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ListRules(orgID int) ([]AlertRule, error) {
	return s.queryRules("SELECT id, organization_id, name, query, threshold, duration, email, created_at FROM alert_rules WHERE organization_id = ? ORDER BY id DESC", orgID)
}

func (s *Store) ListAllRules() ([]AlertRule, error) {
	return s.queryRules("SELECT id, organization_id, name, query, threshold, duration, email, created_at FROM alert_rules ORDER BY id DESC")
}

func (s *Store) queryRules(query string, args ...interface{}) ([]AlertRule, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]AlertRule, 0)
	for rows.Next() {
		var r AlertRule
		if err := rows.Scan(&r.ID, &r.OrganizationID, &r.Name, &r.Query, &r.Threshold, &r.Duration, &r.Email, &r.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}
