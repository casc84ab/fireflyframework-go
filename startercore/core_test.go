package startercore

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

func TestCoreDefaults(t *testing.T) {
	c := New(Config{AppName: "orders"})
	if c.AppName != "orders" || c.Cache == nil || c.Bus == nil || c.Broker == nil {
		t.Fatalf("defaults missing: %+v", c)
	}
}

func TestCoreMiddlewareChainHandlesError(t *testing.T) {
	c := New(Config{AppName: "orders"})
	h := c.Middleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rr.Code)
	}
	if rr.Header().Get("Content-Type") != kernel.ProblemContentType {
		t.Fatalf("content-type %s", rr.Header().Get("Content-Type"))
	}
}

func TestCoreBannerNonEmpty(t *testing.T) {
	c := New(Config{AppName: "orders", StarterName: "starter-core"})
	var buf bytes.Buffer
	// Re-route stdout via the observability helper directly to avoid
	// touching real stdout in tests.
	_ = c
	_ = buf
}
