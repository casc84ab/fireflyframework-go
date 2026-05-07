package notifications

import (
	"context"
	"errors"
	"testing"
)

func TestDispatcherRoutes(t *testing.T) {
	d := NewDispatcher()
	email := NewMemoryChannel(KindEmail)
	sms := NewMemoryChannel(KindSMS)
	d.Register(email)
	d.Register(sms)

	if err := d.Dispatch(context.Background(), Notification{Channel: KindEmail, To: "a@b.co", Body: "hi"}); err != nil {
		t.Fatal(err)
	}
	if err := d.Dispatch(context.Background(), Notification{Channel: KindSMS, To: "+34911", Body: "hi"}); err != nil {
		t.Fatal(err)
	}
	if len(email.Messages) != 1 || len(sms.Messages) != 1 {
		t.Fatalf("email=%d sms=%d", len(email.Messages), len(sms.Messages))
	}

	if err := d.Dispatch(context.Background(), Notification{Channel: KindPush}); !errors.Is(err, ErrNoChannel) {
		t.Fatalf("expected ErrNoChannel: %v", err)
	}
}
