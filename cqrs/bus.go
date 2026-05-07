package cqrs

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
)

// ErrNoHandler is returned by Send/Query when no handler is registered
// for the given command/query type.
var ErrNoHandler = errors.New("firefly/cqrs: no handler registered")

// Validatable is the optional interface honoured by the validation
// middleware — any command/query implementing it has Validate called
// before dispatch.
type Validatable interface {
	Validate() error
}

// Handler is the canonical typed handler signature.
type Handler[C, R any] func(ctx context.Context, cmd C) (R, error)

// Middleware decorates a raw any-typed handler — used for cross-cutting
// concerns (validation, authorization, query caching, tracing).
type Middleware func(next anyHandler) anyHandler

// anyHandler is the dynamic dispatch handler shape.
type anyHandler func(ctx context.Context, msg any) (any, error)

// Bus is the dispatch boundary. Commands and queries share the same
// registry — they're disambiguated only by convention (commands mutate,
// queries read).
type Bus struct {
	mu          sync.RWMutex
	handlers    map[reflect.Type]anyHandler
	middlewares []Middleware
}

// New returns an empty Bus.
func New() *Bus { return &Bus{handlers: make(map[reflect.Type]anyHandler)} }

// Use appends a middleware to the dispatch chain. Middlewares run in
// registration order (first registered wraps outermost).
func (b *Bus) Use(mw ...Middleware) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.middlewares = append(b.middlewares, mw...)
}

// Register installs h as the handler for messages of type C. Calling
// Register twice for the same C overwrites the previous handler.
func Register[C, R any](b *Bus, h Handler[C, R]) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var zero C
	t := reflect.TypeOf(zero)
	b.handlers[t] = func(ctx context.Context, msg any) (any, error) {
		c, ok := msg.(C)
		if !ok {
			return nil, fmt.Errorf("firefly/cqrs: handler type mismatch want %T got %T", zero, msg)
		}
		return h(ctx, c)
	}
}

// Send dispatches a command and returns its typed result.
func Send[C, R any](ctx context.Context, b *Bus, cmd C) (R, error) {
	var zero R
	res, err := b.dispatch(ctx, cmd)
	if err != nil {
		return zero, err
	}
	if res == nil {
		return zero, nil
	}
	r, ok := res.(R)
	if !ok {
		return zero, fmt.Errorf("firefly/cqrs: result type mismatch want %T got %T", zero, res)
	}
	return r, nil
}

// Query is a synonym for [Send] — kept for readability.
func Query[Q, R any](ctx context.Context, b *Bus, q Q) (R, error) { return Send[Q, R](ctx, b, q) }

func (b *Bus) dispatch(ctx context.Context, msg any) (any, error) {
	b.mu.RLock()
	t := reflect.TypeOf(msg)
	h, ok := b.handlers[t]
	mws := b.middlewares
	b.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %T", ErrNoHandler, msg)
	}
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h(ctx, msg)
}

// ValidationMiddleware short-circuits dispatch when the message
// implements [Validatable] and Validate returns an error.
func ValidationMiddleware() Middleware {
	return func(next anyHandler) anyHandler {
		return func(ctx context.Context, msg any) (any, error) {
			if v, ok := msg.(Validatable); ok {
				if err := v.Validate(); err != nil {
					return nil, err
				}
			}
			return next(ctx, msg)
		}
	}
}
