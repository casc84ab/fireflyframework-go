package eventsourcing

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrConcurrency is returned by [EventStore.Append] when the expected
// version doesn't match the current head — the optimistic-concurrency
// signal that another writer raced.
var ErrConcurrency = errors.New("firefly/eventsourcing: concurrency conflict")

// ErrAggregateNotFound is returned by [EventStore.Load] when no events
// exist for the requested aggregate id.
var ErrAggregateNotFound = errors.New("firefly/eventsourcing: aggregate not found")

// DomainEvent is the wire-shape of every persisted event. Wire-compatible
// with the Java EventEnvelope and .NET DomainEvent.
type DomainEvent struct {
	AggregateID   string         `json:"aggregateId"`
	AggregateType string         `json:"aggregateType"`
	Version       int64          `json:"version"`
	Type          string         `json:"type"`
	Time          time.Time      `json:"time"`
	Payload       []byte         `json:"payload"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// AggregateRoot is embedded by domain aggregates. It tracks the
// in-memory uncommitted events and the loaded version. Aggregates apply
// state transitions inside their command methods and append the event
// via [AggregateRoot.Raise].
type AggregateRoot struct {
	ID          string
	Type        string
	Version     int64
	uncommitted []DomainEvent
}

// Raise records a state-changing event. The event is buffered until
// [EventStore.Save] persists it.
func (a *AggregateRoot) Raise(eventType string, payload []byte) {
	a.Version++
	a.uncommitted = append(a.uncommitted, DomainEvent{
		AggregateID:   a.ID,
		AggregateType: a.Type,
		Version:       a.Version,
		Type:          eventType,
		Time:          time.Now().UTC(),
		Payload:       payload,
	})
}

// Uncommitted returns the buffered events. Callers should pass these
// to [EventStore.Append] then [Clear] them.
func (a *AggregateRoot) Uncommitted() []DomainEvent { return a.uncommitted }

// Clear empties the uncommitted buffer.
func (a *AggregateRoot) Clear() { a.uncommitted = nil }

// EventStore is the persistence boundary for event-sourced aggregates.
type EventStore interface {
	// Append persists events for aggregateID after the expected version.
	// Returns ErrConcurrency if expectedVersion no longer matches the head.
	Append(ctx context.Context, aggregateID string, expectedVersion int64, events []DomainEvent) error

	// Load returns every event for aggregateID, ordered by version asc.
	Load(ctx context.Context, aggregateID string) ([]DomainEvent, error)

	// LoadAfter returns events whose Version > sinceVersion.
	LoadAfter(ctx context.Context, aggregateID string, sinceVersion int64) ([]DomainEvent, error)
}

// MemoryEventStore is the in-process implementation — suitable for tests
// and for the default Starter.Domain wiring before a real DB is added.
type MemoryEventStore struct {
	mu      sync.RWMutex
	streams map[string][]DomainEvent
}

// NewMemoryEventStore returns an empty store.
func NewMemoryEventStore() *MemoryEventStore {
	return &MemoryEventStore{streams: map[string][]DomainEvent{}}
}

// Append implements [EventStore].
func (s *MemoryEventStore) Append(_ context.Context, id string, expectedVersion int64, events []DomainEvent) error {
	if len(events) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current := int64(len(s.streams[id]))
	if expectedVersion != current {
		return ErrConcurrency
	}
	s.streams[id] = append(s.streams[id], events...)
	return nil
}

// Load implements [EventStore].
func (s *MemoryEventStore) Load(_ context.Context, id string) ([]DomainEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	evs, ok := s.streams[id]
	if !ok || len(evs) == 0 {
		return nil, ErrAggregateNotFound
	}
	cp := make([]DomainEvent, len(evs))
	copy(cp, evs)
	return cp, nil
}

// LoadAfter implements [EventStore].
func (s *MemoryEventStore) LoadAfter(_ context.Context, id string, since int64) ([]DomainEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	evs := s.streams[id]
	out := make([]DomainEvent, 0)
	for _, e := range evs {
		if e.Version > since {
			out = append(out, e)
		}
	}
	return out, nil
}
