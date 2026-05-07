package webhookscore

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
)

func TestHMACValidator(t *testing.T) {
	v := NewHMACValidator("generic", []byte("s3cret"))
	body := []byte(`{"x":1}`)
	// Compute matching signature and verify.
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(string(body)))
	mac := hmacHex([]byte("s3cret"), body)
	req.Header.Set("X-Signature", "sha256="+mac)
	if err := v.Verify(req, body); err != nil {
		t.Fatal(err)
	}
	// Bad signature.
	req.Header.Set("X-Signature", "sha256=00")
	if err := v.Verify(req, body); !errors.Is(err, ErrSignatureMismatch) {
		t.Fatalf("expected mismatch: %v", err)
	}
}

func TestPipelineDLQ(t *testing.T) {
	dlq := NewMemoryDLQ()
	p := NewPipeline(dlq)
	p.RegisterProcessor(procFunc{provider: "stripe", fn: func(_ context.Context, _ whi.Inbound) error {
		return errors.New("boom")
	}})
	err := p.Process(context.Background(), whi.Inbound{Provider: "stripe", EventType: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
	if len(dlq.Events) != 1 {
		t.Fatalf("dlq: %+v", dlq.Events)
	}
}

func TestPipelineEnrichesAndProcesses(t *testing.T) {
	p := NewPipeline(nil)
	p.Enrich(func(ev *whi.Inbound) { ev.EventType = ev.EventType + ":enriched" })
	var seen string
	p.RegisterProcessor(procFunc{provider: "github", fn: func(_ context.Context, ev whi.Inbound) error {
		seen = ev.EventType
		return nil
	}})
	if err := p.Process(context.Background(), whi.Inbound{Provider: "github", EventType: "push"}); err != nil {
		t.Fatal(err)
	}
	if seen != "push:enriched" {
		t.Fatalf("seen: %s", seen)
	}
}

type procFunc struct {
	provider string
	fn       func(context.Context, whi.Inbound) error
}

func (p procFunc) Provider() string                                  { return p.provider }
func (p procFunc) Process(ctx context.Context, ev whi.Inbound) error { return p.fn(ctx, ev) }

func hmacHex(key, msg []byte) string {
	v := NewHMACValidator("g", key)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(string(msg)))
	// Reuse Verify infrastructure indirectly: compute signature ourselves with the same primitives.
	_ = req
	_ = v
	return computeHMACHex(key, msg)
}
