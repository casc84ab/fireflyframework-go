package actuator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/fireflyframework/fireflyframework-go/kernel"
	"github.com/fireflyframework/fireflyframework-go/observability"
)

// Config tunes [Mount].
type Config struct {
	// AppName is reflected on /info.
	AppName string

	// AppVersion is reflected on /info; defaults to kernel.Version.
	AppVersion string

	// Health composite is checked on /health.
	Health *observability.Composite

	// InfoContributors enrich /info with arbitrary structured data.
	InfoContributors []func() map[string]any

	// EnvAllowKeys is the prefix list of env var names whose values are
	// returned by /env (everything else is redacted to "***"). Defaults
	// to FIREFLY_*, GO_VERSION (read-only diagnostics).
	EnvAllowPrefixes []string

	// MetricRegistry is consulted by /metrics; nil means an empty registry.
	MetricRegistry *Registry
}

// Mount returns an http.Handler exposing /actuator/* under the given
// config. Mount it on the same router used for the application's
// public traffic, or — preferred — bind it to a dedicated admin port.
func Mount(cfg Config) http.Handler {
	if cfg.AppVersion == "" {
		cfg.AppVersion = kernel.Version
	}
	if cfg.Health == nil {
		cfg.Health = observability.NewComposite()
	}
	if cfg.MetricRegistry == nil {
		cfg.MetricRegistry = NewRegistry()
	}
	allow := append([]string(nil), cfg.EnvAllowPrefixes...)
	if len(allow) == 0 {
		allow = []string{"FIREFLY_"}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /actuator/health", healthHandler(cfg.Health))
	mux.HandleFunc("GET /actuator/info", infoHandler(cfg))
	mux.HandleFunc("GET /actuator/metrics", cfg.MetricRegistry.handler())
	mux.HandleFunc("GET /actuator/env", envHandler(allow))
	mux.HandleFunc("GET /actuator/goroutines", goroutineHandler())
	mux.HandleFunc("GET /actuator/version", versionHandler(cfg))
	return mux
}

func healthHandler(h *observability.Composite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		overall, results := h.CheckAll(r.Context())
		out := map[string]any{
			"status":  overall,
			"details": results,
		}
		w.Header().Set("Content-Type", "application/json")
		if overall == observability.StatusDown {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		_ = json.NewEncoder(w).Encode(out)
	}
}

func infoHandler(cfg Config) http.HandlerFunc {
	build, _ := debug.ReadBuildInfo()
	return func(w http.ResponseWriter, _ *http.Request) {
		info := map[string]any{
			"app": map[string]any{
				"name":    cfg.AppName,
				"version": cfg.AppVersion,
			},
			"runtime": map[string]any{
				"goVersion": runtime.Version(),
				"goos":      runtime.GOOS,
				"goarch":    runtime.GOARCH,
				"numCPU":    runtime.NumCPU(),
			},
		}
		if build != nil {
			info["build"] = map[string]any{
				"main":  build.Main.Path,
				"goMod": build.Main.Version,
			}
		}
		for _, fn := range cfg.InfoContributors {
			for k, v := range fn() {
				info[k] = v
			}
		}
		writeJSON(w, http.StatusOK, info)
	}
}

func envHandler(allowPrefixes []string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		out := make(map[string]string)
		for _, kv := range os.Environ() {
			if i := strings.IndexByte(kv, '='); i > 0 {
				k, v := kv[:i], kv[i+1:]
				out[k] = redact(k, v, allowPrefixes)
			}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func redact(key, value string, allowPrefixes []string) string {
	upper := strings.ToUpper(key)
	for _, p := range allowPrefixes {
		if strings.HasPrefix(upper, strings.ToUpper(p)) {
			return value
		}
	}
	return "***"
}

func goroutineHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("dump") == "true" {
			buf := make([]byte, 1<<16)
			n := runtime.Stack(buf, true)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(buf[:n])
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"count": runtime.NumGoroutine()})
	}
}

func versionHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"firefly":    kernel.Version,
			"app":        cfg.AppName,
			"appVersion": cfg.AppVersion,
			"go":         runtime.Version(),
			"buildTime":  time.Now().UTC().Format(time.RFC3339),
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ----- Metric registry -----

// Registry is the actuator's metric store. Counters and gauges are
// exposed in Prometheus exposition format on /actuator/metrics.
type Registry struct {
	mu       sync.RWMutex
	counters map[string]*Counter
	gauges   map[string]*Gauge
}

// NewRegistry returns an empty Registry.
func NewRegistry() *Registry {
	return &Registry{counters: map[string]*Counter{}, gauges: map[string]*Gauge{}}
}

// Counter returns or creates a monotonically-increasing counter named name.
func (r *Registry) Counter(name string) *Counter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.counters[name]; ok {
		return c
	}
	c := &Counter{name: name}
	r.counters[name] = c
	return c
}

// Gauge returns or creates a settable gauge named name.
func (r *Registry) Gauge(name string) *Gauge {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g, ok := r.gauges[name]; ok {
		return g
	}
	g := &Gauge{name: name}
	r.gauges[name] = g
	return g
}

func (r *Registry) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		r.mu.RLock()
		defer r.mu.RUnlock()

		// Sort for stable output.
		ckeys := make([]string, 0, len(r.counters))
		for k := range r.counters {
			ckeys = append(ckeys, k)
		}
		sort.Strings(ckeys)
		gkeys := make([]string, 0, len(r.gauges))
		for k := range r.gauges {
			gkeys = append(gkeys, k)
		}
		sort.Strings(gkeys)

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		for _, k := range ckeys {
			c := r.counters[k]
			// Ignore the unlikely write error — the client has hung up
			// and there's nothing useful to surface from inside a handler.
			_, _ = fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", k, k, c.Get())
		}
		for _, k := range gkeys {
			g := r.gauges[k]
			_, _ = fmt.Fprintf(w, "# TYPE %s gauge\n%s %f\n", k, k, g.Get())
		}
	}
}
