# `eventsourcing`

> **Tier:** Platform · **Status:** Full · **Java original:** `firefly-event-sourcing-spring-boot-starter` · **.NET project:** `FireflyFramework.EventSourcing`

## Overview

`eventsourcing` provides the framework's **event-sourced aggregate**
primitives:

* `AggregateRoot` — embedded by domain aggregates; tracks uncommitted
  events and the loaded version.
* `EventStore` port — `Append` (with optimistic concurrency),
  `Load`, `LoadAfter`. Default `MemoryEventStore`.
* `SnapshotStore` port — periodic state captures to bound rehydration
  cost. Default `MemorySnapshotStore`.
* `Projection` + `ProjectionRunner` — read-side handlers with replay.

A pgx-backed `EventStore` with the canonical `firefly_events` table
schema is on the v26.06 roadmap.

## Mental model

```
            ┌────────────────────────┐
            │  AggregateRoot.Raise() │
            └────────────────────────┘
                       │
                  uncommitted []
                       │
            ┌──────────┴──────────┐
            │   EventStore.Append │  optimistic concurrency
            └──────────┬──────────┘
                       │
              ┌────────┴───────────┐
              │  ProjectionRunner   │ → read models
              └─────────────────────┘
```

## Public surface

```go
type DomainEvent struct {
    AggregateID, AggregateType string
    Version                    int64
    Type                       string
    Time                       time.Time
    Payload                    []byte
    Metadata                   map[string]any
}

type AggregateRoot struct {
    ID, Type string
    Version  int64
    // unexported uncommitted []DomainEvent
}
func (*AggregateRoot) Raise(eventType, payload)
func (*AggregateRoot) Uncommitted() []DomainEvent
func (*AggregateRoot) Clear()

type EventStore interface {
    Append(ctx, aggregateID, expectedVersion, events) error  // ErrConcurrency if mismatch
    Load(ctx, aggregateID) ([]DomainEvent, error)            // ErrAggregateNotFound on empty
    LoadAfter(ctx, aggregateID, sinceVersion) ([]DomainEvent, error)
}

type SnapshotStore interface {
    Latest(ctx, aggregateID) (*Snapshot, error)
    Save(ctx, Snapshot) error
}

type Projection interface { Name() string; Apply(ctx, DomainEvent) error }
type ProjectionRunner struct{ ... }
func NewProjectionRunner() *ProjectionRunner
func (*ProjectionRunner) Register(Projection)
func (*ProjectionRunner) Apply(ctx, DomainEvent) error
func (*ProjectionRunner) Replay(ctx, store, aggregateID) error

var ErrConcurrency       = errors.New("…concurrency conflict")
var ErrAggregateNotFound = errors.New("…aggregate not found")
```

## Quick start

```go
import (
    "context"
    "github.com/fireflyframework/fireflyframework-go/eventsourcing"
)

store := eventsourcing.NewMemoryEventStore()

a := eventsourcing.AggregateRoot{ID: "u1", Type: "User"}
a.Raise("UserCreated", []byte(`{"name":"alice"}`))
a.Raise("UserRenamed", []byte(`{"name":"bob"}`))
if err := store.Append(ctx, a.ID, 0, a.Uncommitted()); err != nil {
    // ErrConcurrency means another writer raced.
}
a.Clear()

// Rebuild a read model.
runner := eventsourcing.NewProjectionRunner()
runner.Register(myProjection)
_ = runner.Replay(ctx, store, "u1")
```

## Testing

```bash
cd eventsourcing
go test ./...
```

Covers Raise → Uncommitted → Clear lifecycle, optimistic-concurrency
rejection (stale `expectedVersion`), Load returning `ErrAggregateNotFound`,
projection replay, and snapshot soft-miss semantics.
