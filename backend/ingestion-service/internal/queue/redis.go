package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/observer/backend/shared/config"
	"github.com/observer/backend/shared/models"
	"github.com/observer/backend/shared/utils"
	"github.com/rs/zerolog/log"
)

// RedisProducer implements Producer interface using Redis Streams
type RedisProducer struct {
	client     *redis.Client
	streamName string
	maxRetries int
}

// NewRedisProducer creates a new Redis Stream producer
func NewRedisProducer(cfg config.RedisConfig) (*RedisProducer, error) {
	// Parse Redis URL and create client
	opt, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid Redis URL: %w", err)
	}

	client := redis.NewClient(opt)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Info().
		Str("stream", cfg.StreamName).
		Msg("Redis producer connected")

	return &RedisProducer{
		client:     client,
		streamName: cfg.StreamName,
		maxRetries: cfg.MaxRetries,
	}, nil
}

// Push pushes a metric event to Redis Stream
// Implements retry logic with exponential backoff
func (p *RedisProducer) Push(ctx context.Context, event *models.MetricEvent) error {
	// Serialize event to JSON
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Retry configuration
	retryConfig := utils.RetryConfig{
		MaxAttempts:  p.maxRetries,
		InitialDelay: 50 * time.Millisecond,
		MaxDelay:     1 * time.Second,
		Multiplier:   2.0,
	}

	// Push to Redis Stream with retry
	err = utils.Retry(retryConfig, func() error {
		return p.pushToStream(ctx, eventJSON)
	})

	if err != nil {
		return fmt.Errorf("failed to push to Redis Stream after %d attempts: %w", p.maxRetries, err)
	}

	return nil
}

// pushToStream performs the actual Redis XADD operation
func (p *RedisProducer) pushToStream(ctx context.Context, eventJSON []byte) error {
	// Use XADD with maxlen to prevent unbounded stream growth
	// MAXLEN ~ 1000000 keeps approximately 1M events in the stream
	args := &redis.XAddArgs{
		Stream: p.streamName,
		MaxLen: 1000000, // Approximate max length (uses ~ for efficiency)
		Approx: true,
		Values: map[string]interface{}{
			"data":      eventJSON,
			"timestamp": time.Now().Unix(),
		},
	}

	_, err := p.client.XAdd(ctx, args).Result()
	if err != nil {
		return fmt.Errorf("XADD failed: %w", err)
	}

	return nil
}

// Ping checks Redis connectivity
func (p *RedisProducer) Ping(ctx context.Context) error {
	return p.client.Ping(ctx).Err()
}

// Close closes the Redis connection
func (p *RedisProducer) Close() error {
	return p.client.Close()
}

// GetClient returns the underlying Redis client
// Used for dependency health checks
func (p *RedisProducer) GetClient() *redis.Client {
	return p.client
}
