package observability

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// LogConfig tunes [NewLogger]. The defaults — JSON, info level, stdout —
// match the Java/.NET ports' production logging defaults.
type LogConfig struct {
	Level   slog.Level
	Output  io.Writer
	Service string // "firefly.service.name" attribute on every record.
	Format  string // "json" (default) | "text"
}

// DefaultLogConfig returns the canonical config: JSON, info, stdout.
func DefaultLogConfig() LogConfig {
	return LogConfig{Level: slog.LevelInfo, Output: os.Stdout, Format: "json"}
}

// NewLogger builds a [slog.Logger] with the given config and a
// CorrelationHandler wrapper so every record carries the
// X-Correlation-Id from the context (when present).
func NewLogger(cfg LogConfig) *slog.Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}
	opts := &slog.HandlerOptions{Level: cfg.Level}
	var base slog.Handler
	if cfg.Format == "text" {
		base = slog.NewTextHandler(cfg.Output, opts)
	} else {
		base = slog.NewJSONHandler(cfg.Output, opts)
	}
	if cfg.Service != "" {
		base = base.WithAttrs([]slog.Attr{slog.String("service", cfg.Service)})
	}
	return slog.New(&CorrelationHandler{Inner: base})
}

// CorrelationHandler is a [slog.Handler] decorator that adds the
// correlation id stored on the context (via [kernel.WithCorrelationID])
// as a "correlationId" attribute on every record.
type CorrelationHandler struct {
	Inner slog.Handler
}

// Enabled implements [slog.Handler].
func (h *CorrelationHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.Inner.Enabled(ctx, l)
}

// Handle implements [slog.Handler].
func (h *CorrelationHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := kernel.CorrelationIDFrom(ctx); ok {
		r.AddAttrs(slog.String("correlationId", id))
	}
	return h.Inner.Handle(ctx, r)
}

// WithAttrs implements [slog.Handler].
func (h *CorrelationHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &CorrelationHandler{Inner: h.Inner.WithAttrs(attrs)}
}

// WithGroup implements [slog.Handler].
func (h *CorrelationHandler) WithGroup(name string) slog.Handler {
	return &CorrelationHandler{Inner: h.Inner.WithGroup(name)}
}
