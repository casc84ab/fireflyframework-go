package ordersinterfaces

import (
	"errors"
	"time"
)

// PlaceOrderRequest is the wire-shape of POST /api/v1/orders.
type PlaceOrderRequest struct {
	Customer string  `json:"customer"`
	Sku      string  `json:"sku"`
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total"`
}

// Validate runs domain validation. Implements [cqrs.Validatable].
func (r PlaceOrderRequest) Validate() error {
	if r.Customer == "" {
		return errors.New("customer is required")
	}
	if r.Sku == "" {
		return errors.New("sku is required")
	}
	if r.Quantity <= 0 {
		return errors.New("quantity must be > 0")
	}
	if r.Total <= 0 {
		return errors.New("total must be > 0")
	}
	return nil
}

// OrderDTO is the wire-shape returned by the orders endpoint.
type OrderDTO struct {
	ID        string    `json:"id"`
	Customer  string    `json:"customer"`
	Sku       string    `json:"sku"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

// GetOrderQuery is the query message for the GET endpoint.
type GetOrderQuery struct {
	ID string `json:"id"`
}

// CacheTTL implements [cqrs.Cacheable] — 30 s read-side caching.
func (GetOrderQuery) CacheTTL() time.Duration { return 30 * time.Second }
