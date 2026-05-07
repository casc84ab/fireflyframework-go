package webhooksinterfaces

import (
	"context"
	"net/http"
	"time"
)

// Inbound is a single webhook event captured at the ingestion endpoint.
type Inbound struct {
	ID         string            `json:"id"`
	Provider   string            `json:"provider"`
	EventType  string            `json:"eventType"`
	Headers    map[string]string `json:"headers"`
	Payload    []byte            `json:"payload"`
	ReceivedAt time.Time         `json:"receivedAt"`
}

// Validator vets an HTTP request before the framework persists or
// dispatches it. Common implementations: Stripe, GitHub, Twilio,
// generic HMAC.
type Validator interface {
	Provider() string
	Verify(req *http.Request, body []byte) error
}

// Processor is the per-provider downstream handler. The framework
// invokes Process on every successfully validated Inbound.
type Processor interface {
	Provider() string
	Process(ctx context.Context, ev Inbound) error
}
