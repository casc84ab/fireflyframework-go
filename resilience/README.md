# `resilience`

> **Tier:** Platform · **Status:** Full · **Java original:** Resilience4j · **.NET project:** Polly v8

## Overview

`resilience` provides **Resilience4j-equivalent decorators** that
compose around any Go function:

| Primitive        | Failure mode it shields against              | Sentinel                   |
|------------------|----------------------------------------------|----------------------------|
| `CircuitBreaker` | Cascading failure of a slow / failing dep    | `ErrCircuitOpen`           |
| `RateLimiter`    | Outbound rate cap (token bucket)             | `ErrRateLimited`           |
| `Bulkhead`       | Resource exhaustion via runaway concurrency  | `ErrBulkheadFull` (or block) |
| `Timeout`        | Stuck calls                                  | `ErrTimeout`               |

`Chain(decorators...)` composes them into a single guarded call.

## Mental model — the canonical guarded call

```
                 Chain(timeout, breaker, bulkhead).Execute(ctx, call)

                      ┌────────────┐
                      │  Timeout   │  per-call deadline
                      └────────────┘
                            │
                            ▼
                      ┌────────────┐
                      │ Breaker    │  short-circuit when downstream is sick
                      └────────────┘
                            │
                            ▼
                      ┌────────────┐
                      │ Bulkhead   │  cap concurrent in-flight calls
                      └────────────┘
                            │
                            ▼
                          call
```

## CircuitBreaker

```go
cb := resilience.NewCircuitBreaker(resilience.CircuitConfig{
    FailureThreshold: 5,
    Window:           time.Second,
    OpenDuration:     30 * time.Second,
})

err := cb.Execute(ctx, func() error { return remote.Charge(ctx, amt) })
// errors.Is(err, resilience.ErrCircuitOpen) when the breaker is open
```

State machine:
```
Closed → (failures ≥ threshold) → Open
Open   → (after OpenDuration)   → HalfOpen
HalfOpen → success → Closed
HalfOpen → failure → Open
```

## RateLimiter

Token-bucket — `Burst` tokens accumulate at `Rate` per second.

```go
rl := resilience.NewRateLimiter(100, 200)  // 100 rps, burst 200
if err := rl.Execute(ctx, call); errors.Is(err, resilience.ErrRateLimited) {
    // back-pressure
}
// or block:
if err := rl.Wait(ctx); err == nil { /* call */ }
```

## Bulkhead

Semaphore-based concurrency cap.

```go
bh := resilience.NewBulkhead(20)
err := bh.Execute(ctx, call)        // blocks until slot frees
err  = bh.TryExecute(ctx, call)     // non-blocking; ErrBulkheadFull if full
```

## Timeout

Per-call deadline — fn runs in its own goroutine so a stuck call
never starves the caller.

```go
to := resilience.NewTimeout(2 * time.Second)
err := to.Execute(ctx, slowCall)
// errors.Is(err, resilience.ErrTimeout) on budget exceeded
```

## Chain

```go
guarded := resilience.Chain(
    resilience.AsDecorator(resilience.NewTimeout(2 * time.Second)),
    resilience.AsDecorator(cb),
    resilience.AsDecorator(bh),
)
err := guarded(ctx, func() error { return remote.Charge(ctx, amt) })
```

`Chain` runs decorators left-to-right (leftmost = outermost).

## Public surface

```go
type CircuitState int  // Closed | Open | HalfOpen
type CircuitConfig struct {
    FailureThreshold int
    Window           time.Duration  // 0 = consecutive-only
    OpenDuration     time.Duration
    Now              func() time.Time
}
func DefaultCircuitConfig() CircuitConfig
func NewCircuitBreaker(CircuitConfig) *CircuitBreaker
func (*CircuitBreaker) Execute(ctx, func() error) error
func (*CircuitBreaker) State() CircuitState

func NewRateLimiter(rate float64, burst int) *RateLimiter
func (*RateLimiter) Allow() bool
func (*RateLimiter) Execute(ctx, func() error) error
func (*RateLimiter) Wait(ctx) error

func NewBulkhead(maxConcurrent int) *Bulkhead
func (*Bulkhead) Execute(ctx, func() error) error
func (*Bulkhead) TryExecute(ctx, func() error) error

func NewTimeout(budget time.Duration) *Timeout
func (*Timeout) Execute(ctx, func() error) error

type Decorator func(ctx, func() error) error
func Chain(...Decorator) Decorator
func AsDecorator(d interface{ Execute(ctx, func() error) error }) Decorator
```

## Testing

```bash
cd resilience
go test ./...
```

Covers breaker trip + half-open trial + recovery, rate-limiter
allow + wait semantics, bulkhead concurrent cap (with race detector),
timeout cancellation, and chain ordering (verifies leftmost runs
outermost).
