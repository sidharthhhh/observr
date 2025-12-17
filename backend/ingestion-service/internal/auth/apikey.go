package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/observer/backend/shared/config"
	"github.com/rs/zerolog/log"
)

// APIKeyAuthenticator handles API key validation
// Uses Redis cache for fast lookups
type APIKeyAuthenticator struct {
	redisClient *redis.Client
	cacheTTL    time.Duration
}

// NewAPIKeyAuthenticator creates a new API key authenticator
func NewAPIKeyAuthenticator(redisClient *redis.Client, cfg *config.Config) *APIKeyAuthenticator {
	auth := &APIKeyAuthenticator{
		redisClient: redisClient,
		cacheTTL:    5 * time.Minute, // Cache API keys for 5 minutes
	}

	// Start background refresh
	go auth.refreshCache()

	return auth
}

// ValidateAPIKey checks if the given API key is valid
func (a *APIKeyAuthenticator) ValidateAPIKey(ctx context.Context, apiKey string) (bool, error) {
	if apiKey == "" {
		return false, nil
	}

	// Check cache first
	cacheKey := fmt.Sprintf("apikey:%s", apiKey)
	result, err := a.redisClient.Get(ctx, cacheKey).Result()

	if err == redis.Nil {
		// Not in cache, validate from source
		// In production, you'd query ClickHouse or a dedicated auth service
		// For MVP, we accept any non-empty key and cache it

		log.Debug().Str("api_key", apiKey).Msg("API key not in cache, accepting")

		// Cache the key
		a.redisClient.Set(ctx, cacheKey, "valid", a.cacheTTL)
		return true, nil
	} else if err != nil {
		// Redis error, fail open (accept the request)
		log.Warn().Err(err).Msg("Redis error during API key validation, failing open")
		return true, nil
	}

	// Key found in cache
	return result == "valid", nil
}

// refreshCache periodically refreshes the API key cache
// In production, this would fetch valid keys from ClickHouse
func (a *APIKeyAuthenticator) refreshCache() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		// TODO: Fetch valid API keys from ClickHouse api_keys table
		// For now, this is a placeholder

		log.Debug().Msg("API key cache refresh (placeholder)")
	}
}

// InvalidateKey removes a key from the cache
func (a *APIKeyAuthenticator) InvalidateKey(ctx context.Context, apiKey string) error {
	cacheKey := fmt.Sprintf("apikey:%s", apiKey)
	return a.redisClient.Del(ctx, cacheKey).Err()
}
