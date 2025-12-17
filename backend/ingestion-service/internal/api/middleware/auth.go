package middleware

import (
	"context"
	"net/http"

	"encoding/json"

	"github.com/observer/backend/ingestion-service/internal/auth"
	"github.com/observer/backend/shared/models"
	"github.com/rs/zerolog/log"
)

// AuthMiddleware validates API keys from request headers
type AuthMiddleware struct {
	authenticator *auth.APIKeyAuthenticator
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authenticator *auth.APIKeyAuthenticator) *AuthMiddleware {
	return &AuthMiddleware{
		authenticator: authenticator,
	}
}

// Middleware returns the HTTP middleware function
func (m *AuthMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract API key from header
		apiKey := r.Header.Get("X-Observer-API-Key")

		if apiKey == "" {
			log.Warn().
				Str("path", r.URL.Path).
				Str("remote_addr", r.RemoteAddr).
				Msg("Missing API key")

			writeUnauthorized(w, "Missing API key")
			return
		}

		// Validate API key
		valid, err := m.authenticator.ValidateAPIKey(r.Context(), apiKey)
		if err != nil {
			log.Error().Err(err).Msg("API key validation error")

			// Fail open: allow request if validation service is down
			// This prevents cascading failures
			log.Warn().Msg("Failing open due to validation error")
			next.ServeHTTP(w, r)
			return
		}

		if !valid {
			log.Warn().
				Str("api_key", apiKey).
				Str("path", r.URL.Path).
				Msg("Invalid API key")

			writeUnauthorized(w, "Invalid API key")
			return
		}

		// Add API key to context for downstream handlers
		ctx := context.WithValue(r.Context(), "api_key", apiKey)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// writeUnauthorized writes a 401 Unauthorized response
func writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	response := models.NewErrorResponse("UNAUTHORIZED", message, "")
	json.NewEncoder(w).Encode(response)
}
