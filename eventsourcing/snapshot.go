package eventsourcing

import (
	"context"
	"sync"
)

// Snapshot is a periodic state capture used to bound rehydration cost.
type Snapshot struct {
	AggregateID   string `json:"aggregateId"`
	AggregateType string `json:"aggregateType"`
	Version       int64  `json:"version"`
	Payload       []byte `json:"payload"`
}

// SnapshotStore persists snapshots. The default in-memory implementation
// keeps only the latest version per aggregate.
type SnapshotStore interface {
	Latest(ctx context.Context, aggregateID string) (*Snapshot, error)
	Save(ctx context.Context, snap Snapshot) error
}

// MemorySnapshotStore implements [SnapshotStore] in-process.
type MemorySnapshotStore struct {
	mu sync.RWMutex
	m  map[string]Snapshot
}

// NewMemorySnapshotStore returns an empty snapshot store.
func NewMemorySnapshotStore() *MemorySnapshotStore {
	return &MemorySnapshotStore{m: map[string]Snapshot{}}
}

// Latest implements [SnapshotStore].
func (s *MemorySnapshotStore) Latest(_ context.Context, id string) (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if v, ok := s.m[id]; ok {
		return &v, nil
	}
	return nil, nil // No snapshot is a soft miss, not an error.
}

// Save implements [SnapshotStore].
func (s *MemorySnapshotStore) Save(_ context.Context, snap Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[snap.AggregateID] = snap
	return nil
}
