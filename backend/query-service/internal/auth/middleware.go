package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/observer/backend/query-service/internal/models"
)

// ContextKey is a custom type for context keys
type ContextKey string

const (
	// UserContextKey is the key for user claims in context
	UserContextKey ContextKey = "user_claims"
)

// Middleware is the authentication middleware
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}

		// Check for Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		// Validate token
		claims, err := ValidateToken(token)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Store claims in context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserFromContext extracts user claims from request context
func GetUserFromContext(ctx context.Context) (*models.Claims, bool) {
	claims, ok := ctx.Value(UserContextKey).(*models.Claims)
	return claims, ok
}

// GetUserIDFromRequest is a helper to extract user ID from request context
func GetUserIDFromRequest(r *http.Request) (int, bool) {
	claims, ok := GetUserFromContext(r.Context())
	if !ok {
		return 0, false
	}
	return claims.UserID, true
}

// GetOrganizationIDFromRequest is a helper to extract organization ID from request context
func GetOrganizationIDFromRequest(r *http.Request) (int, bool) {
	claims, ok := GetUserFromContext(r.Context())
	if !ok {
		return 0, false
	}
	return claims.OrganizationID, true
}
