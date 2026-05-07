package notificationssendgrid

import (
	"context"
	"errors"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/notifications"
)

func TestImplementsPort(t *testing.T) {
	var _ notifications.Channel = New(Config{})
}

func TestStubReturnsSentinel(t *testing.T) {
	c := New(Config{})
	if err := c.Send(context.Background(), notifications.Notification{}); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Send: %v", err)
	}
	if c.Name() == "" {
		t.Error("Name should be non-empty")
	}
	if c.Kind() == "" {
		t.Error("Kind should be set")
	}
}
