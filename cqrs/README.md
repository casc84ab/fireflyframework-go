# `cqrs`

> **Tier:** Platform · **Status:** Full · **Java original:** `firefly-common-cqrs` · **.NET project:** `FireflyFramework.Cqrs`

## Overview

`cqrs` provides the framework's **type-dispatched command/query bus**
with generics, plus pluggable middleware for validation, query
caching, and any custom cross-cutting concern. Service authors register
typed handlers at startup and dispatch through `Send` / `Query`; the
bus matches by `reflect.Type`.

```go
cqrs.Register[CreateUser, UserCreated](bus, func(ctx context.Context, c CreateUser) (UserCreated, error) {
    return UserCreated{ID: "u1", Name: c.Name}, nil
})

out, err := cqrs.Send[CreateUser, UserCreated](ctx, bus, CreateUser{Name: "alice"})
```

## Why generics?

The Java firefly-common-cqrs module dispatches by class; the .NET
port dispatches by type. Pre-generics Go would force casts everywhere.
With Go 1.18+ generics the bus is fully typed: handler in, handler
out, and a single dispatch path that's still safe.

## Public surface

| Symbol                                              | Purpose                                                            |
|-----------------------------------------------------|--------------------------------------------------------------------|
| `New() *Bus`                                        | Empty bus                                                          |
| `Register[C, R](bus, handler)`                      | Install handler for messages of type `C` returning `R`             |
| `Send[C, R](ctx, bus, cmd) (R, error)`              | Dispatch                                                           |
| `Query[Q, R](ctx, bus, q) (R, error)`               | Synonym for Send (readability)                                     |
| `Bus.Use(mw...)`                                    | Append middleware (run-order: first-registered = outermost)         |
| `ErrNoHandler`                                      | Sentinel for unrouted messages                                     |

### Middleware

| Symbol                              | Purpose                                                                                |
|-------------------------------------|----------------------------------------------------------------------------------------|
| `ValidationMiddleware()`            | Calls `msg.Validate() error` for messages implementing the `Validatable` interface     |
| `QueryCache.Middleware()`           | Memoises results for messages implementing `Cacheable` (`CacheTTL() time.Duration`)    |
| `QueryCache.Invalidate(prefix)`     | Removes every entry whose key starts with `<reflect.Type.String()> + "."`              |

### Optional interfaces

```go
type Validatable interface { Validate() error }
type Cacheable    interface { CacheTTL() time.Duration }
```

Implement them on your message types — the bus picks them up
automatically when the corresponding middleware is registered.

## Mental model

```
                              ┌──────────────┐
                              │  msg ↦ type   │
                              └──────────────┘
                                    │
                         registered handlers map[Type]
                                    │
   middleware chain  ────────────────┘
   (Use registered)
   ┌───┐ ┌───┐ ┌───┐
   │ V │ │ Q │ │ T │  V = ValidationMiddleware
   └───┘ └───┘ └───┘  Q = QueryCache.Middleware
                       T = your tracing/auth/etc.
```

## Quick start

```go
import (
    "context"
    "errors"
    "time"
    "github.com/fireflyframework/fireflyframework-go/cqrs"
)

type CreateUser struct{ Name string }
func (c CreateUser) Validate() error {
    if c.Name == "" { return errors.New("name required") }
    return nil
}
type UserCreated struct{ ID, Name string }

type GetUser struct{ ID string }
func (GetUser) CacheTTL() time.Duration { return time.Minute }

bus := cqrs.New()
bus.Use(cqrs.ValidationMiddleware())
qc := cqrs.NewQueryCache()
bus.Use(qc.Middleware())

cqrs.Register[CreateUser, UserCreated](bus, func(_ context.Context, c CreateUser) (UserCreated, error) {
    return UserCreated{ID: "u1", Name: c.Name}, nil
})
cqrs.Register[GetUser, UserCreated](bus, func(_ context.Context, q GetUser) (UserCreated, error) {
    return UserCreated{ID: q.ID, Name: "alice"}, nil
})

out, _ := cqrs.Send[CreateUser, UserCreated](ctx, bus, CreateUser{Name: "alice"})
view, _ := cqrs.Query[GetUser, UserCreated](ctx, bus, GetUser{ID: "u1"})

qc.Invalidate("cqrs.GetUser") // after a mutation
```

## Testing

```bash
cd cqrs
go test ./...
```

Covers happy-path dispatch, `ErrNoHandler` for unrouted messages,
validation short-circuit, query-cache hit-rate (`loader runs once`),
and prefix-keyed invalidation.
