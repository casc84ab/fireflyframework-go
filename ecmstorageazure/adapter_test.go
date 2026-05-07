package ecmstorageazure

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/ecm"
)

func TestImplementsPort(t *testing.T) {
	var _ ecm.ContentStore = New(Config{})
}

func TestStubReturnsSentinel(t *testing.T) {
	s := New(Config{})
	ctx := context.Background()
	if _, err := s.Put(ctx, "k", bytes.NewReader([]byte("x"))); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Put: %v", err)
	}
	if _, err := s.Get(ctx, "k"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Get: %v", err)
	}
	if err := s.Delete(ctx, "k"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Delete: %v", err)
	}
	if s.Name() == "" {
		t.Error("Name should be non-empty")
	}
}
