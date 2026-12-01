package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/observer/backend/shared/config"
	"github.com/observer/backend/shared/models"
	"github.com/observer/backend/worker-service/internal/processor"
	"github.com/rs/zerolog/log"
)

// RedisConsumer consumes events from Redis Streams
type RedisConsumer struct {
	client        *redis.Client
	streamName    string
	consumerGroup string
	processor     *processor.BatchProcessor
}

// NewRedisConsumer creates a new Redis Stream consumer
func NewRedisConsumer(cfg config.RedisConfig, proc *processor.BatchProcessor) (*RedisConsumer, error) {
	// Parse Redis URL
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

	consumer := &RedisConsumer{
		client:        client,
		streamName:    cfg.StreamName,
		consumerGroup: cfg.ConsumerGroup,
		processor:     proc,
	}

	// Acknowledge Redis Stream messages only after BatchProcessor writes them durably
	proc.SetAckFunc(func(ackCtx context.Context, messageIDs []string) error {
		return client.XAck(ackCtx, cfg.StreamName, cfg.ConsumerGroup, messageIDs...).Err()
	})

	// Create consumer group if it doesn't exist
	if err := consumer.ensureConsumerGroup(ctx); err != nil {
		log.Warn().Err(err).Msg("Failed to create consumer group (may already exist)")
	}

	log.Info().
		Str("stream", cfg.StreamName).
		Str("group", cfg.ConsumerGroup).
		Msg("Redis consumer initialized")

	return consumer, nil
}

// ensureConsumerGroup creates the consumer group if it doesn't exist
func (c *RedisConsumer) ensureConsumerGroup(ctx context.Context) error {
	// Try to create consumer group starting from the beginning
	// If group already exists, this will fail (which is fine)
	err := c.client.XGroupCreateMkStream(ctx, c.streamName, c.consumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}
	return nil
}

// Consume starts consuming messages from the stream
// This is a blocking call that runs until context is cancelled
func (c *RedisConsumer) Consume(ctx context.Context, workerID int) error {
	consumerName := fmt.Sprintf("worker-%d", workerID)

	log.Info().
		Str("consumer", consumerName).
		Msg("Starting to consume messages")

	for {
		select {
		case <-ctx.Done():
			log.Info().Str("consumer", consumerName).Msg("Context cancelled, stopping consumer")
			return nil
		default:
			// Read from stream
			if err := c.readAndProcess(ctx, consumerName); err != nil {
				if ctx.Err() != nil {
					return nil // Context cancelled
				}
				log.Error().Err(err).Str("consumer", consumerName).Msg("Error reading from stream")

				// Sleep briefly before retrying
				time.Sleep(1 * time.Second)
			}
		}
	}
}

// readAndProcess reads messages from stream and processes them
func (c *RedisConsumer) readAndProcess(ctx context.Context, consumerName string) error {
	// Read messages from the consumer group
	// Block for 2 seconds waiting for new messages
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    c.consumerGroup,
		Consumer: consumerName,
		Streams:  []string{c.streamName, ">"}, // ">" means new messages
		Count:    100,                         // Read up to 100 messages at once
		Block:    2 * time.Second,
	}).Result()

	if err != nil {
		if err == redis.Nil {
			// No new messages, this is normal
			return nil
		}
		return fmt.Errorf("XREADGROUP failed: %w", err)
	}

	// Process each stream (we only have one); XAck happens inside BatchProcessor after durable write
	for _, stream := range streams {
		for _, message := range stream.Messages {
			if err := c.processMessage(ctx, message); err != nil {
				log.Error().
					Err(err).
					Str("message_id", message.ID).
					Msg("Failed to process message")
				continue
			}
		}
	}

	return nil
}

// processMessage processes a single message
func (c *RedisConsumer) processMessage(ctx context.Context, msg redis.XMessage) error {
	// Extract event data
	dataStr, ok := msg.Values["data"].(string)
	if !ok {
		return fmt.Errorf("message missing 'data' field")
	}

	// Parse event
	var event models.MetricEvent
	if err := json.Unmarshal([]byte(dataStr), &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	// Add to batch processor with stream message ID for post-write acknowledgement
	if err := c.processor.AddEventWithID(ctx, &event, msg.ID); err != nil {
		return fmt.Errorf("failed to add event to processor: %w", err)
	}

	return nil
}

// Close closes the Redis connection
func (c *RedisConsumer) Close() error {
	return c.client.Close()
}
