package data

import (
	"context"
	"errors"
)

// ErrNotFound is the canonical "no row" error returned by every
// Repository implementation.
var ErrNotFound = errors.New("firefly/data: not found")

// Repository is the generic typed CRUD contract. Implementations may
// back onto database/sql, pgx, an in-memory map, or any other store —
// service authors program against this interface.
type Repository[T any, K comparable] interface {
	FindByID(ctx context.Context, id K) (T, error)
	Find(ctx context.Context, f Filter) (Page[T], error)
	Save(ctx context.Context, entity T) (T, error)
	Delete(ctx context.Context, id K) error
}

// MemoryRepository is the in-process [Repository] backed by a map. ID
// extraction is delegated to a user-supplied keyer function.
type MemoryRepository[T any, K comparable] struct {
	keyer func(T) K
	store map[K]T
}

// NewMemoryRepository returns an empty MemoryRepository.
func NewMemoryRepository[T any, K comparable](keyer func(T) K) *MemoryRepository[T, K] {
	return &MemoryRepository[T, K]{keyer: keyer, store: make(map[K]T)}
}

// FindByID implements [Repository].
func (r *MemoryRepository[T, K]) FindByID(_ context.Context, id K) (T, error) {
	if v, ok := r.store[id]; ok {
		return v, nil
	}
	var zero T
	return zero, ErrNotFound
}

// Save implements [Repository] — upsert by id.
func (r *MemoryRepository[T, K]) Save(_ context.Context, entity T) (T, error) {
	r.store[r.keyer(entity)] = entity
	return entity, nil
}

// Delete implements [Repository].
func (r *MemoryRepository[T, K]) Delete(_ context.Context, id K) error {
	delete(r.store, id)
	return nil
}

// Find implements [Repository] — does not honour Filter predicates,
// only paging. Use a SQL-backed Repository when you need real filtering.
func (r *MemoryRepository[T, K]) Find(_ context.Context, f Filter) (Page[T], error) {
	all := make([]T, 0, len(r.store))
	for _, v := range r.store {
		all = append(all, v)
	}
	total := int64(len(all))
	page := f.Page
	size := f.Size
	if size <= 0 {
		size = len(all)
		if size == 0 {
			size = 1
		}
	}
	from := page * size
	to := from + size
	if from > len(all) {
		return NewPage[T]([]T{}, page, size, total), nil
	}
	if to > len(all) {
		to = len(all)
	}
	return NewPage(all[from:to], page, size, total), nil
}
