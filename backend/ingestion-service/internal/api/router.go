package api

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/observer/backend/ingestion-service/internal/api/handlers"
	"github.com/observer/backend/ingestion-service/internal/api/middleware"
	"github.com/observer/backend/ingestion-service/internal/auth"
	"github.com/observer/backend/ingestion-service/internal/queue"
	sharedmiddleware "github.com/observer/backend/shared/middleware"
)

// NewRouter creates and configures the HTTP router
func NewRouter(producer queue.Producer, authenticator *auth.APIKeyAuthenticator) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(sharedmiddleware.RecoveryMiddleware)
	r.Use(sharedmiddleware.LoggingMiddleware)
	r.Use(sharedmiddleware.CORSMiddleware(sharedmiddleware.DefaultCORSConfig()))

	// Timeout middleware
	r.Use(chimiddleware.Timeout(30 * time.Second))

	// Health check endpoint (no auth required)
	healthHandler := handlers.NewHealthHandler(
		"ingestion-service",
		"1.0.0",
		func() bool {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return producer.Ping(ctx) == nil
		},
	)
	r.Get("/health", healthHandler.Handle)

	// API routes with authentication
	r.Route("/api/v1", func(r chi.Router) {
		// Apply auth middleware to all /api/v1 routes
		authMiddleware := middleware.NewAuthMiddleware(authenticator)
		r.Use(authMiddleware.Middleware)

		// Ingestion endpoint
		ingestHandler := handlers.NewIngestHandler(producer)
		r.Post("/ingest", ingestHandler.Handle)
	})

	return r
}
