package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/observer/backend/alert-service/internal/evaluator"
	"github.com/observer/backend/alert-service/internal/notifier"
	"github.com/observer/backend/alert-service/internal/store"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type contextKey string

const (
	orgIDContextKey contextKey = "organization_id"
	emailContextKey contextKey = "user_email"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	log.Info().Msg("Starting Alert Service...")

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-in-production"
		log.Warn().Msg("JWT_SECRET not set, using insecure default - SET JWT_SECRET IN PRODUCTION")
	}

	dbPath := os.Getenv("ALERT_DB_PATH")
	if dbPath == "" {
		dbPath = "/data/alerts.db"
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatal().Err(err).Str("db_path", dbPath).Msg("Failed to create alert data directory")
	}

	alertStore, err := store.NewStore(dbPath)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize store")
	}
	defer alertStore.Close()

	notifierSvc := notifier.NewNotifier()

	evaluatorSvc, err := evaluator.NewEvaluator(alertStore, notifierSvc, os.Getenv("CLICKHOUSE_URL"))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize evaluator")
	}

	ctx, cancelExec := context.WithCancel(context.Background())
	defer cancelExec()
	go evaluatorSvc.Run(ctx)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CleanPath)

	// Health Check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := alertStore.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"status":  "unhealthy",
				"service": "alert-service",
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "healthy",
			"service": "alert-service",
		})
	})

	// Authenticated & organization-isolated alert routes
	r.Route("/api/v1/alerts", func(r chi.Router) {
		r.Use(jwtAuthMiddleware([]byte(jwtSecret)))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			orgID := r.Context().Value(orgIDContextKey).(int)
			rules, err := alertStore.ListRules(orgID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(rules); err != nil {
				log.Error().Err(err).Msg("Failed to encode rules")
			}
		})

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			orgID := r.Context().Value(orgIDContextKey).(int)
			userEmail, _ := r.Context().Value(emailContextKey).(string)

			var rule store.AlertRule
			if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}

			if strings.TrimSpace(rule.Name) == "" {
				http.Error(w, "Rule name is required", http.StatusBadRequest)
				return
			}
			if rule.Email == "" {
				rule.Email = userEmail
			}
			if rule.Email == "" {
				http.Error(w, "Notification email is required", http.StatusBadRequest)
				return
			}
			if rule.Duration == "" {
				rule.Duration = "5m"
			}
			if rule.Query == "" {
				rule.Query = "LATENCY_HIGH"
			}

			rule.OrganizationID = orgID

			if err := alertStore.CreateRule(&rule); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(rule)
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			orgID := r.Context().Value(orgIDContextKey).(int)
			idStr := chi.URLParam(r, "id")
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil || id <= 0 {
				http.Error(w, "Invalid alert rule ID", http.StatusBadRequest)
				return
			}

			if err := alertStore.DeleteRule(id, orgID); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					http.Error(w, "Alert rule not found", http.StatusNotFound)
					return
				}
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"deleted"}`))
		})
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8082"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server startup failed")
		}
	}()

	log.Info().Str("port", port).Msg("Alert Service listening")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exiting")
}

func jwtAuthMiddleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method")
				}
				return secret, nil
			})
			if err != nil || !token.Valid {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			orgIDFloat, ok := claims["organization_id"].(float64)
			if !ok || int(orgIDFloat) <= 0 {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			email, _ := claims["email"].(string)

			ctx := context.WithValue(r.Context(), orgIDContextKey, int(orgIDFloat))
			ctx = context.WithValue(ctx, emailContextKey, email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
