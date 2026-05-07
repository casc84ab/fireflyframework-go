package eda

import (
	"context"
	"errors"
)

// KafkaConfig captures the wiring needed by a production Kafka adapter.
// The concrete client (franz-go's kgo.Client) is supplied by the
// application's main.go; this package only carries the contract so
// services can be tested against [InMemory] and switched to Kafka via
// configuration.
type KafkaConfig struct {
	Brokers       []string
	ClientID      string
	ConsumerGroup string
	TLS           bool
	SchemaRegURL  string
}

// ErrKafkaUnavailable is returned by the placeholder Kafka builder
// shipped with the framework. Service authors swap in a real
// franz-go-backed implementation by registering it with the starter.
var ErrKafkaUnavailable = errors.New("firefly/eda: kafka adapter not registered (use NewKafkaBroker from a kafka-eda module)")

// NewKafkaBroker is the placeholder factory invoked by the starter when
// the EDA configuration selects Kafka. Until a real franz-go-backed
// module is registered (planned: fireflyframework-go/eda-kafka), this
// returns ErrKafkaUnavailable.
//
// This explicit failure is deliberate — it surfaces a missing
// dependency at startup rather than silently falling back to in-memory.
func NewKafkaBroker(_ context.Context, _ KafkaConfig) (Broker, error) {
	return nil, ErrKafkaUnavailable
}
