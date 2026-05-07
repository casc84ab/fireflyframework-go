package cache

import (
	"context"
	"time"
)

// NoOp is the disabled cache: every Get misses, every Set/Delete
// silently succeeds. Used as the default in services that opt out of
// caching, mirroring the Java/.NET NoOp adapters.
type NoOp struct{}

// Name implements [Adapter].
func (NoOp) Name() string { return "noop" }

// HealthCheck implements [Adapter].
func (NoOp) HealthCheck(_ context.Context) error { return nil }

// Get always returns ErrNotFound.
func (NoOp) Get(_ context.Context, _ string) ([]byte, error) { return nil, ErrNotFound }

// Set is a no-op.
func (NoOp) Set(_ context.Context, _ string, _ []byte, _ time.Duration) error { return nil }

// Delete is a no-op.
func (NoOp) Delete(_ context.Context, _ string) error { return nil }
