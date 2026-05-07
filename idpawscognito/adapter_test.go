package idpawscognito

import (
	"context"
	"errors"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/idp"
)

func TestImplementsPort(t *testing.T) {
	var _ idp.Adapter = New(Config{})
}

func TestStubReturnsSentinel(t *testing.T) {
	a := New(Config{})
	ctx := context.Background()
	if _, err := a.Login(ctx, "u", "p"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Login: want ErrNotImplemented, got %v", err)
	}
	if _, err := a.Refresh(ctx, "tok"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Refresh: %v", err)
	}
	if _, err := a.Validate(ctx, "tok"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Validate: %v", err)
	}
	if _, err := a.GetUser(ctx, "u"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("GetUser: %v", err)
	}
	if _, err := a.CreateUser(ctx, idp.User{}, "p"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("CreateUser: %v", err)
	}
	if _, err := a.UpdateUser(ctx, idp.User{}); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("UpdateUser: %v", err)
	}
	if err := a.DeleteUser(ctx, "u"); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("DeleteUser: %v", err)
	}
	if a.Name() == "" {
		t.Error("Name should be non-empty")
	}
}
