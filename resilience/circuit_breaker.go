package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

// CircuitState enumerates the canonical states. Transitions:
//
//	Closed →(failures ≥ threshold)→ Open
//	Open   →(after open duration)→ HalfOpen
//	HalfOpen →(success)→ Closed
//	HalfOpen →(failure)→ Open
type CircuitState int

const (
	Closed CircuitState = iota
	Open
	HalfOpen
)

// String renders the state in human-readable form.
func (s CircuitState) String() string {
	switch s {
	case Closed:
		return "closed"
	case Open:
		return "open"
	case HalfOpen:
		return "half-open"
	}
	return "unknown"
}

// ErrCircuitOpen is returned by [CircuitBreaker.Execute] when the
// breaker is in the [Open] state.
var ErrCircuitOpen = errors.New("firefly/resilience: circuit open")

// CircuitConfig tunes [NewCircuitBreaker].
type CircuitConfig struct {
	// FailureThreshold is the number of consecutive failures (or
	// failures within Window) that trip the breaker.
	FailureThreshold int

	// Window is the rolling window during which failures are counted.
	// Zero means consecutive-only.
	Window time.Duration

	// OpenDuration is how long the breaker stays in [Open] before a
	// trial half-open call.
	OpenDuration time.Duration

	// Now is the clock — defaults to [time.Now].
	Now func() time.Time
}

// DefaultCircuitConfig returns a 5-failure / 30 s open / 1 s window config.
func DefaultCircuitConfig() CircuitConfig {
	return CircuitConfig{FailureThreshold: 5, Window: time.Second, OpenDuration: 30 * time.Second, Now: time.Now}
}

// CircuitBreaker is the typed state-machine breaker.
type CircuitBreaker struct {
	cfg      CircuitConfig
	mu       sync.Mutex
	state    CircuitState
	failures []time.Time
	openedAt time.Time
}

// NewCircuitBreaker returns a closed breaker.
func NewCircuitBreaker(cfg CircuitConfig) *CircuitBreaker {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.OpenDuration <= 0 {
		cfg.OpenDuration = 30 * time.Second
	}
	return &CircuitBreaker{cfg: cfg, state: Closed}
}

// State returns the current state — for inspection / metrics.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// Execute runs fn under breaker supervision. Returns ErrCircuitOpen if
// the breaker has tripped; otherwise propagates fn's return value.
func (cb *CircuitBreaker) Execute(_ context.Context, fn func() error) error {
	if !cb.allow() {
		return ErrCircuitOpen
	}
	err := fn()
	cb.record(err)
	return err
}

func (cb *CircuitBreaker) allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	now := cb.cfg.Now()
	switch cb.state {
	case Closed:
		return true
	case Open:
		if now.Sub(cb.openedAt) >= cb.cfg.OpenDuration {
			cb.state = HalfOpen
			return true
		}
		return false
	case HalfOpen:
		// Allow exactly one trial; subsequent are gated.
		return false
	}
	return false
}

func (cb *CircuitBreaker) record(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	now := cb.cfg.Now()
	if err != nil {
		if cb.state == HalfOpen {
			cb.state = Open
			cb.openedAt = now
			cb.failures = nil
			return
		}
		cb.failures = append(cb.failures, now)
		if cb.cfg.Window > 0 {
			cutoff := now.Add(-cb.cfg.Window)
			i := 0
			for ; i < len(cb.failures); i++ {
				if !cb.failures[i].Before(cutoff) {
					break
				}
			}
			cb.failures = cb.failures[i:]
		}
		if len(cb.failures) >= cb.cfg.FailureThreshold {
			cb.state = Open
			cb.openedAt = now
			cb.failures = nil
		}
		return
	}
	// Success.
	if cb.state == HalfOpen {
		cb.state = Closed
		cb.failures = nil
		return
	}
	if cb.cfg.Window == 0 {
		// Consecutive mode — any success resets.
		cb.failures = nil
	}
}
