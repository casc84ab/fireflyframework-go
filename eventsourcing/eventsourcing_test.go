package eventsourcing

import (
	"context"
	"errors"
	"testing"
)

func TestAggregateRaise(t *testing.T) {
	a := AggregateRoot{ID: "u1", Type: "User"}
	a.Raise("UserCreated", []byte(`{"name":"a"}`))
	a.Raise("UserRenamed", []byte(`{"name":"b"}`))
	if a.Version != 2 {
		t.Fatalf("version: %d", a.Version)
	}
	if len(a.Uncommitted()) != 2 {
		t.Fatalf("uncommitted: %d", len(a.Uncommitted()))
	}
	a.Clear()
	if len(a.Uncommitted()) != 0 {
		t.Fatal("clear")
	}
}

func TestEventStoreOptimisticConcurrency(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryEventStore()

	a := AggregateRoot{ID: "u1", Type: "User"}
	a.Raise("UserCreated", []byte(`{}`))
	if err := s.Append(ctx, a.ID, 0, a.Uncommitted()); err != nil {
		t.Fatal(err)
	}
	a.Clear()

	// Stale write — expected version 0 but head is now 1.
	a.Raise("UserRenamed", []byte(`{}`))
	if err := s.Append(ctx, a.ID, 0, a.Uncommitted()); !errors.Is(err, ErrConcurrency) {
		t.Fatalf("expected ErrConcurrency: %v", err)
	}

	// Correct write at head=1.
	if err := s.Append(ctx, a.ID, 1, a.Uncommitted()); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.Load(ctx, a.ID)
	if err != nil || len(loaded) != 2 {
		t.Fatalf("load: %v %d", err, len(loaded))
	}
}

func TestProjectionRunnerReplay(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryEventStore()
	a := AggregateRoot{ID: "u1", Type: "User"}
	a.Raise("UserCreated", []byte(`{}`))
	a.Raise("UserRenamed", []byte(`{}`))
	_ = s.Append(ctx, a.ID, 0, a.Uncommitted())

	count := 0
	r := NewProjectionRunner()
	r.Register(projFunc{name: "count", fn: func(ctx context.Context, ev DomainEvent) error { count++; return nil }})
	if err := r.Replay(ctx, s, a.ID); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count: %d", count)
	}
}

type projFunc struct {
	name string
	fn   func(context.Context, DomainEvent) error
}

func (p projFunc) Name() string                                    { return p.name }
func (p projFunc) Apply(ctx context.Context, ev DomainEvent) error { return p.fn(ctx, ev) }

func TestSnapshotStore(t *testing.T) {
	ctx := context.Background()
	s := NewMemorySnapshotStore()
	if v, err := s.Latest(ctx, "u1"); err != nil || v != nil {
		t.Fatalf("empty: %v %v", v, err)
	}
	_ = s.Save(ctx, Snapshot{AggregateID: "u1", Version: 5, Payload: []byte("x")})
	v, err := s.Latest(ctx, "u1")
	if err != nil || v == nil || v.Version != 5 {
		t.Fatalf("latest: %v %v", v, err)
	}
}
