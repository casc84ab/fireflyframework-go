package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

func TestLoggerEmitsCorrelationID(t *testing.T) {
	var buf bytes.Buffer
	log := NewLogger(LogConfig{Output: &buf, Format: "json", Service: "orders"})
	ctx := kernel.WithCorrelationID(context.Background(), "abc-xyz")
	log.InfoContext(ctx, "hello")

	rec := map[string]any{}
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, buf.String())
	}
	if rec["correlationId"] != "abc-xyz" {
		t.Fatalf("missing correlation: %v", rec)
	}
	if rec["service"] != "orders" {
		t.Fatalf("missing service: %v", rec)
	}
}

func TestCompositeHealth(t *testing.T) {
	c := NewComposite()
	c.Add(IndicatorFunc{NameValue: "db", Fn: func(ctx context.Context) HealthResult {
		return HealthResult{Status: StatusUp}
	}})
	c.Add(IndicatorFunc{NameValue: "cache", Fn: func(ctx context.Context) HealthResult {
		return HealthResult{Status: StatusDegraded, Message: "cold start"}
	}})
	overall, m := c.CheckAll(context.Background())
	if overall != StatusDegraded {
		t.Fatalf("overall: %s", overall)
	}
	if len(m) != 2 {
		t.Fatal("results")
	}
	c.Add(IndicatorFunc{NameValue: "broker", Fn: func(ctx context.Context) HealthResult {
		return HealthResult{Status: StatusDown, Message: errors.New("disconnected").Error()}
	}})
	overall, _ = c.CheckAll(context.Background())
	if overall != StatusDown {
		t.Fatalf("overall after down: %s", overall)
	}
}

func TestBannerContents(t *testing.T) {
	var buf bytes.Buffer
	PrintBanner(&buf, "starter-core", "orders-service")
	out := buf.String()
	for _, want := range []string{"Firefly Framework for Go", kernel.Version, "starter-core", "orders-service"} {
		if !strings.Contains(out, want) {
			t.Errorf("banner missing %q in:\n%s", want, out)
		}
	}
}
