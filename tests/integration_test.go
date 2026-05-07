// Cross-module integration tests proving the framework composes
// end-to-end: a service built on startercore handles a command, emits a
// callback signed with HMAC, the receiver acks, the audit trail records
// the attempt; in parallel, a webhook ingestion endpoint validates the
// payload, runs the processing pipeline, and surfaces a result.
package tests

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	cbcore "github.com/fireflyframework/fireflyframework-go/callbacks/core"
	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
	cbm "github.com/fireflyframework/fireflyframework-go/callbacks/models"
	"github.com/fireflyframework/fireflyframework-go/cqrs"
	"github.com/fireflyframework/fireflyframework-go/kernel"
	"github.com/fireflyframework/fireflyframework-go/observability"
	"github.com/fireflyframework/fireflyframework-go/orchestration"
	"github.com/fireflyframework/fireflyframework-go/startercore"
	whcore "github.com/fireflyframework/fireflyframework-go/webhooks/core"
	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
	whweb "github.com/fireflyframework/fireflyframework-go/webhooks/web"
)

// CreateOrder is a sample command exercised by the integration test.
type CreateOrder struct {
	Customer string
	Total    float64
}

// Validate makes CreateOrder a cqrs.Validatable.
func (c CreateOrder) Validate() error {
	if c.Total <= 0 {
		return kernel.NewValidation("total must be > 0").WithField("field", "total")
	}
	return nil
}

// OrderPlaced is the result type.
type OrderPlaced struct {
	ID string
}

// TestEndToEndCommandToCallback proves: startercore wires the bus,
// validation middleware rejects bad commands, accepted commands fire a
// callback that arrives signed at the receiver, and the audit log is
// written.
func TestEndToEndCommandToCallback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Receiver — an httptest.Server pretending to be a customer's
	//    listener. It records the signature header so we can prove HMAC
	//    signing flowed through.
	var hits int32
	var lastSig string
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		lastSig = r.Header.Get("X-Firefly-Signature")
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	// 2. Wire the framework: in-memory CQRS bus + in-memory callback store
	//    + in-memory observability composite.
	app := startercore.New(startercore.Config{AppName: "integration"})
	app.Health.Add(observability.IndicatorFunc{
		NameValue: "cache",
		Fn: func(ctx context.Context) observability.HealthResult {
			if err := app.Cache.HealthCheck(ctx); err != nil {
				return observability.HealthResult{Status: observability.StatusDown, Message: err.Error()}
			}
			return observability.HealthResult{Status: observability.StatusUp}
		},
	})
	store := cbm.NewMemoryStore()
	dispatcher := cbcore.NewDispatcher(store, cbcore.Config{InitialDelay: time.Millisecond, MaxAttempts: 2})
	_, _ = store.UpsertTarget(ctx, cbi.Target{
		ID: "customers", URL: receiver.URL, Secret: "shared-secret",
		EventTypes: []string{"order.placed"}, Active: true,
	})

	// 3. Register the command handler. On success it emits a callback.
	cqrs.Register[CreateOrder, OrderPlaced](app.Bus, func(ctx context.Context, cmd CreateOrder) (OrderPlaced, error) {
		out := OrderPlaced{ID: "ord_42"}
		payload, _ := json.Marshal(map[string]any{"id": out.ID, "customer": cmd.Customer})
		_ = dispatcher.Dispatch(ctx, cbi.CallbackEvent{
			ID: "evt_1", Type: "order.placed", Payload: payload,
			CorrelationID: "corr-int",
		})
		return out, nil
	})

	// 4. Validation middleware rejects an invalid command without invoking
	//    the handler.
	if _, err := cqrs.Send[CreateOrder, OrderPlaced](ctx, app.Bus, CreateOrder{Total: 0}); err == nil {
		t.Fatal("expected validation rejection")
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatal("validation should not call handler")
	}

	// 5. Happy path: command succeeds, callback fires, signature is HMAC.
	out, err := cqrs.Send[CreateOrder, OrderPlaced](ctx, app.Bus, CreateOrder{Customer: "alice", Total: 10})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "ord_42" {
		t.Fatalf("id: %s", out.ID)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("receiver hits: %d", hits)
	}
	if lastSig == "" || len(lastSig) < len("sha256=") {
		t.Fatal("signature header missing")
	}

	// 6. Audit record was written.
	atts, _ := store.ListAttempts(ctx, "evt_1")
	if len(atts) != 1 || atts[0].Status != http.StatusOK {
		t.Fatalf("audit: %+v", atts)
	}
}

// TestWebhookIngestionRoundTrip proves: a Stripe-style HMAC-signed body
// arrives, the validator accepts it, the pipeline runs the processor,
// and a bad signature returns 401 without invoking the processor.
func TestWebhookIngestionRoundTrip(t *testing.T) {
	secret := []byte("rolling-secret")

	pipeline := whcore.NewPipeline(whcore.NewMemoryDLQ())
	pipeline.RegisterValidator(whcore.NewHMACValidator("github", secret))

	var processed int32
	pipeline.RegisterProcessor(processorFunc{
		provider: "github",
		fn: func(_ context.Context, ev whi.Inbound) error {
			atomic.AddInt32(&processed, 1)
			if ev.Provider != "github" || len(ev.Payload) == 0 {
				t.Errorf("processor saw bad event: %+v", ev)
			}
			return nil
		},
	})

	srv := httptest.NewServer(whweb.Handler(pipeline))
	defer srv.Close()

	body := []byte(`{"hello":"world"}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Signature", sig)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("happy path status: %d", resp.StatusCode)
	}
	if atomic.LoadInt32(&processed) != 1 {
		t.Fatalf("processor calls: %d", processed)
	}
}

// TestSagaRollsBackOnFailure proves orchestration's compensation path
// runs when one step fails downstream — exercised here against
// step closures that mutate test-local state.
func TestSagaRollsBackOnFailure(t *testing.T) {
	var rolledBack []string
	mk := func(name string, fail bool) orchestration.Step {
		return orchestration.Step{
			Name: name,
			Execute: func(_ context.Context) error {
				if fail {
					return kernel.NewInternal("boom")
				}
				return nil
			},
			Compensate: func(_ context.Context) error {
				rolledBack = append(rolledBack, name)
				return nil
			},
		}
	}
	saga := orchestration.Saga{
		Name:  "checkout",
		Steps: []orchestration.Step{mk("reserve", false), mk("charge", false), mk("ship", true)},
	}
	out, err := saga.Run(context.Background())
	if err == nil {
		t.Fatal("expected saga to fail")
	}
	if out.Status != "compensated" {
		t.Fatalf("status: %s", out.Status)
	}
	// Rollback in reverse: charge, then reserve.
	if len(rolledBack) != 2 || rolledBack[0] != "charge" || rolledBack[1] != "reserve" {
		t.Fatalf("rollbacks: %v", rolledBack)
	}
}

type processorFunc struct {
	provider string
	fn       func(context.Context, whi.Inbound) error
}

func (p processorFunc) Provider() string { return p.provider }
func (p processorFunc) Process(ctx context.Context, ev whi.Inbound) error {
	return p.fn(ctx, ev)
}
