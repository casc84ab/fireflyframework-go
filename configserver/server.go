package configserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// PropertySource is one logical source of properties (file, profile, db row).
type PropertySource struct {
	Name   string         `json:"name"`
	Source map[string]any `json:"source"`
}

// Environment is the wire-shape returned by /{application}/{profile}.
// Field names match Spring Cloud Config exactly.
type Environment struct {
	Name            string           `json:"name"`
	Profiles        []string         `json:"profiles"`
	Label           string           `json:"label"`
	Version         string           `json:"version,omitempty"`
	State           string           `json:"state,omitempty"`
	PropertySources []PropertySource `json:"propertySources"`
}

// Store is the persistence boundary the server queries.
type Store interface {
	Lookup(ctx context.Context, app, profile, label string) (Environment, error)
}

// MemoryStore is the default in-process Store. Use Put to seed values.
type MemoryStore struct {
	mu      sync.RWMutex
	entries map[string]Environment
}

// NewMemoryStore returns an empty store.
func NewMemoryStore() *MemoryStore { return &MemoryStore{entries: make(map[string]Environment)} }

// Put seeds the store with an Environment.
func (s *MemoryStore) Put(app, profile, label string, env Environment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key(app, profile, label)] = env
}

// Lookup implements [Store].
func (s *MemoryStore) Lookup(_ context.Context, app, profile, label string) (Environment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if env, ok := s.entries[key(app, profile, label)]; ok {
		return env, nil
	}
	// Empty Environment is a soft miss matching Spring Cloud Config behaviour.
	return Environment{Name: app, Profiles: []string{profile}, Label: label, PropertySources: []PropertySource{}}, nil
}

func key(app, profile, label string) string { return app + "|" + profile + "|" + label }

// Handler returns an http.Handler routing /{app}/{profile}[/{label}].
func Handler(store Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 2 {
			http.Error(w, "expect /{app}/{profile}[/{label}]", http.StatusBadRequest)
			return
		}
		app, profile := parts[0], parts[1]
		label := "main"
		if len(parts) >= 3 {
			label = parts[2]
		}
		env, err := store.Lookup(r.Context(), app, profile, label)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(env)
	})
}
