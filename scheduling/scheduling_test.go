package scheduling

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseCron(t *testing.T) {
	c, err := ParseCron("0 9 * * 1-5")
	if err != nil {
		t.Fatal(err)
	}
	if c.Minute[0] != 0 || c.Hour[0] != 9 {
		t.Fatalf("parsed: %+v", c)
	}
	// Monday 09:00.
	from := time.Date(2026, 5, 4, 8, 30, 0, 0, time.UTC) // Monday
	next := c.Next(from)
	if next.Hour() != 9 || next.Minute() != 0 {
		t.Fatalf("next: %v", next)
	}
}

func TestCronStepAndRange(t *testing.T) {
	c, err := ParseCron("*/15 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Minute) != 4 {
		t.Fatalf("minutes: %v", c.Minute)
	}
}

func TestCronInvalid(t *testing.T) {
	if _, err := ParseCron("60 * * * *"); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := ParseCron("a b c d e"); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestSchedulerFixedRate(t *testing.T) {
	s := New()
	var hits int32
	s.FixedRate("ping", 30*time.Millisecond, func(_ context.Context) error {
		atomic.AddInt32(&hits, 1)
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_ = s.Start(ctx)
	if atomic.LoadInt32(&hits) < 2 {
		t.Fatalf("hits: %d", hits)
	}
}

func TestSchedulerFixedDelay(t *testing.T) {
	s := New()
	var hits int32
	s.FixedDelay("slow", 10*time.Millisecond, func(_ context.Context) error {
		atomic.AddInt32(&hits, 1)
		time.Sleep(15 * time.Millisecond)
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	_ = s.Start(ctx)
	if h := atomic.LoadInt32(&hits); h < 2 || h > 5 {
		t.Fatalf("hits: %d (expected 2-5)", h)
	}
}

func TestSchedulerPanicRecovers(t *testing.T) {
	s := New()
	var hits int32
	s.FixedRate("boom", 10*time.Millisecond, func(_ context.Context) error {
		n := atomic.AddInt32(&hits, 1)
		if n == 1 {
			panic("oops")
		}
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	_ = s.Start(ctx)
	if atomic.LoadInt32(&hits) < 2 {
		t.Fatalf("hits: %d", hits)
	}
}
