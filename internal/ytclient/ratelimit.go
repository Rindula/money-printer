package ytclient

import (
	"context"
	"time"
)

// rateLimiter implements a simple token bucket rate limiter.
type rateLimiter struct {
	tokens   chan struct{}
	interval time.Duration
}

// newRateLimiter creates a rate limiter that allows maxPerSecond requests.
func newRateLimiter(maxPerSecond float64) *rateLimiter {
	interval := time.Duration(float64(time.Second) / maxPerSecond)
	rl := &rateLimiter{
		tokens:   make(chan struct{}, int(maxPerSecond)),
		interval: interval,
	}

	// Pre-fill the bucket
	for i := 0; i < int(maxPerSecond); i++ {
		rl.tokens <- struct{}{}
	}

	// Refill tokens at the specified interval
	go rl.refill(int(maxPerSecond))

	return rl
}

func (rl *rateLimiter) refill(max int) {
	ticker := time.NewTicker(rl.interval)
	defer ticker.Stop()

	for range ticker.C {
		select {
		case rl.tokens <- struct{}{}:
		default:
			// Bucket full, skip
		}
	}
}

// Wait blocks until a token is available or the context is canceled.
func (rl *rateLimiter) Wait(ctx context.Context) error {
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
