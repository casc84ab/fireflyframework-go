package cache

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned by [Adapter.Get] when the key is absent.
var ErrNotFound = errors.New("firefly/cache: not found")

// Adapter is the canonical Firefly cache port. Implementations must be
// safe for concurrent use.
type Adapter interface {
	// Get returns the cached bytes for key, or ErrNotFound when absent.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set stores value under key for the given ttl. ttl<=0 means no expiry.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error

	// Delete removes the entry. A missing key is a no-op (returns nil).
	Delete(ctx context.Context, key string) error

	// Name returns a human-readable adapter identifier (memory|redis|noop|...).
	Name() string

	// HealthCheck returns nil when the backend is reachable.
	HealthCheck(ctx context.Context) error
}
