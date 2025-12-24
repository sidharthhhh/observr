package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/observer/backend/ingestion-service/internal/api"
	"github.com/observer/backend/ingestion-service/internal/auth"
	"github.com/observer/backend/ingestion-service/internal/queue"
	"github.com/observer/backend/shared/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const serviceName = "ingestion-service"
const serviceVersion = "1.0.0"

func main() {
	// Initialize logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().
		Str("service", serviceName).
		Str("version", serviceVersion).
		Msg("Starting Observer Ingestion Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Int("port", cfg.Server.Port).
		Str("redis_url", cfg.Redis.URL).
		Str("log_level", cfg.Logging.Level).
		Msg("Configuration loaded")

	// Set log level
	setLogLevel(cfg.Logging.Level)

	// Initialize Redis queue producer
	queueProducer, err := queue.NewRedisProducer(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Redis producer")
	}
	defer queueProducer.Close()

	log.Info().Msg("Redis producer initialized")

	// Initialize Postgres connection
	postgresURL := os.Getenv("POSTGRES_URL")
	if postgresURL == "" {
		postgresURL = "postgres://observer:observer123@localhost:5432/observer_auth?sslmode=disable"
		log.Warn().Msg("POSTGRES_URL not set, using default")
	}

	db, err := sql.Open("postgres", postgresURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Postgres")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal().Err(err).Msg("Failed to ping Postgres")
	}
	log.Info().Msg("Postgres connection established")

	// Initialize API key authenticator
	authenticator := auth.NewAPIKeyAuthenticator(queueProducer.GetClient(), db, cfg)

	log.Info().Msg("API key authenticator initialized")

	// Create HTTP router
	router := api.NewRouter(queueProducer, authenticator)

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
