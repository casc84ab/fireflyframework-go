package resilience

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCircuitBreakerTripsAndRecovers(t *testing.T) {
	now := time.Unix(0, 0).UTC()
	cb := NewCircuitBreaker(CircuitConfig{
		FailureThreshold: 3,
		OpenDuration:     time.Second,
		Now:              func() time.Time { return now },
	})
	fail := func() error { return errors.New("boom") }
	for i := 0; i < 3; i++ {
		_ = cb.Execute(context.Background(), fail)
	}
	if cb.State() != Open {
		t.Fatalf("state: %s", cb.State())
	}
	if err := cb.Execute(context.Background(), func() error { return nil }); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("want ErrCircuitOpen: %v", err)
	}
	// Advance past open duration → half-open trial allowed.
	now = now.Add(time.Second + time.Millisecond)
	if err := cb.Execute(context.Background(), func() error { return nil }); err != nil {
		t.Fatalf("trial: %v", err)
	}
	if cb.State() != Closed {
		t.Fatalf("state after recovery: %s", cb.State())
	}
}

func TestRateLimiterAllow(t *testing.T) {
	rl := NewRateLimiter(100, 3) // 100 tps, burst 3
	count := 0
	for i := 0; i < 5; i++ {
		if rl.Allow() {
			count++
		}
	}
	if count != 3 {
		t.Fatalf("count: %d", count)
	}
}

func TestRateLimiterWait(t *testing.T) {
	rl := NewRateLimiter(50, 1) // 50 tps, burst 1
	ctx := context.Background()
	if err := rl.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := rl.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 10*time.Millisecond {
		t.Fatal("Wait should have blocked for refill")
	}
}

func TestBulkheadCapsConcurrency(t *testing.T) {
	bh := NewBulkhead(2)
	var inflight, max int32
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = bh.Execute(context.Background(), func() error {
				cur := atomic.AddInt32(&inflight, 1)
				for {
					m := atomic.LoadInt32(&max)
					if cur <= m {
						break
					}
					if atomic.CompareAndSwapInt32(&max, m, cur) {
						break
					}
				}
				time.Sleep(20 * time.Millisecond)
				atomic.AddInt32(&inflight, -1)
				return nil
			})
		}()
	}
	wg.Wait()
	if atomic.LoadInt32(&max) > 2 {
		t.Fatalf("concurrency exceeded: %d", max)
	}
}

func TestBulkheadTryExecuteFailsWhenFull(t *testing.T) {
	bh := NewBulkhead(1)
	gate := make(chan struct{})
	go func() {
		_ = bh.Execute(context.Background(), func() error {
			<-gate
			return nil
		})
	}()
	time.Sleep(5 * time.Millisecond)
	err := bh.TryExecute(context.Background(), func() error { return nil })
	if !errors.Is(err, ErrBulkheadFull) {
		t.Fatalf("want ErrBulkheadFull: %v", err)
	}
	close(gate)
}

func TestTimeoutFires(t *testing.T) {
	to := NewTimeout(20 * time.Millisecond)
	err := to.Execute(context.Background(), func() error {
		time.Sleep(100 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("want ErrTimeout: %v", err)
	}
}

func TestChainOrder(t *testing.T) {
	var order []string
	d1 := func(ctx context.Context, fn func() error) error {
		order = append(order, "d1-pre")
		err := fn()
		order = append(order, "d1-post")
		return err
	}
	d2 := func(ctx context.Context, fn func() error) error {
		order = append(order, "d2-pre")
		err := fn()
		order = append(order, "d2-post")
		return err
	}
	c := Chain(d1, d2)
	_ = c(context.Background(), func() error { order = append(order, "fn"); return nil })
	want := []string{"d1-pre", "d2-pre", "fn", "d2-post", "d1-post"}
	if len(order) != len(want) {
		t.Fatalf("order: %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order: %v", order)
		}
	}
}
