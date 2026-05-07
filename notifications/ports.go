package notifications

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrNoChannel is returned by Dispatch when no channel is registered
// for the message's Channel value.
var ErrNoChannel = errors.New("firefly/notifications: no channel registered")

// Kind enumerates the canonical channels.
type Kind string

const (
	KindEmail Kind = "email"
	KindSMS   Kind = "sms"
	KindPush  Kind = "push"
)

// Notification is the channel-agnostic message envelope.
type Notification struct {
	ID        string         `json:"id"`
	Channel   Kind           `json:"channel"`
	To        string         `json:"to"`
	Subject   string         `json:"subject,omitempty"`
	Body      string         `json:"body"`
	Template  string         `json:"template,omitempty"`
	Variables map[string]any `json:"variables,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
}

// Channel is a single transport (SendGrid, Twilio, Firebase…).
type Channel interface {
	Kind() Kind
	Send(ctx context.Context, n Notification) error
	Name() string
}

// Dispatcher fans messages out to channels keyed on Kind.
type Dispatcher struct {
	mu       sync.RWMutex
	channels map[Kind]Channel
}

// NewDispatcher returns an empty Dispatcher.
func NewDispatcher() *Dispatcher { return &Dispatcher{channels: make(map[Kind]Channel)} }

// Register installs c for c.Kind(). Calling Register twice for the same
// kind overwrites the previous channel.
func (d *Dispatcher) Register(c Channel) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.channels[c.Kind()] = c
}

// Dispatch sends n via the registered channel.
func (d *Dispatcher) Dispatch(ctx context.Context, n Notification) error {
	d.mu.RLock()
	c, ok := d.channels[n.Channel]
	d.mu.RUnlock()
	if !ok {
		return ErrNoChannel
	}
	return c.Send(ctx, n)
}

// MemoryChannel is an in-process channel that records every message
// sent — used in tests.
type MemoryChannel struct {
	K        Kind
	mu       sync.Mutex
	Messages []Notification
}

// NewMemoryChannel returns a MemoryChannel for kind.
func NewMemoryChannel(kind Kind) *MemoryChannel { return &MemoryChannel{K: kind} }

// Kind implements [Channel].
func (m *MemoryChannel) Kind() Kind { return m.K }

// Send implements [Channel].
func (m *MemoryChannel) Send(_ context.Context, n Notification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Messages = append(m.Messages, n)
	return nil
}

// Name implements [Channel].
func (m *MemoryChannel) Name() string { return "memory-" + string(m.K) }
