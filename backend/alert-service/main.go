package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/observer/backend/alert-service/internal/evaluator"
	"github.com/observer/backend/alert-service/internal/notifier"
	"github.com/observer/backend/alert-service/internal/store"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Setup Token Logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	log.Info().Msg("Starting Alert Service...")

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CleanPath)

	// Health Check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Init Components
	// Ensure data directory exists
	os.MkdirAll("/data", 0755)

	alertStore, err := store.NewStore("/data/alerts.db")
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize store")
	}

	notifierSvc := notifier.NewNotifier()

	evaluatorSvc, err := evaluator.NewEvaluator(alertStore, notifierSvc, os.Getenv("CLICKHOUSE_URL"))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize evaluator")
	}

	// Start Background Evaluator
	ctx, cancelExec := context.WithCancel(context.Background())
	defer cancelExec()
	go evaluatorSvc.Run(ctx)

	// API Routes
	r.Route("/api/v1/alerts", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			rules, err := alertStore.ListRules()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			// JSON response
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(rules); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		})

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var rule store.AlertRule
			if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// Hardcode email if not provided (fallback) or force it as requested
			// User asked: "use my email as a user....swayam1044@gmail.com"
			// We can default it here if empty, or just trust frontend.
			if rule.Email == "" {
				rule.Email = "swayam1044@gmail.com"
			}

			// Construct Query based on "Condition" if passed in standard way
			// For now, we assume frontend sends the raw query or we build it
			// Simple logic: If Name contains "Latency", assume Latency Check
			if rule.Query == "" {
				// Default query logic builder
				// This is a placeholder. Real logic would map "Latency High" -> "SELECT p95 FROM ..."
				rule.Query = "SELECT 1"
			}

			if err := alertStore.CreateRule(&rule); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"status":"created"}`))
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			idStr := chi.URLParam(r, "id")
			// integer check omitted for brevity in prototype
			var id int64
			fmt.Sscanf(idStr, "%d", &id)

			if err := alertStore.DeleteRule(id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"deleted"}`))
		})
	})

	// Server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8082"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful Shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server startup failed")
		}
	}()

	log.Info().Str("port", port).Msg("Alert Service listening")

	// Wait for signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	// Shutdown context
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exiting")
}
