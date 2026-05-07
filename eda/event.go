package eda

import (
	"context"
	"time"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// Event is the canonical envelope every Firefly event flows through.
// Wire-compatible with the Java/.NET ports — same JSON shape, same
// header semantics.
type Event struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Source        string            `json:"source"`
	Topic         string            `json:"topic"`
	CorrelationID string            `json:"correlationId,omitempty"`
	Time          time.Time         `json:"time"`
	Headers       map[string]string `json:"headers,omitempty"`
	Payload       []byte            `json:"payload"`
}

// NewEvent assembles an Event with a fresh ID, Time set to now, and the
// correlation id (if any) extracted from ctx.
func NewEvent(ctx context.Context, topic, eventType, source string, payload []byte) Event {
	id := kernel.NewCorrelationID()
	corr, _ := kernel.CorrelationIDFrom(ctx)
	return Event{
		ID:            id,
		Type:          eventType,
		Source:        source,
		Topic:         topic,
		CorrelationID: corr,
		Time:          time.Now().UTC(),
		Payload:       payload,
	}
}

// Publisher publishes events to a broker.
type Publisher interface {
	Publish(ctx context.Context, ev Event) error
	Close() error
}

// Handler is the consumer-side delivery callback.
type Handler func(ctx context.Context, ev Event) error

// Subscriber subscribes a Handler to a topic.
type Subscriber interface {
	Subscribe(ctx context.Context, topic string, h Handler) error
	Close() error
}

// Broker exposes both surfaces for adapters that combine them (Kafka,
// RabbitMQ, the in-memory broker).
type Broker interface {
	Publisher
	Subscriber
}
