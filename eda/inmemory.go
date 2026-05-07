package eda

import (
	"context"
	"sync"
)

// InMemory is the canonical in-process [Broker]. Each topic has a
// fan-out list of handlers; Publish runs every handler synchronously
// in the publisher's goroutine.
//
// Suitable for tests, single-binary services, and the default starter
// configuration that does not opt into Kafka or RabbitMQ.
type InMemory struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	closed   bool
}

// NewInMemory returns an empty in-memory broker.
func NewInMemory() *InMemory { return &InMemory{handlers: make(map[string][]Handler)} }

// Publish implements [Publisher]. The first handler error short-circuits
// dispatch to remaining handlers, and is returned to the caller — match
// the Java/.NET semantics.
func (b *InMemory) Publish(ctx context.Context, ev Event) error {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return context.Canceled
	}
	hs := make([]Handler, len(b.handlers[ev.Topic]))
	copy(hs, b.handlers[ev.Topic])
	b.mu.RUnlock()
	for _, h := range hs {
		if err := h(ctx, ev); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe implements [Subscriber].
func (b *InMemory) Subscribe(_ context.Context, topic string, h Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return context.Canceled
	}
	b.handlers[topic] = append(b.handlers[topic], h)
	return nil
}

// Close marks the broker as closed; subsequent Publish/Subscribe calls
// return [context.Canceled].
func (b *InMemory) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	b.handlers = nil
	return nil
}
