package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

func TestRESTHappyPath(t *testing.T) {
	type req struct{ Name string }
	type res struct{ ID, Name string }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in req
		_ = json.NewDecoder(r.Body).Decode(&in)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(res{ID: "u1", Name: in.Name})
	}))
	defer srv.Close()

	c := NewREST(srv.URL).WithHeader("X-Service", "orders").Build()
	var out res
	if err := c.Do(context.Background(), http.MethodPost, "/users", req{Name: "alice"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.ID != "u1" || out.Name != "alice" {
		t.Fatalf("response: %+v", out)
	}
}

func TestRESTProblemDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", kernel.ProblemContentType)
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(kernel.ProblemNotFound("missing"))
	}))
	defer srv.Close()

	c := NewREST(srv.URL).WithRetries(1).Build()
	var out struct{}
	err := c.Do(context.Background(), http.MethodGet, "/x", nil, &out)
	if err == nil {
		t.Fatal("expected error")
	}
	fe, ok := err.(*kernel.FireflyError)
	if !ok {
		t.Fatalf("type %T", err)
	}
	if fe.Status != 404 {
		t.Fatalf("status: %d", fe.Status)
	}
}

func TestRESTRetriesOn500(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL).WithRetries(3).Build()
	var out struct{ Ok bool }
	if err := c.Do(context.Background(), http.MethodGet, "/x", nil, &out); err != nil {
		t.Fatal(err)
	}
	if hits != 3 || !out.Ok {
		t.Fatalf("hits=%d ok=%v", hits, out.Ok)
	}
}
