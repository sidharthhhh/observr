package utils

import (
	"math"
	"time"
)

// RetryConfig holds retry configuration
type RetryConfig struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

// DefaultRetryConfig returns sensible retry defaults
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     10 * time.Second,
		Multiplier:   2.0,
	}
}

// RetryFunc is a function that may fail and should be retried
type RetryFunc func() error

// Retry executes a function with exponential backoff retry logic
// Returns nil if successful within max attempts, otherwise returns last error
func Retry(config RetryConfig, fn RetryFunc) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil // Success
		}

		lastErr = err

		// Don't sleep after last attempt
		if attempt < config.MaxAttempts {
			time.Sleep(delay)

			// Calculate next delay with exponential backoff
			delay = time.Duration(float64(delay) * config.Multiplier)
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}
		}
	}

	return lastErr
}

// CalculateBackoff calculates exponential backoff delay
func CalculateBackoff(attempt int, initial, max time.Duration) time.Duration {
	// Calculate exponential backoff: initial * 2^attempt
	backoff := float64(initial) * math.Pow(2, float64(attempt))

	// Cap at maximum
	if backoff > float64(max) {
		backoff = float64(max)
	}

	return time.Duration(backoff)
}
