# `cache`

> **Tier:** Platform · **Status:** Full · **Java original:** `firefly-common-cache` · **.NET project:** `FireflyFramework.Cache`

## Overview

`cache` is the framework's **distributed-cache abstraction**. It
exposes a single port — `Adapter` — and ships three implementations
(`Memory`, `NoOp`, `Fallback`) plus a typed wrapper (`Typed[T]`) with
`GetOrSet` memoisation. Every consumer (CQRS query cache, idempotency
middleware, custom service code) talks to the same `Adapter` regardless
of whether it's running an in-process map during local dev or — once
the Redis adapter ships in the next minor — a Redis cluster in
production.

## Why a separate module?

Standard library Go has no cache abstraction. Many projects pick a
library, scatter the API surface across the codebase, and then can't
swap backends without a rewrite. `cache.Adapter` is **the single
contract** every Firefly module agrees on — enforced at compile time
through the type system.

## Mental model

```
       ┌──────────────────────────────────────┐
       │              Adapter (port)          │
       └──────────────────────────────────────┘
            ▲                ▲             ▲
            │                │             │
   ┌────────┴────┐  ┌────────┴────┐  ┌─────┴────┐
   │   Memory    │  │   NoOp      │  │ Fallback │ ← composes 2 adapters
   │ map + sync  │  │ always miss │  │  primary │
   └─────────────┘  └─────────────┘  │  + secondary │
                                     └──────────┘
```

`Fallback` is itself an `Adapter`, so consumers stay insulated from
the failover behaviour.

## Public surface

### `Adapter`

```go
type Adapter interface {
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    Name() string
    HealthCheck(ctx context.Context) error
}

var ErrNotFound = errors.New("firefly/cache: not found")
```

### Implementations

| Type                     | Backing                | Notes                                                          |
|--------------------------|------------------------|----------------------------------------------------------------|
| `Memory`                 | `map[string]…` + RWMutex | TTL-aware (lazy eviction); copy-on-read so callers can't mutate stored bytes |
| `NoOp`                   | none                   | Drop-in for tests / disabled-cache configurations              |
| `Fallback{Primary, Secondary}` | composite              | Tries primary first; on transport error or miss, falls through to secondary; writes to both |

### Typed wrapper

```go
type Typed[T any] struct{ Adapter Adapter }

func (*Typed[T]) Get(ctx, key) (T, error)
func (*Typed[T]) Set(ctx, key, value, ttl) error
func (*Typed[T]) GetOrSet(ctx, key, ttl, loader) (T, error)
```

`GetOrSet` is the memoisation primitive — it consults the cache, calls
the loader on miss, persists, and returns the loaded value. Caching
errors do **not** mask successful loader results.

## Quick start

```go
import (
    "context"
    "time"
    "github.com/fireflyframework/fireflyframework-go/cache"
)

c := cache.NewMemory()
typed := cache.NewTyped[Order](c)

order, err := typed.GetOrSet(ctx, "order:42", time.Minute, func(ctx context.Context) (Order, error) {
    return repo.Get(ctx, "42")
})
```

For high availability, compose Redis (planned for the next minor) +
Memory:

```go
c := cache.NewFallback(redisAdapter, cache.NewMemory())
```

## Testing

```bash
cd cache
go test ./...
```

Covers TTL eviction, fallback union semantics, copy-on-read isolation,
and `GetOrSet` loader-runs-once invariant.
