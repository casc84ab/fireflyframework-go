package cqrs

import (
	"context"
	"errors"
	"testing"
	"time"
)

type CreateUser struct {
	Name string
}

func (c CreateUser) Validate() error {
	if c.Name == "" {
		return errors.New("name required")
	}
	return nil
}

type UserCreated struct {
	ID   string
	Name string
}

type GetUser struct {
	ID string
}

func (g GetUser) CacheTTL() time.Duration { return time.Minute }

func TestCommandRoundTrip(t *testing.T) {
	b := New()
	Register[CreateUser, UserCreated](b, func(ctx context.Context, c CreateUser) (UserCreated, error) {
		return UserCreated{ID: "u1", Name: c.Name}, nil
	})
	out, err := Send[CreateUser, UserCreated](context.Background(), b, CreateUser{Name: "alice"})
	if err != nil || out.Name != "alice" {
		t.Fatalf("got %+v %v", out, err)
	}
}

func TestNoHandler(t *testing.T) {
	b := New()
	_, err := Send[CreateUser, UserCreated](context.Background(), b, CreateUser{Name: "x"})
	if !errors.Is(err, ErrNoHandler) {
		t.Fatalf("expected ErrNoHandler, got %v", err)
	}
}

func TestValidationMiddleware(t *testing.T) {
	b := New()
	b.Use(ValidationMiddleware())
	Register[CreateUser, UserCreated](b, func(ctx context.Context, c CreateUser) (UserCreated, error) {
		return UserCreated{Name: c.Name}, nil
	})
	if _, err := Send[CreateUser, UserCreated](context.Background(), b, CreateUser{Name: ""}); err == nil {
		t.Fatal("expected validation failure")
	}
	if _, err := Send[CreateUser, UserCreated](context.Background(), b, CreateUser{Name: "a"}); err != nil {
		t.Fatal(err)
	}
}

func TestQueryCache(t *testing.T) {
	b := New()
	cache := NewQueryCache()
	b.Use(cache.Middleware())
	calls := 0
	Register[GetUser, UserCreated](b, func(ctx context.Context, q GetUser) (UserCreated, error) {
		calls++
		return UserCreated{ID: q.ID, Name: "alice"}, nil
	})
	for i := 0; i < 3; i++ {
		v, err := Query[GetUser, UserCreated](context.Background(), b, GetUser{ID: "u1"})
		if err != nil || v.Name != "alice" {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("handler should run once, ran %d", calls)
	}

	cache.Invalidate("cqrs.GetUser")
	if _, err := Query[GetUser, UserCreated](context.Background(), b, GetUser{ID: "u1"}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("after invalidate handler should run again, ran %d", calls)
	}
}
