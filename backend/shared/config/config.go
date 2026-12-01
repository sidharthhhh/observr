package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds application configuration
// Populated from environment variables
type Config struct {
	Server     ServerConfig
	Redis      RedisConfig
	ClickHouse ClickHouseConfig
	Postgres   PostgresConfig
	Logging    LoggingConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	URL           string
	StreamName    string
	ConsumerGroup string
	MaxRetries    int
}

// ClickHouseConfig holds ClickHouse connection configuration
type ClickHouseConfig struct {
	URL          string
	Database     string
	User         string
	Password     string
	MaxOpenConns int
	MaxIdleConns int
}

// PostgresConfig holds PostgreSQL connection configuration
type PostgresConfig struct {
	URL          string
	MaxOpenConns int
	MaxIdleConns int
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string // debug, info, warn, error
	Format string // json, console
}

// Load loads configuration from environment variables
// Returns error if required variables are missing or invalid
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:            getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:     getEnvAsDuration("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    getEnvAsDuration("SERVER_WRITE_TIMEOUT", 10*time.Second),
			ShutdownTimeout: getEnvAsDuration("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		Redis: RedisConfig{
			URL:           getEnv("REDIS_URL", "redis://localhost:6379"),
			StreamName:    getEnv("REDIS_STREAM_NAME", "observer_telemetry"),
			ConsumerGroup: getEnv("REDIS_CONSUMER_GROUP", "observer_workers"),
			MaxRetries:    getEnvAsInt("REDIS_MAX_RETRIES", 3),
		},
		ClickHouse: ClickHouseConfig{
			URL:          getEnv("CLICKHOUSE_URL", "http://localhost:8123"),
			Database:     getEnv("CLICKHOUSE_DATABASE", "observer"),
			User:         getEnv("CLICKHOUSE_USER", "observer"),
			Password:     getEnv("CLICKHOUSE_PASSWORD", "observer123"),
			MaxOpenConns: getEnvAsInt("CLICKHOUSE_MAX_OPEN_CONNS", 10),
			MaxIdleConns: getEnvAsInt("CLICKHOUSE_MAX_IDLE_CONNS", 5),
		},
		Postgres: PostgresConfig{
			URL:          getEnv("POSTGRES_URL", "postgres://observer:observer123@localhost:5432/observer_auth?sslmode=disable"),
			MaxOpenConns: getEnvAsInt("POSTGRES_MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvAsInt("POSTGRES_MAX_IDLE_CONNS", 5),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks if configuration is valid
func (c *Config) Validate() error {
	// Server validation
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Redis validation
	if c.Redis.URL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	if c.Redis.StreamName == "" {
		return fmt.Errorf("REDIS_STREAM_NAME is required")
	}

	// ClickHouse validation
	if c.ClickHouse.URL == "" {
		return fmt.Errorf("CLICKHOUSE_URL is required")
	}
	if c.ClickHouse.Database == "" {
		return fmt.Errorf("CLICKHOUSE_DATABASE is required")
	}

	// Postgres validation
	if c.Postgres.URL == "" {
		return fmt.Errorf("POSTGRES_URL is required")
	}

	// Logging validation
	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	return nil
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
