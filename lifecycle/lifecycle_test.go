package lifecycle

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRunInvokesStartAndStopInOrder(t *testing.T) {
	var order []string
	a := New("svc").WithLogger(silentLogger()).WithDrainTimeout(time.Second)
	a.OnStart(func(_ context.Context) error { order = append(order, "start1"); return nil })
	a.OnStart(func(_ context.Context) error { order = append(order, "start2"); return nil })
	a.OnStop(func(_ context.Context) error { order = append(order, "stop1"); return nil })
	a.OnStop(func(_ context.Context) error { order = append(order, "stop2"); return nil })

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	if err := a.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run: %v", err)
	}
	want := []string{"start1", "start2", "stop2", "stop1"}
	if len(order) != len(want) {
		t.Fatalf("order: %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order[%d]: got %s want %s — %v", i, order[i], want[i], order)
		}
	}
}

func TestStartHookFailureRunsStops(t *testing.T) {
	var stopped bool
	a := New("svc").WithLogger(silentLogger()).WithDrainTimeout(time.Second)
	a.OnStart(func(_ context.Context) error { return errors.New("boom") })
	a.OnStop(func(_ context.Context) error { stopped = true; return nil })

	err := a.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if !stopped {
		t.Fatal("stop hook should run when start fails")
	}
}

func TestHTTPServerStartsAndDrains(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/x", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	a := New("svc").WithLogger(silentLogger()).WithDrainTimeout(time.Second)
	a.OnHTTP("127.0.0.1:0", mux) // port 0 = ephemeral

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()

	// Give the server a moment to fail-fast or stabilise.
	time.Sleep(20 * time.Millisecond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("run: %v", err)
	}
}

func TestStopHookErrorsJoined(t *testing.T) {
	var calls int32
	a := New("svc").WithLogger(silentLogger()).WithDrainTimeout(time.Second)
	a.OnStop(func(_ context.Context) error { atomic.AddInt32(&calls, 1); return errors.New("a") })
	a.OnStop(func(_ context.Context) error { atomic.AddInt32(&calls, 1); return errors.New("b") })

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	err := a.Run(ctx)
	if err == nil {
		t.Fatal("expected joined error")
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("calls: %d", calls)
	}
}
