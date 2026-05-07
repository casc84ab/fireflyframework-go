package startercore

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/fireflyframework/fireflyframework-go/actuator"
	"github.com/fireflyframework/fireflyframework-go/cache"
	"github.com/fireflyframework/fireflyframework-go/cqrs"
	"github.com/fireflyframework/fireflyframework-go/eda"
	"github.com/fireflyframework/fireflyframework-go/lifecycle"
	"github.com/fireflyframework/fireflyframework-go/observability"
	"github.com/fireflyframework/fireflyframework-go/scheduling"
	"github.com/fireflyframework/fireflyframework-go/web"
)

// Config tunes [New]. All fields are optional; unset values fall back
// to the canonical defaults documented in CONFIGURATION.md.
type Config struct {
	AppName     string
	AppVersion  string
	StarterName string
	Logger      *slog.Logger
	Cache       cache.Adapter
	Bus         *cqrs.Bus
	Broker      eda.Broker
	Health      *observability.Composite
	Idempotency *web.IdempotencyConfig
	Metrics     *actuator.Registry
	Scheduler   *scheduling.Scheduler
}

// Core is the bag of wired components a service receives from [New].
type Core struct {
	AppName     string
	AppVersion  string
	StarterName string
	Logger      *slog.Logger
	Cache       cache.Adapter
	Bus         *cqrs.Bus
	Broker      eda.Broker
	Health      *observability.Composite
	Idempotency web.IdempotencyConfig
	Metrics     *actuator.Registry
	Scheduler   *scheduling.Scheduler
}

// New wires the core infrastructure with the given config.
func New(cfg Config) *Core {
	if cfg.AppName == "" {
		cfg.AppName = "firefly-app"
	}
	if cfg.StarterName == "" {
		cfg.StarterName = "starter-core"
	}
	if cfg.Logger == nil {
		cfg.Logger = observability.NewLogger(observability.LogConfig{Service: cfg.AppName, Output: os.Stdout, Format: "json"})
	}
	if cfg.Cache == nil {
		cfg.Cache = cache.NewMemory()
	}
	if cfg.Bus == nil {
		cfg.Bus = cqrs.New()
	}
	if cfg.Broker == nil {
		cfg.Broker = eda.NewInMemory()
	}
	if cfg.Health == nil {
		cfg.Health = observability.NewComposite()
	}
	if cfg.Metrics == nil {
		cfg.Metrics = actuator.NewRegistry()
	}
	if cfg.Scheduler == nil {
		cfg.Scheduler = scheduling.New().WithLogger(cfg.Logger)
	}
	idem := web.DefaultIdempotencyConfig()
	if cfg.Idempotency != nil {
		idem = *cfg.Idempotency
	}

	// Wire validation middleware on the bus by default.
	cfg.Bus.Use(cqrs.ValidationMiddleware())

	// Wire a default cache health indicator so /actuator/health surfaces
	// cache reachability out of the box.
	cfg.Health.Add(observability.IndicatorFunc{
		NameValue: "cache",
		Fn: func(ctx context.Context) observability.HealthResult {
			if err := cfg.Cache.HealthCheck(ctx); err != nil {
				return observability.HealthResult{Status: observability.StatusDown, Message: err.Error()}
			}
			return observability.HealthResult{Status: observability.StatusUp}
		},
	})

	return &Core{
		AppName:     cfg.AppName,
		AppVersion:  cfg.AppVersion,
		StarterName: cfg.StarterName,
		Logger:      cfg.Logger,
		Cache:       cfg.Cache,
		Bus:         cfg.Bus,
		Broker:      cfg.Broker,
		Health:      cfg.Health,
		Idempotency: idem,
		Metrics:     cfg.Metrics,
		Scheduler:   cfg.Scheduler,
	}
}

// Middleware returns the canonical outermost middleware chain to wrap a
// service's mux: panic-recovering Problem renderer, correlation id,
// idempotency. Apply at the outermost layer.
func (c *Core) Middleware() func(http.Handler) http.Handler {
	idem := web.IdempotencyMiddleware(c.Idempotency)
	return func(next http.Handler) http.Handler {
		return web.ProblemMiddleware(web.CorrelationMiddleware(idem(next)))
	}
}

// ActuatorHandler returns the /actuator/* http.Handler bound to this
// Core's Health composite and metric registry.
func (c *Core) ActuatorHandler(infoContributors ...func() map[string]any) http.Handler {
	return actuator.Mount(actuator.Config{
		AppName:          c.AppName,
		AppVersion:       c.AppVersion,
		Health:           c.Health,
		MetricRegistry:   c.Metrics,
		InfoContributors: infoContributors,
	})
}

// NewApplication returns a [lifecycle.Application] pre-configured with
// the Core's logger. Service authors append start/stop hooks and HTTP
// servers, then call .Run(ctx).
func (c *Core) NewApplication() *lifecycle.Application {
	return lifecycle.New(c.AppName).WithLogger(c.Logger)
}

// PrintBanner emits the startup banner to stdout.
func (c *Core) PrintBanner() {
	observability.PrintBanner(os.Stdout, c.StarterName, c.AppName)
}
