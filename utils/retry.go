package utils

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"time"
)

// RetryConfig controls Do's behaviour. The defaults — 3 attempts,
// 100 ms initial delay, 2× multiplier, 5 s cap, ±20 % jitter — match
// the Java RetryUtils defaults.
type RetryConfig struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	JitterRatio  float64 // 0..1; 0.2 = ±20 %
	RetryableErr func(error) bool
}

// DefaultRetry returns the canonical retry policy.
func DefaultRetry() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
		JitterRatio:  0.2,
		RetryableErr: nil,
	}
}

// Do retries fn with exponential backoff until it succeeds, the context
// is cancelled, or MaxAttempts is reached. The final error is returned.
//
// If RetryableErr is non-nil and returns false for an error, Do
// short-circuits and returns immediately — useful for non-retryable
// 4xx responses.
func Do(ctx context.Context, cfg RetryConfig, fn func(ctx context.Context) error) error {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 1
	}
	if cfg.InitialDelay <= 0 {
		cfg.InitialDelay = 100 * time.Millisecond
	}
	if cfg.Multiplier < 1 {
		cfg.Multiplier = 2.0
	}
	if cfg.MaxDelay <= 0 {
		cfg.MaxDelay = 30 * time.Second
	}

	var lastErr error
	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return errors.Join(lastErr, err)
		}
		err := fn(ctx)
		if err == nil {
			return nil
		}
		lastErr = err
		if cfg.RetryableErr != nil && !cfg.RetryableErr(err) {
			return err
		}
		if attempt == cfg.MaxAttempts-1 {
			break
		}
		delay := backoff(cfg, attempt)
		select {
		case <-ctx.Done():
			return errors.Join(lastErr, ctx.Err())
		case <-time.After(delay):
		}
	}
	return lastErr
}

// DoValue is the typed variant of Do that returns a value alongside
// the error.
func DoValue[T any](ctx context.Context, cfg RetryConfig, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	err := Do(ctx, cfg, func(ctx context.Context) error {
		v, err := fn(ctx)
		if err != nil {
			return err
		}
		result = v
		return nil
	})
	return result, err
}

func backoff(cfg RetryConfig, attempt int) time.Duration {
	base := float64(cfg.InitialDelay) * math.Pow(cfg.Multiplier, float64(attempt))
	if base > float64(cfg.MaxDelay) {
		base = float64(cfg.MaxDelay)
	}
	if cfg.JitterRatio > 0 {
		j := cfg.JitterRatio
		if j > 1 {
			j = 1
		}
		// rand in [-j, +j]
		factor := 1.0 + (rand.Float64()*2-1)*j
		base *= factor
		if base < 0 {
			base = 0
		}
	}
	return time.Duration(base)
}
