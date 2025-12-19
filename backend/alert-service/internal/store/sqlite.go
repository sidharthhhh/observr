package store

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type AlertRule struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Query     string    `json:"query"` // e.g., "SELECT count(*) FROM metrics WHERE error = 1"
	Threshold float64   `json:"threshold"`
	Duration  string    `json:"duration"` // e.g., "5m"
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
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

	return &Store{db: db}, nil
}

func (s *Store) CreateRule(rule *AlertRule) error {
	_, err := s.db.Exec(`
		INSERT INTO alert_rules (name, query, threshold, duration, email, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, rule.Name, rule.Query, rule.Threshold, rule.Duration, rule.Email, time.Now())
	return err
	return err
}

func (s *Store) DeleteRule(id int64) error {
	_, err := s.db.Exec("DELETE FROM alert_rules WHERE id = ?", id)
	return err
}

func (s *Store) ListRules() ([]AlertRule, error) {
	rows, err := s.db.Query("SELECT id, name, query, threshold, duration, email, created_at FROM alert_rules")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []AlertRule
	for rows.Next() {
		var r AlertRule
		if err := rows.Scan(&r.ID, &r.Name, &r.Query, &r.Threshold, &r.Duration, &r.Email, &r.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, nil
}
