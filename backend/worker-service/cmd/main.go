package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/observer/backend/shared/config"
	"github.com/observer/backend/worker-service/internal/consumer"
	"github.com/observer/backend/worker-service/internal/processor"
	"github.com/observer/backend/worker-service/internal/storage"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const serviceName = "worker-service"
const serviceVersion = "1.0.0"

func main() {
	// Initialize logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().
		Str("service", serviceName).
		Str("version", serviceVersion).
		Msg("Starting Observer Worker Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Str("redis_url", cfg.Redis.URL).
		Str("clickhouse_url", cfg.ClickHouse.URL).
		Str("log_level", cfg.Logging.Level).
		Msg("Configuration loaded")

	// Set log level
	setLogLevel(cfg.Logging.Level)

	// Initialize ClickHouse writer (with brief startup retry for container ordering)
	var chWriter *storage.ClickHouseWriter
	for attempt := 1; attempt <= 10; attempt++ {
		chWriter, err = storage.NewClickHouseWriter(cfg.ClickHouse)
		if err == nil {
			break
		}
		log.Warn().Err(err).Int("attempt", attempt).Msg("Waiting for ClickHouse writer...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize ClickHouse writer")
	}
	// defer chWriter.Close() // Handled by CompositeWriter

	log.Info().Msg("ClickHouse writer initialized")

	// Initialize Postgres writer
	pgWriter, err := storage.NewPostgresWriter(cfg.Postgres)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Postgres writer")
	}
	// defer pgWriter.Close() // Handled by CompositeWriter

	log.Info().Msg("Postgres writer initialized")

	// Create Composite Writer
	compositeWriter := storage.NewCompositeWriter(chWriter, pgWriter)
	defer compositeWriter.Close()

	batchProcessor := processor.NewBatchProcessor(compositeWriter, processor.BatchConfig{
		MaxBatchSize:    getEnvAsInt("BATCH_SIZE", 1000),
		FlushIntervalMs: getEnvAsInt("FLUSH_INTERVAL_MS", 1000),
	})

	log.Info().
		Int("max_batch_size", batchProcessor.Config().MaxBatchSize).
		Int("flush_interval_ms", batchProcessor.Config().FlushIntervalMs).
		Msg("Batch processor initialized with composite storage (ClickHouse + Postgres)")

	// Initialize Redis consumer
	redisConsumer, err := consumer.NewRedisConsumer(cfg.Redis, batchProcessor)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize Redis consumer")
	}
	defer redisConsumer.Close()

	log.Info().Msg("Redis consumer initialized")

	// Create worker pool
	workerCount := getEnvAsInt("WORKER_COUNT", 4)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		workerID := i + 1

		go func(id int) {
			defer wg.Done()
			log.Info().Int("worker_id", id).Msg("Worker started")

			if err := redisConsumer.Consume(ctx, id); err != nil {
				log.Error().Err(err).Int("worker_id", id).Msg("Worker stopped with error")
			} else {
				log.Info().Int("worker_id", id).Msg("Worker stopped gracefully")
			}
		}(workerID)
	}

	log.Info().Int("worker_count", workerCount).Msg("All workers started")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutdown signal received, gracefully shutting down...")

	// Cancel context to stop workers
	cancel()

	// Wait for all workers to finish with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Info().Msg("All workers stopped gracefully")
	case <-time.After(30 * time.Second):
		log.Warn().Msg("Shutdown timeout reached, forcing exit")
	}

	log.Info().Msg("Service stopped")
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

// getEnvAsInt gets environment variable as int with default
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}
