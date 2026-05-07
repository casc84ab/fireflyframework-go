package callbackscore

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
	cbm "github.com/fireflyframework/fireflyframework-go/callbacks/models"
)

func TestDispatcherSignsAndRetries(t *testing.T) {
	var hits int32
	var lastSig, lastBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		body, _ := io.ReadAll(r.Body)
		lastSig = r.Header.Get("X-Firefly-Signature")
		lastBody = string(body)
		if n < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	store := cbm.NewMemoryStore()
	_, _ = store.UpsertTarget(context.Background(), cbi.Target{
		ID: "t1", URL: srv.URL, Secret: "s3cret", Active: true, CreatedAt: time.Now(),
	})
	d := NewDispatcher(store, Config{InitialDelay: time.Millisecond, MaxAttempts: 3})
	if err := d.Dispatch(context.Background(), cbi.CallbackEvent{ID: "ev1", Type: "x", Payload: []byte(`{"a":1}`)}); err != nil {
		t.Fatal(err)
	}
	if hits < 2 || lastBody != `{"a":1}` {
		t.Fatalf("hits=%d body=%s", hits, lastBody)
	}
	if lastSig == "" {
		t.Fatal("no HMAC signature header")
	}

	// Audit trail recorded.
	atts, _ := store.ListAttempts(context.Background(), "ev1")
	if len(atts) < 2 {
		t.Fatalf("attempts: %+v", atts)
	}
}

func TestDispatcherMatchesEventTypes(t *testing.T) {
	var matchedHits, otherHits int32
	srvMatched := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&matchedHits, 1)
	}))
	defer srvMatched.Close()
	srvOther := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&otherHits, 1)
	}))
	defer srvOther.Close()

	store := cbm.NewMemoryStore()
	ctx := context.Background()
	_, _ = store.UpsertTarget(ctx, cbi.Target{ID: "matched", URL: srvMatched.URL, Active: true, EventTypes: []string{"order.created"}})
	_, _ = store.UpsertTarget(ctx, cbi.Target{ID: "other", URL: srvOther.URL, Active: true, EventTypes: []string{"order.shipped"}})

	d := NewDispatcher(store, Config{InitialDelay: time.Millisecond, MaxAttempts: 1})
	_ = d.Dispatch(ctx, cbi.CallbackEvent{ID: "e1", Type: "order.created", Payload: []byte(`{}`)})
	if atomic.LoadInt32(&matchedHits) != 1 || atomic.LoadInt32(&otherHits) != 0 {
		t.Fatalf("matched=%d other=%d", matchedHits, otherHits)
	}
}
