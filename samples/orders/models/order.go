package ordersmodels

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Order is the persistence shape of an order entity.
type Order struct {
	ID        string
	Customer  string
	Sku       string
	Quantity  int
	Total     float64
	Status    string
	CreatedAt time.Time
}

// ErrNotFound is the canonical missing-order error.
var ErrNotFound = errors.New("orders: not found")

// Repository is the order persistence boundary.
type Repository interface {
	Save(ctx context.Context, o Order) (Order, error)
	Get(ctx context.Context, id string) (Order, error)
}

// MemoryRepository is the in-process implementation.
type MemoryRepository struct {
	mu    sync.RWMutex
	store map[string]Order
}

// NewMemoryRepository returns an empty MemoryRepository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{store: make(map[string]Order)}
}

// Save implements [Repository].
func (r *MemoryRepository) Save(_ context.Context, o Order) (Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[o.ID] = o
	return o, nil
}

// Get implements [Repository].
func (r *MemoryRepository) Get(_ context.Context, id string) (Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.store[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}
