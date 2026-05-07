package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestProblemDetailMarshalRoundtrip(t *testing.T) {
	pd := ProblemNotFound("user 42 missing").
		WithInstance("/users/42").
		With("traceId", "abc-123").
		With("retryable", false)

	data, err := json.Marshal(pd)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := map[string]any{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["status"].(float64) != http.StatusNotFound {
		t.Fatalf("status: %v", got["status"])
	}
	if got["traceId"].(string) != "abc-123" {
		t.Fatalf("traceId extension lost: %v", got)
	}
	if got["instance"].(string) != "/users/42" {
		t.Fatalf("instance lost: %v", got)
	}

	var rt ProblemDetail
	if err := json.Unmarshal(data, &rt); err != nil {
		t.Fatalf("unmarshal back: %v", err)
	}
	if rt.Status != http.StatusNotFound || rt.Title != "Not Found" {
		t.Fatalf("roundtrip: %+v", rt)
	}
	if rt.Extensions["traceId"].(string) != "abc-123" {
		t.Fatalf("extension lost on roundtrip: %v", rt.Extensions)
	}
}

func TestResultBasic(t *testing.T) {
	ok := Ok(42)
	if !ok.IsOk() || ok.IsErr() {
		t.Fatal("Ok must report IsOk")
	}
	if v, err := ok.Value(); err != nil || v != 42 {
		t.Fatalf("Ok.Value: %v %v", v, err)
	}

	custom := errors.New("nope")
	bad := Err[int](custom)
	if bad.IsOk() {
		t.Fatal("Err must not be Ok")
	}
	if _, err := bad.Value(); !errors.Is(err, custom) {
		t.Fatalf("Err.Value should propagate cause: %v", err)
	}
	// Err with nil falls back to ErrFailed sentinel.
	if Err[int](nil).Error() == nil {
		t.Fatal("Err(nil) should produce non-nil error")
	}

	mapped := MapResult(Ok(2), func(x int) string { return strings.Repeat("x", x) })
	if mapped.Get() != "xx" {
		t.Fatalf("MapResult: %s", mapped.Get())
	}
	chain := FlatMapResult(Ok(3), func(x int) Result[int] { return Ok(x * 10) })
	if chain.Get() != 30 {
		t.Fatalf("FlatMapResult: %d", chain.Get())
	}
}

func TestFireflyErrorAndProblem(t *testing.T) {
	fe := NewNotFound("missing").WithField("resource", "user")
	if fe.Status != http.StatusNotFound {
		t.Fatalf("status: %d", fe.Status)
	}
	pd := fe.ToProblem()
	if pd.Type != TypeNotFound || pd.Extensions["resource"] != "user" {
		t.Fatalf("problem mapping wrong: %+v", pd)
	}
	if !IsFirefly(fe) {
		t.Fatal("IsFirefly must recognise *FireflyError")
	}
	if StatusOf(fe) != http.StatusNotFound {
		t.Fatal("StatusOf must read FireflyError.Status")
	}
	if StatusOf(errors.New("x")) != http.StatusInternalServerError {
		t.Fatal("StatusOf default must be 500")
	}

	// AsProblem dispatches on type.
	if AsProblem(fe).Type != TypeNotFound {
		t.Fatal("AsProblem(*FireflyError) wrong")
	}
	if AsProblem(errors.New("boom")).Type != TypeInternal {
		t.Fatal("AsProblem(other) must default to internal")
	}
}

func TestClockMutable(t *testing.T) {
	mc := NewMutableClock(time.Unix(0, 0).UTC())
	if !mc.Now().Equal(time.Unix(0, 0).UTC()) {
		t.Fatalf("initial: %v", mc.Now())
	}
	mc.Advance(time.Hour)
	if mc.Now().Sub(time.Unix(0, 0).UTC()) != time.Hour {
		t.Fatalf("after advance: %v", mc.Now())
	}
	fc := FixedClock{T: time.Unix(123, 0)}
	if fc.Now().Unix() != 123 {
		t.Fatal("fixed clock wrong")
	}
	if (SystemClock{}).Now().IsZero() {
		t.Fatal("system clock returned zero time")
	}
}

func TestCorrelationContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := CorrelationIDFrom(ctx); ok {
		t.Fatal("empty ctx must not yield correlation id")
	}
	id := NewCorrelationID()
	if len(id) != 32 {
		t.Fatalf("correlation id length: %d", len(id))
	}
	ctx = WithCorrelationID(ctx, id)
	got, ok := CorrelationIDFrom(ctx)
	if !ok || got != id {
		t.Fatalf("retrieve: %v %v", got, ok)
	}
}
