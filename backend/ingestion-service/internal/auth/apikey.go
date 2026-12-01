package auth

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"
	"github.com/observer/backend/shared/config"
	"github.com/rs/zerolog/log"
)

// APIKeyAuthenticator handles API key validation
// Uses Redis cache for fast lookups
type APIKeyAuthenticator struct {
	redisClient *redis.Client
	db          *sql.DB
	cacheTTL    time.Duration
}

// NewAPIKeyAuthenticator creates a new API key authenticator
func NewAPIKeyAuthenticator(redisClient *redis.Client, db *sql.DB, cfg *config.Config) *APIKeyAuthenticator {
	ttl := 5 * time.Minute
	if ttlStr := os.Getenv("API_KEY_CACHE_TTL"); ttlStr != "" {
		if seconds, err := strconv.Atoi(ttlStr); err == nil && seconds > 0 {
			ttl = time.Duration(seconds) * time.Second
		}
	}

	return &APIKeyAuthenticator{
		redisClient: redisClient,
		db:          db,
		cacheTTL:    ttl,
	}
}

// ValidateAPIKey checks if the given API key is valid and returns the organization ID
func (a *APIKeyAuthenticator) ValidateAPIKey(ctx context.Context, apiKey string) (int, error) {
	if apiKey == "" {
		return 0, nil
	}

	// Check cache first
	cacheKey := fmt.Sprintf("apikey:%s", apiKey)
	val, err := a.redisClient.Get(ctx, cacheKey).Result()

	if err == nil {
		// Found in cache
		// Value should be the org ID
		orgID, _ := strconv.Atoi(val)
		if orgID > 0 {
			return orgID, nil
		}
		// If value is "valid" (legacy), treat as invalid implementation need re-fetch
	} else if err != redis.Nil {
		// Real Redis error
		log.Error().Err(err).Msg("Redis error during API key validation")
		// Fallthrough to DB
	}

	// Fetch from DB
	var orgID int
	query := `SELECT id FROM organizations WHERE api_key = $1`
	err = a.db.QueryRowContext(ctx, query, apiKey).Scan(&orgID)

	if err == sql.ErrNoRows {
		// Invalid API key (never log raw secret)
		log.Warn().Msg("Invalid API key")
		return 0, nil
	} else if err != nil {
		log.Error().Err(err).Msg("Database error during API key validation")
		return 0, err
	}

	// Cache the result
	a.redisClient.Set(ctx, cacheKey, strconv.Itoa(orgID), a.cacheTTL)

	return orgID, nil
}

// InvalidateKey removes a key from the cache
func (a *APIKeyAuthenticator) InvalidateKey(ctx context.Context, apiKey string) error {
	cacheKey := fmt.Sprintf("apikey:%s", apiKey)
	return a.redisClient.Del(ctx, cacheKey).Err()
}
