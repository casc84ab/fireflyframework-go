package security

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ok(_ http.ResponseWriter, _ *http.Request) {}

func TestBearerMiddlewareSuccess(t *testing.T) {
	v := VerifierFunc(func(_ context.Context, token string) (Authentication, error) {
		if token == "good" {
			return Authentication{Principal: "u1", Username: "alice", Roles: []string{"USER"}}, nil
		}
		return Authentication{}, errors.New("nope")
	})
	mw := BearerMiddleware(BearerConfig{Verifier: v})

	var seen Authentication
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = MustAuthFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer good")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || seen.Username != "alice" {
		t.Fatalf("auth not propagated: %d %+v", rr.Code, seen)
	}
}

func TestBearerMiddlewareUnauthorized(t *testing.T) {
	v := VerifierFunc(func(_ context.Context, _ string) (Authentication, error) {
		return Authentication{}, errors.New("invalid")
	})
	mw := BearerMiddleware(BearerConfig{Verifier: v})
	h := mw(http.HandlerFunc(ok))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer bad")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status: %d", rr.Code)
	}
}

func TestBearerMiddlewareAnonymous(t *testing.T) {
	mw := BearerMiddleware(BearerConfig{
		AllowAnonymous: true,
		Verifier: VerifierFunc(func(_ context.Context, _ string) (Authentication, error) {
			return Authentication{}, errors.New("nope")
		}),
	})
	var seen Authentication
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = AuthenticationFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rr.Code != http.StatusOK || seen.Principal != AnonymousID {
		t.Fatalf("anon: %d %+v", rr.Code, seen)
	}
}

func TestFilterChainEnforcesRoles(t *testing.T) {
	chain := NewFilterChain().
		Permit("/actuator/").
		Require("/admin/", "ADMIN").
		Require("/api/")
	mw := chain.Middleware()
	h := mw(http.HandlerFunc(ok))

	// Public endpoint passes without auth.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/actuator/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("permit blocked: %d", rr.Code)
	}

	// Admin endpoint without auth → 401.
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/admin/users", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("admin no-auth: %d", rr.Code)
	}

	// Admin endpoint with USER role → 403.
	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req = req.WithContext(WithAuthentication(req.Context(), Authentication{Principal: "u1", Roles: []string{"USER"}}))
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("admin user-role: %d", rr.Code)
	}

	// Admin endpoint with ADMIN role → OK.
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req = req.WithContext(WithAuthentication(req.Context(), Authentication{Principal: "u1", Roles: []string{"ADMIN"}}))
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("admin admin-role: %d", rr.Code)
	}

	// API with any auth.
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/orders", nil)
	req = req.WithContext(WithAuthentication(req.Context(), Authentication{Principal: "u2"}))
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("api any-auth: %d", rr.Code)
	}
}
