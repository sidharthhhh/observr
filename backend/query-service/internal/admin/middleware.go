package admin

import (
	"context"
	"net/http"

	"github.com/observer/backend/query-service/internal/auth"
	"github.com/rs/zerolog/log"
)

type contextKey string

const (
	AdminContextKey contextKey = "is_admin"
)

// RequireAdminAccess middleware ensures the user is an admin
func RequireAdminAccess(store *Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// First ensure user is authenticated
			claims, ok := auth.GetUserFromContext(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Check if user is an admin
			isAdmin, err := store.IsAdmin(claims.UserID)
			if err != nil {
				log.Error().Err(err).Int("user_id", claims.UserID).Msg("Failed to check admin status")
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			log.Info().
				Int("user_id", claims.UserID).
				Bool("is_admin", isAdmin).
				Msg("Admin access check")

			if !isAdmin {
				log.Warn().
					Int("user_id", claims.UserID).
					Str("email", claims.Email).
					Msg("Non-admin user attempted to access admin route")
				http.Error(w, "Admin access required", http.StatusForbidden)
				return
			}

			// Add admin status to context
			ctx := context.WithValue(r.Context(), AdminContextKey, true)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireSuperAdminAccess middleware ensures the user is a super admin
func RequireSuperAdminAccess(store *Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetUserFromContext(r.Context())
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			isSuperAdmin, err := store.IsSuperAdmin(claims.UserID)
			if err != nil {
				log.Error().Err(err).Msg("Failed to check super admin status")
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !isSuperAdmin {
				log.Warn().
					Int("user_id", claims.UserID).
					Msg("Non-super-admin attempted to access super admin route")
				http.Error(w, "Super admin access required", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IsAdminFromContext checks if the request is from an admin
func IsAdminFromContext(ctx context.Context) bool {
	isAdmin, ok := ctx.Value(AdminContextKey).(bool)
	return ok && isAdmin
}
