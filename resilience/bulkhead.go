package resilience

import (
	"context"
	"errors"
)

// ErrBulkheadFull is returned when a non-blocking acquisition fails.
var ErrBulkheadFull = errors.New("firefly/resilience: bulkhead full")

// Bulkhead caps concurrent calls — analogous to a thread-pool isolation
// boundary in JVM frameworks.
type Bulkhead struct{ sem chan struct{} }

// NewBulkhead returns a bulkhead allowing up to maxConcurrent in-flight calls.
func NewBulkhead(maxConcurrent int) *Bulkhead {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Bulkhead{sem: make(chan struct{}, maxConcurrent)}
}

// Execute acquires a slot, runs fn, releases. Blocks for ctx until a slot
// frees up; cancels via ctx.
func (b *Bulkhead) Execute(ctx context.Context, fn func() error) error {
	select {
	case b.sem <- struct{}{}:
		defer func() { <-b.sem }()
		return fn()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TryExecute is the non-blocking variant — returns ErrBulkheadFull if no
// slot is available.
func (b *Bulkhead) TryExecute(_ context.Context, fn func() error) error {
	select {
	case b.sem <- struct{}{}:
		defer func() { <-b.sem }()
		return fn()
	default:
		return ErrBulkheadFull
	}
}
