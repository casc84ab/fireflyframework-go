package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrRateLimited is returned by [RateLimiter.Execute] when the bucket is empty.
var ErrRateLimited = errors.New("firefly/resilience: rate limited")

// RateLimiter is a simple token-bucket limiter — Burst tokens replenish
// at Rate per second.
type RateLimiter struct {
	mu       sync.Mutex
	rate     float64 // tokens per second
	burst    float64
	tokens   float64
	lastTick time.Time
	now      func() time.Time
}

// NewRateLimiter returns a limiter that emits `rate` tokens per second
// up to `burst` accumulated tokens.
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	return &RateLimiter{rate: rate, burst: float64(burst), tokens: float64(burst), lastTick: time.Now(), now: time.Now}
}

// Allow returns true if a token is available, consuming it. Non-blocking.
func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refill()
	if r.tokens < 1 {
		return false
	}
	r.tokens--
	return true
}

// Execute runs fn iff a token is available; otherwise returns ErrRateLimited.
func (r *RateLimiter) Execute(_ context.Context, fn func() error) error {
	if !r.Allow() {
		return ErrRateLimited
	}
	return fn()
}

// Wait blocks until a token is available or ctx is cancelled.
func (r *RateLimiter) Wait(ctx context.Context) error {
	for {
		r.mu.Lock()
		r.refill()
		if r.tokens >= 1 {
			r.tokens--
			r.mu.Unlock()
			return nil
		}
		need := 1 - r.tokens
		wait := time.Duration(need / r.rate * float64(time.Second))
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (r *RateLimiter) refill() {
	now := r.now()
	elapsed := now.Sub(r.lastTick).Seconds()
	r.lastTick = now
	r.tokens += elapsed * r.rate
	if r.tokens > r.burst {
		r.tokens = r.burst
	}
}
