package plugins

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Plugin is the lifecycle contract every Firefly plugin satisfies.
// Start runs once at application boot; Stop runs at graceful shutdown.
// Both must be idempotent.
type Plugin interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Registry holds an ordered list of plugins.
type Registry struct {
	mu      sync.RWMutex
	plugins []Plugin
	started []Plugin
}

// New returns an empty Registry.
func New() *Registry { return &Registry{} }

// Register adds p to the registry. Re-registering by name overwrites.
func (r *Registry) Register(p Plugin) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, existing := range r.plugins {
		if existing.Name() == p.Name() {
			r.plugins[i] = p
			return
		}
	}
	r.plugins = append(r.plugins, p)
}

// StartAll starts every plugin in registration order. The first error
// short-circuits and triggers Stop on the plugins that already started.
func (r *Registry) StartAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.started = nil
	for _, p := range r.plugins {
		if err := p.Start(ctx); err != nil {
			startErr := fmt.Errorf("plugin %q start: %w", p.Name(), err)
			if stopErr := r.stopStarted(ctx); stopErr != nil {
				return errors.Join(startErr, stopErr)
			}
			return startErr
		}
		r.started = append(r.started, p)
	}
	return nil
}

// StopAll stops started plugins in reverse order. Errors are joined.
func (r *Registry) StopAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stopStarted(ctx)
}

func (r *Registry) stopStarted(ctx context.Context) error {
	var errs []error
	for i := len(r.started) - 1; i >= 0; i-- {
		if err := r.started[i].Stop(ctx); err != nil {
			errs = append(errs, fmt.Errorf("plugin %q stop: %w", r.started[i].Name(), err))
		}
	}
	r.started = nil
	return errors.Join(errs...)
}

// Names returns the registered plugin names in registration order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.plugins))
	for _, p := range r.plugins {
		out = append(out, p.Name())
	}
	return out
}
