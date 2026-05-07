package callbacksinterfaces

import (
	"context"
	"time"
)

// Target is one outbound delivery destination.
type Target struct {
	ID         string            `json:"id"`
	URL        string            `json:"url"`
	Secret     string            `json:"-"`
	EventTypes []string          `json:"eventTypes,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Active     bool              `json:"active"`
	CreatedAt  time.Time         `json:"createdAt"`
}

// CallbackEvent is a single outbound payload bound for one Target.
type CallbackEvent struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Payload       []byte            `json:"payload"`
	Headers       map[string]string `json:"headers,omitempty"`
	CorrelationID string            `json:"correlationId,omitempty"`
}

// Attempt records a single delivery attempt against a Target.
type Attempt struct {
	ID         string    `json:"id"`
	EventID    string    `json:"eventId"`
	TargetID   string    `json:"targetId"`
	Status     int       `json:"status"`
	Body       string    `json:"body,omitempty"`
	Error      string    `json:"error,omitempty"`
	Attempt    int       `json:"attempt"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
}

// Store is the persistence boundary for Targets and Attempts.
type Store interface {
	UpsertTarget(ctx context.Context, t Target) (Target, error)
	GetTarget(ctx context.Context, id string) (Target, error)
	ListTargets(ctx context.Context) ([]Target, error)
	DeleteTarget(ctx context.Context, id string) error
	RecordAttempt(ctx context.Context, a Attempt) error
	ListAttempts(ctx context.Context, eventID string) ([]Attempt, error)
}

// Dispatcher is the dispatch port — fanning a CallbackEvent out to
// every matching Target.
type Dispatcher interface {
	Dispatch(ctx context.Context, ev CallbackEvent) error
}
