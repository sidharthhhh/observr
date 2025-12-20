package rbac

import (
	"net/http"

	"github.com/observer/backend/query-service/internal/auth"
	"github.com/observer/backend/query-service/internal/models"
)

// RequirePermission is middleware that checks if user has a specific permission
func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetUserFromContext(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !HasPermission(claims, permission) {
				http.Error(w, "Forbidden: insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole is middleware that checks if user has a specific role
// Note: This is a simplified check based on permissions
// A more robust implementation would check actual role names from the database
func RequireRole(roleName string) func(http.Handler) http.Handler {
	// Map roles to minimum required permissions
	rolePermissions := map[string]string{
		"admin":  "manage_users",
		"user":   "manage_alerts",
		"viewer": "view_metrics",
	}

	permission, ok := rolePermissions[roleName]
	if !ok {
		permission = "manage_users" // Default to admin permission
	}

	return RequirePermission(permission)
}

// HasPermission checks if user has a specific permission
func HasPermission(claims interface{}, permission string) bool {
	switch c := claims.(type) {
	case *models.Claims:
		for _, p := range c.Permissions {
			if p == permission {
				return true
			}
		}
	}
	return false
}

// HasTier checks if user's organization has the required tier
func HasTier(claims interface{}, requiredTier string) bool {
	switch c := claims.(type) {
	case *models.Claims:
		if requiredTier == "premium" {
			return c.Tier == "premium"
		}
		// Basic tier can access basic features
		return true
	}
	return false
}
