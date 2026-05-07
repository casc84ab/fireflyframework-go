package callbacksmodels

import (
	"context"
	"sync"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
)

// MemoryStore is the default [cbi.Store] implementation — concurrent-safe,
// suitable for tests and single-instance deployments.
type MemoryStore struct {
	mu       sync.RWMutex
	targets  map[string]cbi.Target
	attempts map[string][]cbi.Attempt
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{targets: map[string]cbi.Target{}, attempts: map[string][]cbi.Attempt{}}
}

// UpsertTarget implements [cbi.Store].
func (s *MemoryStore) UpsertTarget(_ context.Context, t cbi.Target) (cbi.Target, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.targets[t.ID] = t
	return t, nil
}

// GetTarget implements [cbi.Store].
func (s *MemoryStore) GetTarget(_ context.Context, id string) (cbi.Target, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.targets[id]
	if !ok {
		return cbi.Target{}, ErrNotFound
	}
	return t, nil
}

// ListTargets implements [cbi.Store].
func (s *MemoryStore) ListTargets(_ context.Context) ([]cbi.Target, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]cbi.Target, 0, len(s.targets))
	for _, t := range s.targets {
		out = append(out, t)
	}
	return out, nil
}

// DeleteTarget implements [cbi.Store].
func (s *MemoryStore) DeleteTarget(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.targets[id]; !ok {
		return ErrNotFound
	}
	delete(s.targets, id)
	return nil
}

// RecordAttempt implements [cbi.Store].
func (s *MemoryStore) RecordAttempt(_ context.Context, a cbi.Attempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts[a.EventID] = append(s.attempts[a.EventID], a)
	return nil
}

// ListAttempts implements [cbi.Store].
func (s *MemoryStore) ListAttempts(_ context.Context, eventID string) ([]cbi.Attempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := append([]cbi.Attempt(nil), s.attempts[eventID]...)
	return cp, nil
}
