package ecmesignatureadobesign

import (
	"context"
	"errors"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/ecm"
)

func TestImplementsPort(t *testing.T) {
	var _ ecm.ESignatureProvider = New(Config{})
}

func TestStubReturnsSentinel(t *testing.T) {
	p := New(Config{})
	ctx := context.Background()
	if _, err := p.Create(ctx, ecm.SignatureRequest{}); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Create: %v", err)
	}
	if _, err := p.Status(ctx, "id"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Status: %v", err)
	}
	if err := p.Cancel(ctx, "id"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Cancel: %v", err)
	}
	if p.Name() == "" {
		t.Error("Name should be non-empty")
	}
}
