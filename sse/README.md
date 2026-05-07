# `sse`

> **Tier:** Platform · **Status:** Full · **Java original:** Spring `ServerSentEvent` · **.NET project:** `Microsoft.AspNetCore.Mvc.SseExtensions`

## Overview

`sse` provides a **Server-Sent Events writer** — the lightweight
half-duplex equivalent of WebSockets, ideal for live dashboards, log
tailing, and CQRS read-side cache invalidation pushes. The
`Writer.Send(Event)` API serialises events on an internal mutex,
flushes on every send, and emits a heartbeat ping at a configurable
interval to keep proxies from dropping the connection.

```go
func liveOrders(w http.ResponseWriter, r *http.Request) {
    writer, err := sse.NewWriter(w, r, 30*time.Second)
    if err != nil { http.Error(w, err.Error(), 500); return }
    defer writer.Close()

    for ev := range orderEvents {
        _ = writer.Send(sse.Event{
            ID:    ev.ID,
            Event: "order",
            Data:  ev.AsJSON(),
        })
    }
}
```

## Wire format

The writer emits the canonical SSE syntax:

```
retry: 5000
id: evt-42
event: order
data: {"id":"o1","customer":"alice"}

```

Each `Event` ends with a blank line; `Data` containing newlines is
split into multiple `data:` lines per the spec.

## Resumption

Clients reconnect with `Last-Event-Id: <id>` to resume from the last
seen event. Use the helper:

```go
since := sse.LastEventID(r) // "" when not present
```

…to look up a starting position before pulling events to send.

## Public surface

```go
var ErrUnsupported = errors.New("…response writer does not support flushing")

type Event struct {
    ID    string
    Event string
    Data  string
    Retry int  // milliseconds
}

type Writer struct{ ... }
func NewWriter(rw http.ResponseWriter, r *http.Request, pingInterval time.Duration) (*Writer, error)
func (*Writer) Send(Event) error
func (*Writer) Close()  // idempotent; waits for the heartbeat goroutine

func LastEventID(*http.Request) string
```

`NewWriter` panics on `ResponseWriter`s that don't implement
`http.Flusher` — SSE is unusable without flushing. Pass
`pingInterval = 0` to disable heartbeats.

## Concurrency

A single `Writer` is safe for **one writer goroutine**. The
heartbeat goroutine (when enabled) shares the same mutex so its
pings interleave safely. `Close` waits for the heartbeat goroutine
to exit before returning, eliminating the post-close write race.

## Testing

```bash
cd sse
go test ./...
```

Covers single-event emission, multi-line `data:` splitting, heartbeat
emission, `Last-Event-Id` lookup, and the race-clean `Close` path.
The race detector runs in CI.
