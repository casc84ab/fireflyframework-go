package backoffice

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/startercore"
)

func TestBackOfficeRejectsMissingHeaders(t *testing.T) {
	bo := New(startercore.Config{AppName: "bo"})
	h := bo.MiddlewareChain()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", rr.Code)
	}
}

func TestBackOfficePropagatesContext(t *testing.T) {
	bo := New(startercore.Config{AppName: "bo"})
	var seenBranch, seenOp string
	h := bo.MiddlewareChain()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenBranch, _ = Branch(r.Context())
		seenOp, _ = Operator(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(HeaderBranch, "branch-1")
	req.Header.Set(HeaderOperator, "op-7")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || seenBranch != "branch-1" || seenOp != "op-7" {
		t.Fatalf("ctx: %s %s status=%d", seenBranch, seenOp, rr.Code)
	}
}
