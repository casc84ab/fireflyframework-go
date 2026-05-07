# `actuator`

> **Tier:** Platform · **Status:** Full · **Java original:** `spring-boot-starter-actuator` · **.NET project:** `Microsoft.AspNetCore.Diagnostics.HealthChecks`

## Overview

`actuator` exposes the framework's canonical **management endpoints**:

| Endpoint                          | What it returns                                                                  |
|-----------------------------------|----------------------------------------------------------------------------------|
| `GET /actuator/health`            | Per-indicator + overall status; 200 UP/DEGRADED, 503 DOWN                        |
| `GET /actuator/info`              | Build info + app metadata + InfoContributors                                     |
| `GET /actuator/metrics`           | Prometheus exposition format from the `Registry` Counter / Gauge primitives     |
| `GET /actuator/env`               | Redacted environment view (FIREFLY_* visible by default; everything else `***`)  |
| `GET /actuator/goroutines`        | `{"count": N}`; `?dump=true` returns the full `runtime.Stack` trace               |
| `GET /actuator/version`           | `{"firefly":"26.05.01","app":"orders","appVersion":"…","go":"…"}`                |

Bind these on a separate admin port (e.g. `:8081`) so they never leak
onto the public network.

## Why a separate module?

Spring Boot's `actuator` is the canonical management surface every
operator expects — health probes for Kubernetes, metrics for
Prometheus, info for service catalogues. ASP.NET ships piecemeal
equivalents. Without a unified `actuator`, every Firefly service ends
up handcrafting its own `/healthz` with subtly different shapes.

## Public surface

```go
type Config struct {
    AppName          string
    AppVersion       string                          // defaults to kernel.Version
    Health           *observability.Composite        // defaults to empty
    InfoContributors []func() map[string]any         // merged into /info
    EnvAllowPrefixes []string                        // defaults to ["FIREFLY_"]
    MetricRegistry   *Registry                       // defaults to empty
}
func Mount(cfg Config) http.Handler

type Registry struct { ... }
func NewRegistry() *Registry
func (*Registry) Counter(name) *Counter
func (*Registry) Gauge(name)   *Gauge

type Counter struct { ... }
func (*Counter) Inc()              // +1, lock-free
func (*Counter) Add(n uint64)
func (*Counter) Get() uint64

type Gauge struct { ... }
func (*Gauge) Set(value float64)
func (*Gauge) Get() float64
```

`Counter` and `Gauge` use `atomic.Uint64` internally so
high-cardinality services never contend on metric writes.

## Quick start

```go
import (
    "context"
    "net/http"
    "github.com/fireflyframework/fireflyframework-go/actuator"
    "github.com/fireflyframework/fireflyframework-go/observability"
)

health := observability.NewComposite()
health.Add(observability.IndicatorFunc{NameValue: "db", Fn: func(ctx context.Context) observability.HealthResult {
    return observability.HealthResult{Status: observability.StatusUp}
}})

reg := actuator.NewRegistry()
reg.Counter("orders_placed_total").Inc()
reg.Gauge("queue_depth").Set(42.5)

mux := http.NewServeMux()
mux.Handle("/actuator/", actuator.Mount(actuator.Config{
    AppName:        "orders",
    Health:         health,
    MetricRegistry: reg,
    InfoContributors: []func() map[string]any{
        func() map[string]any { return map[string]any{"git": map[string]any{"sha": "abc"}} },
    },
}))
```

`startercore.Core.ActuatorHandler(...)` returns a pre-wired actuator
handler bound to the core's `Health` composite and metrics registry.

## Prometheus output sample

```
# TYPE orders_placed_total counter
orders_placed_total 3
# TYPE queue_depth gauge
queue_depth 42.5
```

## Testing

```bash
cd actuator
go test ./...
```

Covers UP / DEGRADED / DOWN status mapping (200 vs 503), info
contributor merging, env-prefix redaction, metrics formatting, the
goroutine count + dump variants, and the version payload.
