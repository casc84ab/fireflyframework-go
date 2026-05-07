package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemory(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	if _, err := m.Get(ctx, "k"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := m.Set(ctx, "k", []byte("v"), 0); err != nil {
		t.Fatal(err)
	}
	v, err := m.Get(ctx, "k")
	if err != nil || string(v) != "v" {
		t.Fatalf("get: %s %v", v, err)
	}
	if err := m.Delete(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Get(ctx, "k"); !errors.Is(err, ErrNotFound) {
		t.Fatal("expected missing after delete")
	}
}

func TestMemoryTTL(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	_ = m.Set(ctx, "k", []byte("v"), time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	if _, err := m.Get(ctx, "k"); !errors.Is(err, ErrNotFound) {
		t.Fatal("ttl not honoured")
	}
}

func TestNoOp(t *testing.T) {
	var n NoOp
	ctx := context.Background()
	if err := n.Set(ctx, "k", []byte("v"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Get(ctx, "k"); !errors.Is(err, ErrNotFound) {
		t.Fatal("noop should always miss")
	}
	if n.Name() != "noop" {
		t.Fatal("name")
	}
}

func TestFallback(t *testing.T) {
	ctx := context.Background()
	primary := NewMemory()
	secondary := NewMemory()
	_ = secondary.Set(ctx, "k", []byte("from-secondary"), 0)
	f := NewFallback(primary, secondary)
	v, err := f.Get(ctx, "k")
	if err != nil || string(v) != "from-secondary" {
		t.Fatalf("fallback get: %s %v", v, err)
	}
	// Primary is now warmer if Set is propagated:
	_ = f.Set(ctx, "k2", []byte("both"), 0)
	if v, _ := primary.Get(ctx, "k2"); string(v) != "both" {
		t.Fatal("primary not written")
	}
	if v, _ := secondary.Get(ctx, "k2"); string(v) != "both" {
		t.Fatal("secondary not written")
	}
}

func TestTyped(t *testing.T) {
	ctx := context.Background()
	type user struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	c := NewTyped[user](NewMemory())
	loaded := 0
	loader := func(_ context.Context) (user, error) {
		loaded++
		return user{ID: "u1", Name: "alice"}, nil
	}
	v, err := c.GetOrSet(ctx, "u:1", time.Minute, loader)
	if err != nil || v.Name != "alice" {
		t.Fatalf("first: %v %v", v, err)
	}
	v, err = c.GetOrSet(ctx, "u:1", time.Minute, loader)
	if err != nil || v.Name != "alice" {
		t.Fatalf("second: %v %v", v, err)
	}
	if loaded != 1 {
		t.Fatalf("loader should run once, ran %d", loaded)
	}
}
