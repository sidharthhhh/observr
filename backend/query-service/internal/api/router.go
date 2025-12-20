package api

import (
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/observer/backend/query-service/internal/api/handlers"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/query"
	"github.com/observer/backend/query-service/internal/rbac"
	sharedmiddleware "github.com/observer/backend/shared/middleware"
	"github.com/observer/go-sdk/observer"
	sdkmiddleware "github.com/observer/go-sdk/observer/middleware"
)

// NewRouter creates and configures the HTTP router for the query service
func NewRouter(executor *query.Executor, obs *observer.Client, authStore *authstore.Store) *chi.Mux {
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

	// Auth routes (public - no auth middleware)
	r.Route("/api/v1/auth", func(r chi.Router) {
		authHandler := NewAuthHandler(authStore)
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// Admin routes (requires authentication + manage_users permission)
	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Use(rbac.RequirePermission("manage_users"))

		adminHandler := NewAdminHandler(authStore)
		r.Get("/organization", adminHandler.GetOrganization)
		r.Get("/users", adminHandler.ListUsers)
		r.Post("/users", adminHandler.CreateUser)
		r.Delete("/users/{id}", adminHandler.DeleteUser)
	})

	// Role management routes (requires authentication + manage_users permission)
	r.Route("/api/v1/roles", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Use(rbac.RequirePermission("manage_users"))

		roleHandler := NewRoleHandler(authStore)
		r.Get("/", roleHandler.ListRoles)
		r.Post("/", roleHandler.CreateRole)
		r.Get("/{id}", roleHandler.GetRole)
		r.Put("/{id}", roleHandler.UpdateRole)
		r.Delete("/{id}", roleHandler.DeleteRole)
		r.Get("/{id}/permissions", roleHandler.GetRolePermissions)
		r.Put("/{id}/permissions", roleHandler.UpdateRolePermissions)
	})

	// User management routes (requires authentication + manage_users permission)
	r.Route("/api/v1/users", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Use(rbac.RequirePermission("manage_users"))

		userHandler := NewUserHandler(authStore)
		r.Get("/", userHandler.ListUsers)
		r.Post("/invite", userHandler.InviteUser)
		r.Get("/{id}", userHandler.GetUser)
		r.Put("/{id}", userHandler.UpdateUser)
		r.Put("/{id}/roles", userHandler.UpdateUserRoles)
		r.Delete("/{id}", userHandler.DeleteUser)
	})

	// Permission routes (requires authentication)
	r.Route("/api/v1/permissions", func(r chi.Router) {
		r.Use(auth.Middleware)

		permissionHandler := NewPermissionHandler(authStore)
		r.Get("/", permissionHandler.ListPermissions)
	})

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
