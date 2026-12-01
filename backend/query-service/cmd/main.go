package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/api"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/email"
	"github.com/observer/backend/query-service/internal/query"
	"github.com/observer/backend/query-service/internal/storage"
	"github.com/observer/backend/query-service/migrations"
	"github.com/observer/backend/shared/config"
	"github.com/observer/go-sdk/observer"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const serviceName = "query-service"
const serviceVersion = "1.0.0"

func main() {
	// Initialize logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().
		Str("service", serviceName).
		Str("version", serviceVersion).
		Msg("Starting Observer Query Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Int("port", cfg.Server.Port).
		Str("clickhouse_url", cfg.ClickHouse.URL).
		Str("log_level", cfg.Logging.Level).
		Msg("Configuration loaded")

	// Set log level
	setLogLevel(cfg.Logging.Level)

	// Initialize ClickHouse reader (with brief startup retry for container ordering)
	var chReader *storage.ClickHouseReader
	for attempt := 1; attempt <= 10; attempt++ {
		chReader, err = storage.NewClickHouseReader(cfg.ClickHouse)
		if err == nil {
			break
		}
		log.Warn().Err(err).Int("attempt", attempt).Msg("Waiting for ClickHouse reader...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize ClickHouse reader")
	}
	defer chReader.Close()

	log.Info().Msg("ClickHouse reader initialized")

	// Initialize query executor
	executor := query.NewExecutor(chReader)

	log.Info().Msg("Query executor initialized")

	// Initialize Observer SDK
	ingestURL := os.Getenv("OBSERVER_INGEST_URL")
	if ingestURL == "" {
		ingestURL = "http://ingestion-service:8080"
	}
	apiKey := os.Getenv("OBSERVER_API_KEY")
	if apiKey == "" {
		apiKey = "dev-key"
	}
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "production"
	}

	obs, err := observer.New(observer.Config{
		IngestURL:     ingestURL,
		APIKey:        apiKey,
		ServiceName:   "query-service",
		Environment:   env,
		BufferSize:    1000,
		FlushInterval: 1 * time.Second,
		Enabled:       true,
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to initialize Observer SDK")
	} else {
		log.Info().Msg("Observer SDK initialized")
	}

	// Initialize JWT secret
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-in-production"
		log.Warn().Msg("JWT_SECRET not set, using insecure default - SET JWT_SECRET IN PRODUCTION")
	}
	auth.InitJWT(jwtSecret)

	// Initialize PostgreSQL auth store (with brief startup retry for container ordering)
	postgresURL := os.Getenv("POSTGRES_URL")
	if postgresURL == "" {
		postgresURL = cfg.Postgres.URL
		log.Warn().Msg("POSTGRES_URL not set, using config default")
	}

	var authStore *authstore.Store
	for attempt := 1; attempt <= 10; attempt++ {
		authStore, err = authstore.NewStore(postgresURL)
		if err == nil {
			break
		}
		log.Warn().Err(err).Int("attempt", attempt).Msg("Waiting for PostgreSQL auth store...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize PostgreSQL auth store")
	}
	defer authStore.Close()
	log.Info().Msg("PostgreSQL auth store initialized")

	// Run automatic database migrations unless explicitly disabled
	if os.Getenv("AUTO_MIGRATE") != "false" {
		if err := authStore.RunMigrations(migrations.PostgresMigrations); err != nil {
			log.Fatal().Err(err).Msg("Failed to run automatic PostgreSQL migrations")
		}
		log.Info().Msg("PostgreSQL schema migrations verified")
	}

	// Initialize admin store (uses same DB connection pool)
	adminStore := admin.NewStore(authStore.DB())
	log.Info().Msg("Admin store initialized")

	// Initialize Email Service
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := 587
	if portStr := os.Getenv("SMTP_PORT"); portStr != "" {
		fmt.Sscanf(portStr, "%d", &smtpPort)
	}
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASSWORD")
	smtpFrom := os.Getenv("SMTP_FROM")
	if smtpFrom == "" {
		smtpFrom = "noreply@observr.com"
	}

	emailService := email.NewEmailService(smtpHost, smtpPort, smtpUser, smtpPass, smtpFrom)
	log.Info().Str("host", smtpHost).Msg("Email service initialized")

	// Create HTTP router with observer instance, auth store, and admin store
	router := api.NewRouter(executor, obs, authStore, adminStore, emailService)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Info().
			Str("address", server.Addr).
			Msg("HTTP server starting")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutdown signal received, gracefully shutting down...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Service stopped gracefully")
}

// setLogLevel sets the global log level
func setLogLevel(level string) {
	switch level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}
