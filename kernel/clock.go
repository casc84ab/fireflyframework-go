package kernel

import (
	"sync"
	"time"
)

// Clock abstracts the wall clock so tests can substitute a fixed or
// programmable time source. Equivalent to the Java Clock and .NET IClock.
type Clock interface {
	Now() time.Time
}

// SystemClock returns the current wall-clock time via [time.Now].
type SystemClock struct{}

// Now implements [Clock].
func (SystemClock) Now() time.Time { return time.Now() }

// FixedClock always returns T. Useful for deterministic tests.
type FixedClock struct{ T time.Time }

// Now implements [Clock].
func (c FixedClock) Now() time.Time { return c.T }

// MutableClock is a thread-safe clock whose value can be advanced from
// tests. The zero value is the Unix epoch.
type MutableClock struct {
	mu sync.Mutex
	t  time.Time
}

// NewMutableClock returns a mutable clock initialised to t.
func NewMutableClock(t time.Time) *MutableClock { return &MutableClock{t: t} }

// Now returns the current value of the mutable clock.
func (c *MutableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Advance moves the clock forward by d.
func (c *MutableClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// Set overwrites the clock value to t.
func (c *MutableClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}
