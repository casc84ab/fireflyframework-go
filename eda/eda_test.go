package eda

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

func TestInMemoryFanout(t *testing.T) {
	b := NewInMemory()
	defer b.Close()

	var aCalls, bCalls int32
	if err := b.Subscribe(context.Background(), "orders.created", func(ctx context.Context, ev Event) error {
		atomic.AddInt32(&aCalls, 1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.Subscribe(context.Background(), "orders.created", func(ctx context.Context, ev Event) error {
		atomic.AddInt32(&bCalls, 1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ctx := kernel.WithCorrelationID(context.Background(), "corr-1")
	ev := NewEvent(ctx, "orders.created", "OrderCreated", "orders-service", []byte(`{"id":"o1"}`))
	if ev.CorrelationID != "corr-1" {
		t.Fatalf("correlation: %s", ev.CorrelationID)
	}
	if err := b.Publish(ctx, ev); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&aCalls) != 1 || atomic.LoadInt32(&bCalls) != 1 {
		t.Fatalf("fanout: a=%d b=%d", aCalls, bCalls)
	}
}

func TestInMemoryHandlerError(t *testing.T) {
	b := NewInMemory()
	defer b.Close()
	custom := errors.New("downstream")
	_ = b.Subscribe(context.Background(), "t", func(ctx context.Context, ev Event) error { return custom })
	err := b.Publish(context.Background(), NewEvent(context.Background(), "t", "X", "src", nil))
	if !errors.Is(err, custom) {
		t.Fatalf("error: %v", err)
	}
}

func TestKafkaRabbitPlaceholders(t *testing.T) {
	if _, err := NewKafkaBroker(context.Background(), KafkaConfig{}); !errors.Is(err, ErrKafkaUnavailable) {
		t.Fatalf("kafka: %v", err)
	}
	if _, err := NewRabbitMQBroker(context.Background(), RabbitMQConfig{}); !errors.Is(err, ErrRabbitMQUnavailable) {
		t.Fatalf("rabbit: %v", err)
	}
}
