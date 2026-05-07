package resilience

import "context"

// Decorator is a Resilience4j-style call wrapper: each Decorator wraps
// the inner function, optionally short-circuiting before fn runs.
type Decorator func(ctx context.Context, fn func() error) error

// Chain composes decorators left-to-right (the leftmost runs outermost).
//
//	Chain(timeout, breaker, bulkhead).Execute(ctx, call)
//	  = timeout(breaker(bulkhead(call)))
func Chain(decorators ...Decorator) Decorator {
	return func(ctx context.Context, fn func() error) error {
		next := fn
		for i := len(decorators) - 1; i >= 0; i-- {
			d := decorators[i]
			step := next
			next = func() error { return d(ctx, step) }
		}
		return next()
	}
}

// AsDecorator converts a *CircuitBreaker / *RateLimiter / *Bulkhead /
// *Timeout into a [Decorator] suitable for [Chain].
func AsDecorator(d interface {
	Execute(ctx context.Context, fn func() error) error
}) Decorator {
	return d.Execute
}
