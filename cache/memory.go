package cache

import (
	"context"
	"sync"
	"time"
)

// Memory is the in-process [Adapter] backed by a map with per-entry
// TTLs. Suitable for development, tests, and single-instance deployments.
type Memory struct {
	mu      sync.RWMutex
	entries map[string]memEntry
}

type memEntry struct {
	value []byte
	exp   time.Time
}

// NewMemory returns an empty Memory adapter.
func NewMemory() *Memory { return &Memory{entries: make(map[string]memEntry)} }

// Name implements [Adapter].
func (m *Memory) Name() string { return "memory" }

// HealthCheck implements [Adapter] — memory adapter is always healthy.
func (m *Memory) HealthCheck(_ context.Context) error { return nil }

// Get implements [Adapter].
func (m *Memory) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.RLock()
	e, ok := m.entries[key]
	m.mu.RUnlock()
	if !ok {
		return nil, ErrNotFound
	}
	if !e.exp.IsZero() && time.Now().After(e.exp) {
		m.mu.Lock()
		delete(m.entries, key)
		m.mu.Unlock()
		return nil, ErrNotFound
	}
	cp := make([]byte, len(e.value))
	copy(cp, e.value)
	return cp, nil
}

// Set implements [Adapter].
func (m *Memory) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	cp := make([]byte, len(value))
	copy(cp, value)
	exp := time.Time{}
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	m.mu.Lock()
	m.entries[key] = memEntry{value: cp, exp: exp}
	m.mu.Unlock()
	return nil
}

// Delete implements [Adapter].
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.entries, key)
	m.mu.Unlock()
	return nil
}

// Len returns the number of entries (including expired-but-uncollected).
func (m *Memory) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.entries)
}
