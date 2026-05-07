package cache

import (
	"context"
	"errors"
	"time"
)

// Fallback chains a primary adapter with a secondary so that any failure
// from the primary (other than ErrNotFound) demotes the request to the
// secondary. The .NET port calls this pattern "primary + fallback".
type Fallback struct {
	Primary, Secondary Adapter
}

// NewFallback returns a Fallback wrapping primary and secondary.
func NewFallback(primary, secondary Adapter) *Fallback {
	return &Fallback{Primary: primary, Secondary: secondary}
}

// Name implements [Adapter].
func (f *Fallback) Name() string {
	return "fallback(" + f.Primary.Name() + "+" + f.Secondary.Name() + ")"
}

// HealthCheck reports healthy when at least one of the adapters is healthy.
func (f *Fallback) HealthCheck(ctx context.Context) error {
	if err := f.Primary.HealthCheck(ctx); err == nil {
		return nil
	}
	return f.Secondary.HealthCheck(ctx)
}

// Get tries primary first; on transport failure falls through to secondary.
// ErrNotFound from primary is treated as a hit-miss and the secondary is
// consulted as well — the union of both stores is the effective view.
func (f *Fallback) Get(ctx context.Context, key string) ([]byte, error) {
	v, err := f.Primary.Get(ctx, key)
	if err == nil {
		return v, nil
	}
	if !errors.Is(err, ErrNotFound) && !isTransport(err) {
		// Unknown error class — surface it.
		return nil, err
	}
	return f.Secondary.Get(ctx, key)
}

// Set writes to both adapters; the first error wins.
func (f *Fallback) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if err := f.Primary.Set(ctx, key, value, ttl); err != nil && !isTransport(err) {
		return err
	}
	return f.Secondary.Set(ctx, key, value, ttl)
}

// Delete removes from both adapters. The first non-transport error wins.
func (f *Fallback) Delete(ctx context.Context, key string) error {
	if err := f.Primary.Delete(ctx, key); err != nil && !isTransport(err) {
		return err
	}
	return f.Secondary.Delete(ctx, key)
}

// isTransport is a hook for distinguishing transport / connectivity
// failures from logical errors. The default treats every non-ErrNotFound
// error as transport, demoting aggressively to the secondary.
func isTransport(err error) bool { return !errors.Is(err, ErrNotFound) }
