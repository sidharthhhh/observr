package api

import (
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/observer/backend/query-service/internal/api/handlers"
	"github.com/observer/backend/query-service/internal/query"
	sharedmiddleware "github.com/observer/backend/shared/middleware"
	"github.com/observer/go-sdk/observer"
	sdkmiddleware "github.com/observer/go-sdk/observer/middleware"
)

// NewRouter creates and configures the HTTP router for the query service
func NewRouter(executor *query.Executor, obs *observer.Client) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(sharedmiddleware.RecoveryMiddleware)
	r.Use(sharedmiddleware.LoggingMiddleware)
	r.Use(sharedmiddleware.CORSMiddleware(sharedmiddleware.DefaultCORSConfig()))

	// Observer SDK Middleware
	if obs != nil {
		r.Use(sdkmiddleware.NetHTTP(obs))
	}

	// Timeout middleware
	r.Use(chimiddleware.Timeout(30 * time.Second))

	// Health check endpoint (no auth required)
	healthHandler := handlers.NewHealthHandler(
		"query-service",
		"1.0.0",
		func() bool {
			// TODO: Add actual health check for database connection
			return true
		},
	)
	r.Get("/health", healthHandler.Handle)

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Overview metrics
		overviewHandler := handlers.NewOverviewHandler(executor)
		r.Get("/overview", overviewHandler.Handle)

		seriesHandler := handlers.NewSeriesHandler(executor)
		r.Get("/overview/series", seriesHandler.Handle)

		// Services metrics
		servicesHandler := handlers.NewServicesHandler(executor)
		r.Get("/services", servicesHandler.Handle)

		// Routes metrics
		routesHandler := handlers.NewRoutesHandler(executor)
		r.Get("/routes", routesHandler.Handle)

		// Slow routes
		slowRoutesHandler := handlers.NewSlowRoutesHandler(executor)
		r.Get("/slow-routes", slowRoutesHandler.Handle)

		// Active Services Monitor
		servicesMonitorHandler := handlers.NewServicesMonitorHandler(executor)
		r.Get("/services/status", servicesMonitorHandler.HandleStatus)
		r.Get("/services/{name}/details", servicesMonitorHandler.HandleDetails)
	})

	return r
}
