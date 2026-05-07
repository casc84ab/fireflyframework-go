package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

func TestProblemMiddlewareCatchesPanic(t *testing.T) {
	h := ProblemMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(errors.New("boom"))
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rr.Code)
	}
	if rr.Header().Get("Content-Type") != kernel.ProblemContentType {
		t.Fatalf("content type %s", rr.Header().Get("Content-Type"))
	}
	var pd kernel.ProblemDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &pd); err != nil {
		t.Fatal(err)
	}
	if pd.Type != kernel.TypeInternal {
		t.Fatalf("type %s", pd.Type)
	}
}

func TestErrorHandlerRendersFireflyError(t *testing.T) {
	h := ErrorHandler(func(w http.ResponseWriter, r *http.Request) error {
		return kernel.NewNotFound("missing")
	}).AsHandler()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status: %d", rr.Code)
	}
	var pd kernel.ProblemDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &pd); err != nil {
		t.Fatal(err)
	}
	if pd.Type != kernel.TypeNotFound {
		t.Fatalf("type %s", pd.Type)
	}
}

func TestCorrelationMiddleware(t *testing.T) {
	var captured string
	h := CorrelationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured, _ = kernel.CorrelationIDFrom(r.Context())
		w.WriteHeader(200)
	}))
	// Generated when missing.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if captured == "" {
		t.Fatal("correlation id not set")
	}
	if rr.Header().Get(kernel.HeaderCorrelationID) != captured {
		t.Fatal("response header mismatch")
	}
	// Echoed when provided.
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(kernel.HeaderCorrelationID, "abc-xyz")
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req)
	if rr2.Header().Get(kernel.HeaderCorrelationID) != "abc-xyz" || captured != "abc-xyz" {
		t.Fatal("correlation id not echoed")
	}
}

func TestIdempotencyReplaysAndConflicts(t *testing.T) {
	var calls int
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"42"}`))
	})
	mw := IdempotencyMiddleware(DefaultIdempotencyConfig())
	h := mw(inner)

	body := func() io.Reader { return bytes.NewReader([]byte(`{"x":1}`)) }
	mk := func(b io.Reader) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/orders", b)
		req.Header.Set(kernel.HeaderIdempotencyKey, "abc")
		req.Header.Set("Content-Type", "application/json")
		return req
	}

	// First call hits inner.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, mk(body()))
	if rr.Code != http.StatusCreated || calls != 1 {
		t.Fatalf("first: code=%d calls=%d", rr.Code, calls)
	}
	// Second call replays, inner not hit again.
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, mk(body()))
	if rr2.Code != http.StatusCreated || calls != 1 {
		t.Fatalf("replay: code=%d calls=%d", rr2.Code, calls)
	}
	if rr2.Header().Get("Idempotent-Replay") != "true" {
		t.Fatal("replay header missing")
	}
	if !strings.Contains(rr2.Body.String(), `"id":"42"`) {
		t.Fatalf("replay body: %s", rr2.Body.String())
	}
	// Conflict — same key, different body.
	conflict := bytes.NewReader([]byte(`{"x":2}`))
	rr3 := httptest.NewRecorder()
	h.ServeHTTP(rr3, mk(conflict))
	if rr3.Code != http.StatusConflict {
		t.Fatalf("conflict: code=%d", rr3.Code)
	}
}

func TestPIIMasking(t *testing.T) {
	in := "user a@b.co with iban GB82WEST12345698765432 and card 4539 1488 0343 6467 phone +34911223344"
	out := MaskPII(in)
	for _, kind := range []string{"email", "iban", "card", "phone"} {
		if !strings.Contains(out, "[REDACTED:"+kind+"]") {
			t.Errorf("missing redaction for %s in %q", kind, out)
		}
	}
	masked := MaskMap(map[string]any{
		"email":     "alice@example.com",
		"password":  "hunter2",
		"nested":    map[string]any{"token": "tok", "note": "call +34911223344"},
		"untouched": 42,
	})
	if masked["password"] != "[REDACTED]" {
		t.Fatal("password not redacted")
	}
	if masked["nested"].(map[string]any)["token"] != "[REDACTED]" {
		t.Fatal("nested token not redacted")
	}
	if !strings.Contains(masked["nested"].(map[string]any)["note"].(string), "[REDACTED:phone]") {
		t.Fatal("nested phone not redacted")
	}
}
