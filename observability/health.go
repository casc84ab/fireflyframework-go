package observability

import (
	"context"
	"sync"
	"time"
)

// Status enumerates the canonical Firefly health states. Wire-compatible
// with the Java HealthIndicator.Status and the .NET HealthStatus enum.
type Status string

const (
	StatusUp       Status = "UP"
	StatusDown     Status = "DOWN"
	StatusDegraded Status = "DEGRADED"
	StatusUnknown  Status = "UNKNOWN"
)

// HealthResult is the value returned by an [Indicator] check.
type HealthResult struct {
	Status   Status         `json:"status"`
	Message  string         `json:"message,omitempty"`
	Details  map[string]any `json:"details,omitempty"`
	Duration time.Duration  `json:"duration"`
	Time     time.Time      `json:"time"`
}

// Indicator is a single named health probe.
type Indicator interface {
	Name() string
	Check(ctx context.Context) HealthResult
}

// IndicatorFunc adapts a plain function to the [Indicator] interface.
type IndicatorFunc struct {
	NameValue string
	Fn        func(ctx context.Context) HealthResult
}

// Name implements [Indicator].
func (f IndicatorFunc) Name() string { return f.NameValue }

// Check implements [Indicator].
func (f IndicatorFunc) Check(ctx context.Context) HealthResult { return f.Fn(ctx) }

// Composite aggregates multiple indicators. The overall status is DOWN
// if any indicator is DOWN, else DEGRADED if any is DEGRADED, else UP.
type Composite struct {
	mu         sync.RWMutex
	indicators []Indicator
}

// NewComposite returns an empty [Composite].
func NewComposite() *Composite { return &Composite{} }

// Add registers an indicator.
func (c *Composite) Add(i Indicator) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.indicators = append(c.indicators, i)
}

// CheckAll runs every registered indicator (sequentially) and returns
// a per-indicator map plus the overall status.
func (c *Composite) CheckAll(ctx context.Context) (Status, map[string]HealthResult) {
	c.mu.RLock()
	inds := make([]Indicator, len(c.indicators))
	copy(inds, c.indicators)
	c.mu.RUnlock()

	out := make(map[string]HealthResult, len(inds))
	overall := StatusUp
	for _, ind := range inds {
		start := time.Now()
		res := ind.Check(ctx)
		res.Duration = time.Since(start)
		res.Time = start.UTC()
		out[ind.Name()] = res
		switch res.Status {
		case StatusDown:
			overall = StatusDown
		case StatusDegraded:
			if overall != StatusDown {
				overall = StatusDegraded
			}
		}
	}
	return overall, out
}
