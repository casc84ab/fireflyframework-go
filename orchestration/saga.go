package orchestration

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// CompensationPolicy controls how a saga handles compensation failures.
type CompensationPolicy int

const (
	// CompensateBestEffort logs and continues compensating remaining
	// steps even if one compensation fails — the default.
	CompensateBestEffort CompensationPolicy = iota
	// CompensateStopOnError aborts the rollback at the first compensation
	// failure and surfaces a [CompensationError] wrapping the offender.
	CompensateStopOnError
)

// Step is a single saga unit. Execute moves the saga forward; Compensate
// rolls back the side-effects of Execute. Steps must be idempotent —
// the engine may retry both phases.
type Step struct {
	Name       string
	Execute    func(ctx context.Context) error
	Compensate func(ctx context.Context) error
}

// CompensationError is returned by [Saga.Run] when compensation itself
// errs. Original holds the failure that triggered rollback.
type CompensationError struct {
	Step       string
	Original   error
	Compensate error
}

// Error implements [error].
func (e *CompensationError) Error() string {
	return fmt.Sprintf("saga: compensation failed at step %q: %v (original: %v)", e.Step, e.Compensate, e.Original)
}

// Unwrap returns the original error that triggered rollback.
func (e *CompensationError) Unwrap() error { return e.Original }

// Saga runs Steps sequentially. On any Execute failure, already-executed
// steps are compensated in reverse order under the configured policy.
type Saga struct {
	Name   string
	Steps  []Step
	Policy CompensationPolicy
}

// Outcome captures the saga's terminal state.
type Outcome struct {
	Saga          string
	Status        string // "completed" | "compensated" | "failed"
	StepsExecuted []string
	StepsRolled   []string
	Error         error
	StartedAt     time.Time
	FinishedAt    time.Time
}

// Run executes the saga. The returned outcome is always populated; the
// returned error is non-nil iff the saga failed (whether or not
// compensation succeeded).
func (s *Saga) Run(ctx context.Context) (Outcome, error) {
	out := Outcome{Saga: s.Name, StartedAt: time.Now().UTC()}
	defer func() { out.FinishedAt = time.Now().UTC() }()

	executed := make([]int, 0, len(s.Steps))
	for i, step := range s.Steps {
		if err := ctx.Err(); err != nil {
			out.Status = "failed"
			out.Error = err
			return out, err
		}
		if err := step.Execute(ctx); err != nil {
			out.Error = fmt.Errorf("step %q: %w", step.Name, err)
			out.Status = "compensated"
			rolled, comp := s.compensate(ctx, executed)
			out.StepsRolled = rolled
			if comp != nil && s.Policy == CompensateStopOnError {
				return out, &CompensationError{Step: step.Name, Original: out.Error, Compensate: comp}
			}
			return out, out.Error
		}
		executed = append(executed, i)
		out.StepsExecuted = append(out.StepsExecuted, step.Name)
	}
	out.Status = "completed"
	return out, nil
}

// compensate rolls back the executed steps in reverse order, returning
// the names rolled and the first compensation error (if any).
func (s *Saga) compensate(ctx context.Context, executed []int) ([]string, error) {
	var rolled []string
	var firstErr error
	for i := len(executed) - 1; i >= 0; i-- {
		step := s.Steps[executed[i]]
		if step.Compensate == nil {
			continue
		}
		if err := step.Compensate(ctx); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			if s.Policy == CompensateStopOnError {
				return rolled, err
			}
			continue
		}
		rolled = append(rolled, step.Name)
	}
	return rolled, firstErr
}

// IsCompensationError reports whether err (or anything it wraps) is a
// [CompensationError].
func IsCompensationError(err error) bool {
	var ce *CompensationError
	return errors.As(err, &ce)
}
