package sse

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ErrUnsupported is returned by [NewWriter] when the underlying
// ResponseWriter doesn't support flushing — SSE requires real-time
// flushes, otherwise events buffer indefinitely.
var ErrUnsupported = errors.New("firefly/sse: response writer does not support flushing")

// Event is one Server-Sent Event.
type Event struct {
	ID    string // optional; clients reconnect with Last-Event-Id when set
	Event string // optional event name (defaults to "message")
	Data  string // payload — may contain newlines (the writer escapes them)
	Retry int    // optional millisecond reconnect hint
}

// Writer is a single-connection SSE sink. Safe for one writer goroutine.
// All writes serialise on an internal mutex; the heartbeat goroutine
// (when enabled) shares the same mutex so its pings interleave safely.
type Writer struct {
	rw      http.ResponseWriter
	flusher http.Flusher
	mu      sync.Mutex
	pinger  *time.Ticker
	done    chan struct{}
	closeFn sync.Once
	wg      sync.WaitGroup
	closed  bool
}

// NewWriter prepares the response and returns a Writer. The Writer
// closes automatically when the underlying request context is cancelled.
//
// Optional pingInterval > 0 enables a heartbeat comment line every
// interval — most proxies drop idle SSE streams after 30-60 s.
func NewWriter(rw http.ResponseWriter, r *http.Request, pingInterval time.Duration) (*Writer, error) {
	flusher, ok := rw.(http.Flusher)
	if !ok {
		return nil, ErrUnsupported
	}
	rw.Header().Set("Content-Type", "text/event-stream")
	rw.Header().Set("Cache-Control", "no-cache")
	rw.Header().Set("Connection", "keep-alive")
	rw.Header().Set("X-Accel-Buffering", "no") // disable nginx buffering
	rw.WriteHeader(http.StatusOK)
	flusher.Flush()

	w := &Writer{rw: rw, flusher: flusher, done: make(chan struct{})}
	if pingInterval > 0 {
		w.pinger = time.NewTicker(pingInterval)
		w.wg.Add(1)
		go w.pingLoop(r)
	}
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		select {
		case <-r.Context().Done():
		case <-w.done:
		}
	}()
	return w, nil
}

func (w *Writer) pingLoop(r *http.Request) {
	defer w.wg.Done()
	for {
		select {
		case <-w.done:
			return
		case <-r.Context().Done():
			return
		case <-w.pinger.C:
			w.mu.Lock()
			if w.closed {
				w.mu.Unlock()
				return
			}
			_, _ = fmt.Fprintf(w.rw, ": ping %d\n\n", time.Now().Unix())
			w.flusher.Flush()
			w.mu.Unlock()
		}
	}
}

// LastEventID returns the value of the Last-Event-Id header, used for
// resumption. Empty when not present.
func LastEventID(r *http.Request) string { return r.Header.Get("Last-Event-Id") }

// Send writes the event to the wire and flushes. Safe to call after
// [Close] (returns nil silently).
func (w *Writer) Send(ev Event) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	if ev.Retry > 0 {
		if _, err := fmt.Fprintf(w.rw, "retry: %d\n", ev.Retry); err != nil {
			return err
		}
	}
	if ev.ID != "" {
		if _, err := fmt.Fprintf(w.rw, "id: %s\n", ev.ID); err != nil {
			return err
		}
	}
	if ev.Event != "" {
		if _, err := fmt.Fprintf(w.rw, "event: %s\n", ev.Event); err != nil {
			return err
		}
	}
	for _, line := range strings.Split(ev.Data, "\n") {
		if _, err := fmt.Fprintf(w.rw, "data: %s\n", line); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w.rw, "\n"); err != nil {
		return err
	}
	w.flusher.Flush()
	return nil
}

// Close stops the heartbeat ticker (if any) and waits for the auxiliary
// goroutines to exit before returning. Safe to call multiple times.
func (w *Writer) Close() {
	w.closeFn.Do(func() {
		w.mu.Lock()
		w.closed = true
		w.mu.Unlock()
		close(w.done)
		if w.pinger != nil {
			w.pinger.Stop()
		}
	})
	w.wg.Wait()
}
