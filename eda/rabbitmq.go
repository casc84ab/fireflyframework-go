package eda

import (
	"context"
	"errors"
)

// RabbitMQConfig captures the wiring needed by a production RabbitMQ
// adapter. Same scaffolding rationale as [KafkaConfig].
type RabbitMQConfig struct {
	URL      string
	Exchange string
	Queue    string
}

// ErrRabbitMQUnavailable mirrors [ErrKafkaUnavailable] for AMQP.
var ErrRabbitMQUnavailable = errors.New("firefly/eda: rabbitmq adapter not registered (use NewRabbitMQBroker from a rabbitmq-eda module)")

// NewRabbitMQBroker is the placeholder factory invoked by the starter
// when the EDA configuration selects RabbitMQ. Until a real
// amqp091-go-backed module is registered, this returns
// ErrRabbitMQUnavailable.
func NewRabbitMQBroker(_ context.Context, _ RabbitMQConfig) (Broker, error) {
	return nil, ErrRabbitMQUnavailable
}
