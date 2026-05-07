package notificationssendgrid

import (
	"context"
	"errors"

	"github.com/fireflyframework/fireflyframework-go/notifications"
)

// ErrNotImplemented is returned by Send until the SaaS HTTP integration is wired.
var ErrNotImplemented = errors.New("firefly/notificationssendgrid: not yet implemented")

// Config carries the API-key wiring needed by the production adapter.
type Config struct {
	APIKey      string
	FromAddress string
	FromNumber  string
	AccountSID  string
	ProjectID   string
	ServerKey   string
}

// Channel is the placeholder [notifications.Channel] adapter.
type Channel struct{ cfg Config }

// New returns a placeholder Channel.
func New(cfg Config) *Channel { return &Channel{cfg: cfg} }

// Kind implements [notifications.Channel].
func (c *Channel) Kind() notifications.Kind { return notifications.KindEmail }

// Name implements [notifications.Channel].
func (c *Channel) Name() string { return "notificationssendgrid-stub" }

// Send implements [notifications.Channel].
func (c *Channel) Send(_ context.Context, _ notifications.Notification) error {
	return ErrNotImplemented
}

// Compile-time port assertion.
var _ notifications.Channel = (*Channel)(nil)
