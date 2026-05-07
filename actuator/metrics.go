package actuator

import "sync/atomic"

// Counter is a monotonically-increasing 64-bit counter — safe for
// concurrent use, lock-free.
type Counter struct {
	name string
	v    atomic.Uint64
}

// Inc atomically increments the counter by one.
func (c *Counter) Inc() { c.v.Add(1) }

// Add atomically increments the counter by n.
func (c *Counter) Add(n uint64) { c.v.Add(n) }

// Get returns the current value.
func (c *Counter) Get() uint64 { return c.v.Load() }

// Name returns the metric name.
func (c *Counter) Name() string { return c.name }

// Gauge is a settable signed 64-bit float gauge. Stored as
// math.Float64bits via [atomic.Uint64].
type Gauge struct {
	name string
	v    atomic.Uint64
}

// Set atomically replaces the gauge value.
func (g *Gauge) Set(value float64) { g.v.Store(float64bits(value)) }

// Get returns the current value.
func (g *Gauge) Get() float64 { return float64fromBits(g.v.Load()) }

// Name returns the metric name.
func (g *Gauge) Name() string { return g.name }
