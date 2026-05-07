package resilience

import (
	"context"
	"errors"
	"time"
)

// ErrTimeout is returned by [Timeout.Execute] when fn does not complete
// within the budget.
var ErrTimeout = errors.New("firefly/resilience: timeout")

// Timeout enforces a per-call deadline — fn runs in its own goroutine
// so a stuck call never starves the caller.
type Timeout struct{ Budget time.Duration }

// NewTimeout returns a Timeout with the given budget.
func NewTimeout(budget time.Duration) *Timeout { return &Timeout{Budget: budget} }

// Execute runs fn and returns ErrTimeout if it doesn't complete within Budget.
// The supplied ctx is honoured — its cancellation aborts the call.
func (t *Timeout) Execute(ctx context.Context, fn func() error) error {
	if t.Budget <= 0 {
		return fn()
	}
	tctx, cancel := context.WithTimeout(ctx, t.Budget)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		return err
	case <-tctx.Done():
		if errors.Is(tctx.Err(), context.DeadlineExceeded) {
			return ErrTimeout
		}
		return tctx.Err()
	}
}
