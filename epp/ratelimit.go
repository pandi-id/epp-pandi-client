package epp

import (
	"context"
	"golang.org/x/time/rate"
)

// RateLimitConfig defines rate limiting parameters for EPP client operations.
// RequestsPerSecond controls the sustained rate of requests allowed.
// BurstSize allows temporary bursts above the sustained rate.
type RateLimitConfig struct {
	RequestsPerSecond float64
	BurstSize         int
}

// NewRateLimiter creates a token bucket rate limiter with the specified configuration.
// Defaults to 10 requests/second with burst size of 1 if invalid values are provided.
// The rate limiter uses a token bucket algorithm to enforce rate limits while allowing bursts.
func NewRateLimiter(cfg RateLimitConfig) *rate.Limiter {
	if cfg.RequestsPerSecond <= 0 {
		cfg.RequestsPerSecond = 10
	}
	if cfg.BurstSize <= 0 {
		cfg.BurstSize = 1
	}
	return rate.NewLimiter(rate.Limit(cfg.RequestsPerSecond), cfg.BurstSize)
}

// SetRateLimiter assigns a custom rate limiter to the client.
// Pass nil to disable rate limiting entirely.
func (c *Client) SetRateLimiter(limiter *rate.Limiter) {
	c.RateLimiter = limiter
}

// SetRateLimit configures rate limiting with the specified requests per second and burst size.
// This is a convenience method that creates and assigns a new rate limiter.
func (c *Client) SetRateLimit(requestsPerSecond float64, burstSize int) {
	c.RateLimiter = NewRateLimiter(RateLimitConfig{
		RequestsPerSecond: requestsPerSecond,
		BurstSize:         burstSize,
	})
}

// WaitForRateLimit blocks until the rate limiter allows the next request.
// Returns immediately if no rate limiter is configured.
// Respects context cancellation and deadlines.
func (c *Client) WaitForRateLimit(ctx context.Context) error {
	if c.RateLimiter == nil {
		return nil
	}
	return c.RateLimiter.Wait(ctx)
}
