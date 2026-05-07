package eventsourcing

import (
	"context"
	"sync"
)

// Projection is a read-side handler that consumes events to build a
// query model. Implementations must be idempotent — events may be
// replayed during recovery.
type Projection interface {
	Name() string
	Apply(ctx context.Context, ev DomainEvent) error
}

// ProjectionRunner dispatches events to a set of projections. Used by
// the starter to build read models on the fly during normal operation
// and to rebuild them from scratch on demand.
type ProjectionRunner struct {
	mu          sync.RWMutex
	projections []Projection
}

// NewProjectionRunner returns an empty runner.
func NewProjectionRunner() *ProjectionRunner { return &ProjectionRunner{} }

// Register adds a projection.
func (r *ProjectionRunner) Register(p Projection) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.projections = append(r.projections, p)
}

// Apply dispatches ev to every registered projection. The first error
// short-circuits.
func (r *ProjectionRunner) Apply(ctx context.Context, ev DomainEvent) error {
	r.mu.RLock()
	pps := make([]Projection, len(r.projections))
	copy(pps, r.projections)
	r.mu.RUnlock()
	for _, p := range pps {
		if err := p.Apply(ctx, ev); err != nil {
			return err
		}
	}
	return nil
}

// Replay re-applies all events in id's stream — used by the rebuild
// admin endpoint to recover a corrupted read model.
func (r *ProjectionRunner) Replay(ctx context.Context, store EventStore, id string) error {
	evs, err := store.Load(ctx, id)
	if err != nil {
		return err
	}
	for _, ev := range evs {
		if err := r.Apply(ctx, ev); err != nil {
			return err
		}
	}
	return nil
}
