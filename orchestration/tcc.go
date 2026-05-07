package orchestration

import (
	"context"
	"errors"
	"fmt"
)

// TCCParticipant is a Try-Confirm-Cancel participant. Try reserves the
// resource. Confirm finalises the reservation; Cancel rolls it back.
// Confirm and Cancel must be idempotent.
type TCCParticipant struct {
	Name    string
	Try     func(ctx context.Context) error
	Confirm func(ctx context.Context) error
	Cancel  func(ctx context.Context) error
}

// TCC orchestrates a two-phase commit across a set of participants.
type TCC struct {
	Name         string
	Participants []TCCParticipant
}

// Run executes Try across every participant. On any Try failure, Cancel
// is invoked on the participants that succeeded their Try (best-effort).
// On success, Confirm is invoked on every participant.
func (t *TCC) Run(ctx context.Context) error {
	tried := make([]int, 0, len(t.Participants))
	for i, p := range t.Participants {
		if err := p.Try(ctx); err != nil {
			t.cancelTried(ctx, tried)
			return fmt.Errorf("tcc %q: try %q: %w", t.Name, p.Name, err)
		}
		tried = append(tried, i)
	}

	var confirmErrs []error
	for _, idx := range tried {
		if err := t.Participants[idx].Confirm(ctx); err != nil {
			confirmErrs = append(confirmErrs, fmt.Errorf("confirm %q: %w", t.Participants[idx].Name, err))
		}
	}
	if len(confirmErrs) > 0 {
		return errors.Join(confirmErrs...)
	}
	return nil
}

func (t *TCC) cancelTried(ctx context.Context, tried []int) {
	for i := len(tried) - 1; i >= 0; i-- {
		p := t.Participants[tried[i]]
		if p.Cancel != nil {
			_ = p.Cancel(ctx)
		}
	}
}
