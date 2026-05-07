package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Hook is a single start or stop step.
type Hook func(ctx context.Context) error

// HTTPServer is the Hook bag for an HTTP server: addr + handler +
// optional listen-error capture.
type HTTPServer struct {
	Addr    string
	Handler http.Handler
	Server  *http.Server
}

// DrainTimeout is the canonical default — services have 30 s to drain
// before the runner force-cancels everything.
const DrainTimeout = 30 * time.Second

// Application is the runtime composition root. Build it with [New] and
// the chained `On*` methods.
type Application struct {
	Name        string
	Logger      *slog.Logger
	Drain       time.Duration
	Signals     []os.Signal
	starts      []Hook
	stops       []Hook
	httpServers []*HTTPServer
}

// New returns an Application with sensible defaults.
func New(name string) *Application {
	return &Application{
		Name:    name,
		Logger:  slog.Default(),
		Drain:   DrainTimeout,
		Signals: []os.Signal{syscall.SIGINT, syscall.SIGTERM},
	}
}

// WithLogger overrides the slog.Logger used for lifecycle events.
func (a *Application) WithLogger(l *slog.Logger) *Application { a.Logger = l; return a }

// WithDrainTimeout overrides the drain budget granted to stop hooks.
func (a *Application) WithDrainTimeout(d time.Duration) *Application { a.Drain = d; return a }

// OnStart appends a start hook. Hooks run in registration order.
func (a *Application) OnStart(h Hook) *Application { a.starts = append(a.starts, h); return a }

// OnStop appends a stop hook. Stop hooks run in REVERSE registration order.
func (a *Application) OnStop(h Hook) *Application { a.stops = append(a.stops, h); return a }

// OnHTTP registers an HTTP server. Calling this multiple times is
// allowed (multiple admin / public ports). Servers run until either
// the application context is cancelled or the server itself errs.
func (a *Application) OnHTTP(addr string, handler http.Handler) *Application {
	a.httpServers = append(a.httpServers, &HTTPServer{Addr: addr, Handler: handler})
	return a
}

// Run is the canonical entry point. It runs every start hook in
// registration order, then blocks until ctx is cancelled or a registered
// signal arrives, then runs every stop hook in reverse order under the
// drain budget.
//
// Returns the joined error from any phase. nil iff every phase succeeded.
func (a *Application) Run(ctx context.Context) error {
	if a.Drain <= 0 {
		a.Drain = DrainTimeout
	}
	a.Logger.Info("application starting", "name", a.Name)

	// 1. Start hooks (ordered).
	for i, h := range a.starts {
		if err := h(ctx); err != nil {
			a.Logger.Error("start hook failed", "index", i, "err", err)
			return errors.Join(fmt.Errorf("start hook %d: %w", i, err), a.runStops(context.Background()))
		}
	}

	// 2. HTTP servers — each gets its own goroutine; first listen error
	//    short-circuits the run.
	httpErrs := make(chan error, len(a.httpServers))
	for _, hs := range a.httpServers {
		hs := hs
		hs.Server = &http.Server{Addr: hs.Addr, Handler: hs.Handler, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			a.Logger.Info("http listening", "addr", hs.Addr)
			err := hs.Server.ListenAndServe()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				httpErrs <- fmt.Errorf("http %s: %w", hs.Addr, err)
				return
			}
			httpErrs <- nil
		}()
	}

	// 3. Signal trapping.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, a.Signals...)
	defer signal.Stop(sigCh)

	var trigger error
	select {
	case <-ctx.Done():
		a.Logger.Info("context cancelled, shutting down", "cause", ctx.Err())
		trigger = ctx.Err()
	case s := <-sigCh:
		a.Logger.Info("signal received, shutting down", "signal", s.String())
	case err := <-httpErrs:
		if err != nil {
			a.Logger.Error("http server failed", "err", err)
			trigger = err
		}
	}

	// 4. Drain HTTP servers + stop hooks.
	drainCtx, cancel := context.WithTimeout(context.Background(), a.Drain)
	defer cancel()
	httpErr := a.shutdownHTTP(drainCtx)
	stopErr := a.runStops(drainCtx)

	a.Logger.Info("application stopped", "name", a.Name)
	return errors.Join(trigger, httpErr, stopErr)
}

func (a *Application) shutdownHTTP(ctx context.Context) error {
	var wg sync.WaitGroup
	errs := make(chan error, len(a.httpServers))
	for _, hs := range a.httpServers {
		if hs.Server == nil {
			continue
		}
		hs := hs
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := hs.Server.Shutdown(ctx); err != nil {
				errs <- fmt.Errorf("http shutdown %s: %w", hs.Addr, err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	var joined []error
	for e := range errs {
		joined = append(joined, e)
	}
	return errors.Join(joined...)
}

func (a *Application) runStops(ctx context.Context) error {
	var joined []error
	for i := len(a.stops) - 1; i >= 0; i-- {
		if err := a.stops[i](ctx); err != nil {
			joined = append(joined, fmt.Errorf("stop hook %d: %w", i, err))
		}
	}
	return errors.Join(joined...)
}
