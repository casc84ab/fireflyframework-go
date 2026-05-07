package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Typed wraps an [Adapter] with JSON-encoded read/write helpers for any
// type T — the canonical way services interact with the cache.
type Typed[T any] struct {
	Adapter Adapter
}

// NewTyped returns a Typed[T] over a.
func NewTyped[T any](a Adapter) *Typed[T] { return &Typed[T]{Adapter: a} }

// Get fetches and JSON-decodes the value at key.
func (t *Typed[T]) Get(ctx context.Context, key string) (T, error) {
	var zero T
	raw, err := t.Adapter.Get(ctx, key)
	if err != nil {
		return zero, err
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, err
	}
	return v, nil
}

// Set JSON-encodes value and writes it under key.
func (t *Typed[T]) Set(ctx context.Context, key string, value T, ttl time.Duration) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return t.Adapter.Set(ctx, key, raw, ttl)
}

// GetOrSet returns the cached value or, on miss, computes it via
// loader, caches it for ttl and returns it. A miss is signalled by
// [ErrNotFound].
func (t *Typed[T]) GetOrSet(ctx context.Context, key string, ttl time.Duration, loader func(ctx context.Context) (T, error)) (T, error) {
	v, err := t.Get(ctx, key)
	if err == nil {
		return v, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return v, err
	}
	loaded, err := loader(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	if err := t.Set(ctx, key, loaded, ttl); err != nil {
		// Caching failure should not mask successful load.
		return loaded, nil
	}
	return loaded, nil
}
