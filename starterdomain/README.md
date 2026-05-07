# `starterdomain`

> **Tier:** Starter · **Status:** Full · **Java original:** `firefly-starter-domain` · **.NET project:** `FireflyFramework.Starter.Domain`

## Overview

`starterdomain` composes [`startercore`](../startercore/) with the
in-memory event-sourcing stores from
[`eventsourcing`](../eventsourcing/):

* `Events` — `eventsourcing.EventStore` (default `MemoryEventStore`).
* `Snapshots` — `eventsourcing.SnapshotStore` (default
  `MemorySnapshotStore`).
* `Projections` — `eventsourcing.ProjectionRunner`.

The canonical wiring for domain-tier services that source aggregates
from events. A pgx-backed `EventStore` is on the v26.06 roadmap; until
then, services that need persistent event storage register their own
implementation by overriding `domain.Events` after `New(...)`.

```go
type Domain struct {
    *startercore.Core
    Events      eventsourcing.EventStore
    Snapshots   eventsourcing.SnapshotStore
    Projections *eventsourcing.ProjectionRunner
}

func New(cfg startercore.Config) *Domain
```

`StarterName` defaults to `"starter-domain"`.

## Quick start

```go
import (
    "github.com/fireflyframework/fireflyframework-go/eventsourcing"
    "github.com/fireflyframework/fireflyframework-go/starterdomain"
    "github.com/fireflyframework/fireflyframework-go/startercore"
)

d := starterdomain.New(startercore.Config{AppName: "billing"})

d.Projections.Register(billingProjection{})

a := eventsourcing.AggregateRoot{ID: "i1", Type: "Invoice"}
a.Raise("InvoiceCreated", []byte(`{"amount":100}`))
_ = d.Events.Append(ctx, a.ID, 0, a.Uncommitted())
_ = d.Projections.Replay(ctx, d.Events, a.ID)
```

## Testing

```bash
cd starterdomain
go test ./...
```

Covers the wired event-sourcing stores being non-nil, and a round-trip
event Append → Replay through the wired projection runner.
