package api

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/observer/backend/query-service/internal/admin"
	"github.com/observer/backend/query-service/internal/api/handlers"
	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/authstore"
	"github.com/observer/backend/query-service/internal/email"
	"github.com/observer/backend/query-service/internal/query"
	"github.com/observer/backend/query-service/internal/rbac"
	sharedmiddleware "github.com/observer/backend/shared/middleware"
	"github.com/observer/go-sdk/observer"
	sdkmiddleware "github.com/observer/go-sdk/observer/middleware"
)

// NewRouter creates and configures the HTTP router for the query service
func NewRouter(executor *query.Executor, obs *observer.Client, authStore *authstore.Store, adminStore *admin.Store, emailService *email.EmailService) *chi.Mux {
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
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if executor != nil {
				if err := executor.Ping(ctx); err != nil {
					return false
				}
			}
			if authStore != nil {
				if err := authStore.DB().PingContext(ctx); err != nil {
					return false
				}
			}
			return true
		},
	)
	r.Get("/health", healthHandler.Handle)

	// Auth routes (public - no auth middleware)
	r.Route("/api/v1/auth", func(r chi.Router) {
		authHandler := NewAuthHandler(authStore, adminStore)
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// Profile routes (requires authentication)
	r.Route("/api/v1/profile", func(r chi.Router) {
		r.Use(auth.Middleware)
		profileHandler := NewProfileHandler(authStore, adminStore)
		r.Get("/", profileHandler.GetProfile)
		r.Put("/password", profileHandler.UpdatePassword)
	})

	// PLATFORM ADMIN ROUTES - For managing ALL organizations
	r.Route("/api/v1/admin/platform", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Use(admin.RequireAdminAccess(adminStore))

		// Organization Management
		r.Route("/organizations", func(r chi.Router) {
			orgHandler := NewAdminOrganizationHandler(adminStore)
			r.Get("/", orgHandler.ListOrganizations)
			r.Post("/", orgHandler.CreateOrganization)
			r.Get("/{id}", orgHandler.GetOrganization)
			r.Put("/{id}", orgHandler.UpdateOrganization)
			r.Put("/{id}/status", orgHandler.UpdateOrganizationStatus)
			r.Get("/{id}/resources", orgHandler.GetOrganizationResources)
			r.Get("/{id}/features", orgHandler.GetOrganizationFeatures)
			r.Post("/{id}/features", orgHandler.ToggleOrganizationFeature)
			r.With(admin.RequireSuperAdminAccess(adminStore)).Delete("/{id}", orgHandler.DeleteOrganization)
		})

		// User Management (Across All Orgs)
		r.Route("/users", func(r chi.Router) {
			userHandler := NewAdminUserHandler(adminStore, authStore)
			r.Get("/", userHandler.ListAllUsers)
			r.Post("/", userHandler.CreateUser)
			r.Put("/{id}/roles", userHandler.UpdateUserRoles)
			r.Put("/{id}/password", userHandler.ResetUserPassword)
			r.Put("/{id}/status", userHandler.ToggleUserStatus)
			r.Post("/{id}/make-admin", userHandler.MakeUserAdmin)
			r.Post("/{id}/make-org-admin", userHandler.MakeOrgAdmin)
			r.Post("/{id}/remove-org-admin", userHandler.RemoveOrgAdmin)
			r.Delete("/{id}/remove-admin", userHandler.RemoveUserAdmin)
			r.With(admin.RequireSuperAdminAccess(adminStore)).Delete("/{id}", userHandler.DeleteUser)
		})
	})

	// ORGANIZATION ADMIN ROUTES - For managing own organization
	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Use(rbac.RequirePermission("manage_users"))

		adminHandler := NewAdminHandler(authStore)
		r.Get("/organization", adminHandler.GetOrganization)
		r.Put("/organization", adminHandler.UpdateOrganization)
		r.Get("/users", adminHandler.ListUsers)
		r.Post("/users", adminHandler.CreateUser)
		r.Delete("/users/{id}", adminHandler.DeleteUser)
		r.Post("/organization/api-key", adminHandler.RegenerateAPIKey)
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

		userHandler := NewUserHandler(authStore, emailService)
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
		r.Use(auth.Middleware)

		// Overview metrics
		overviewHandler := handlers.NewOverviewHandler(executor)
		r.With(rbac.RequirePermission("view_metrics")).Get("/overview", overviewHandler.Handle)

		seriesHandler := handlers.NewSeriesHandler(executor)
		r.With(rbac.RequirePermission("view_metrics")).Get("/overview/series", seriesHandler.Handle)

		// Services metrics
		servicesHandler := handlers.NewServicesHandler(executor)
		r.With(rbac.RequirePermission("view_services")).Get("/services", servicesHandler.Handle)

		// Routes metrics
		routesHandler := handlers.NewRoutesHandler(executor)
		r.With(rbac.RequirePermission("view_metrics")).Get("/routes", routesHandler.Handle)

		// Slow routes
		slowRoutesHandler := handlers.NewSlowRoutesHandler(executor)
		r.With(rbac.RequirePermission("view_metrics")).Get("/slow-routes", slowRoutesHandler.Handle)

		// Active Services Monitor
		servicesMonitorHandler := handlers.NewServicesMonitorHandler(executor)
		r.With(rbac.RequirePermission("view_services")).Get("/services/status", servicesMonitorHandler.HandleStatus)
		r.With(rbac.RequirePermission("view_services")).Get("/services/{name}/details", servicesMonitorHandler.HandleDetails)
	})

	return r
}
