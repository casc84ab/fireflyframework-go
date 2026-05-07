package security

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/fireflyframework/fireflyframework-go/kernel"
	"github.com/fireflyframework/fireflyframework-go/web"
)

// Authentication is the principal + authorities tuple stored on the
// request context after successful auth.
type Authentication struct {
	Principal string         // unique stable id (sub claim)
	Username  string         // human-friendly name
	Roles     []string       // authorities; "ROLE_XYZ" or domain-specific strings
	Claims    map[string]any // raw token claims, available to handlers
}

// HasRole reports whether the authentication carries role.
func (a Authentication) HasRole(role string) bool {
	for _, r := range a.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole returns true if any role matches.
func (a Authentication) HasAnyRole(roles ...string) bool {
	for _, want := range roles {
		if a.HasRole(want) {
			return true
		}
	}
	return false
}

// AnonymousID is the principal id used when no auth is present and
// [BearerMiddleware] is configured to allow anonymous access.
const AnonymousID = "anonymous"

// Verifier is the authentication port. Implementations validate the
// raw token and return the resolved [Authentication]. Concrete
// implementations satisfy this interface from the IDP modules.
type Verifier interface {
	Verify(ctx context.Context, token string) (Authentication, error)
}

// VerifierFunc adapts a plain function to the [Verifier] interface.
type VerifierFunc func(ctx context.Context, token string) (Authentication, error)

// Verify implements [Verifier].
func (v VerifierFunc) Verify(ctx context.Context, token string) (Authentication, error) {
	return v(ctx, token)
}

// ErrUnauthenticated is returned by guards when no valid auth is present.
var ErrUnauthenticated = errors.New("firefly/security: unauthenticated")

// ErrForbidden is returned by guards when auth is present but authorities don't match.
var ErrForbidden = errors.New("firefly/security: forbidden")

type ctxKey struct{}

var authKey ctxKey

// WithAuthentication returns a child context carrying auth.
func WithAuthentication(ctx context.Context, auth Authentication) context.Context {
	return context.WithValue(ctx, authKey, auth)
}

// AuthenticationFrom retrieves the authentication from ctx.
func AuthenticationFrom(ctx context.Context) (Authentication, bool) {
	v, ok := ctx.Value(authKey).(Authentication)
	return v, ok
}

// MustAuthFrom returns the authentication or panics — handy in handlers
// that are only reachable behind [BearerMiddleware].
func MustAuthFrom(ctx context.Context) Authentication {
	v, ok := AuthenticationFrom(ctx)
	if !ok {
		panic("firefly/security: no authentication on context")
	}
	return v
}

// BearerConfig tunes [BearerMiddleware].
type BearerConfig struct {
	Verifier         Verifier
	AllowAnonymous   bool   // when true, missing token does not 401
	HeaderName       string // defaults to "Authorization"
	UnauthorizedFunc func(http.ResponseWriter, *http.Request, error)
}

// BearerMiddleware extracts an `Authorization: Bearer <token>` header,
// calls the configured Verifier, and stores the resulting
// [Authentication] on the request context. Failures emit a 401
// application/problem+json response unless `AllowAnonymous` is set.
func BearerMiddleware(cfg BearerConfig) func(http.Handler) http.Handler {
	if cfg.Verifier == nil {
		panic("firefly/security: BearerMiddleware requires a Verifier")
	}
	header := cfg.HeaderName
	if header == "" {
		header = "Authorization"
	}
	unauth := cfg.UnauthorizedFunc
	if unauth == nil {
		unauth = func(w http.ResponseWriter, _ *http.Request, err error) {
			web.WriteProblem(w, kernel.ProblemUnauthorized(err.Error()))
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := r.Header.Get(header)
			if raw == "" {
				if cfg.AllowAnonymous {
					next.ServeHTTP(w, r.WithContext(WithAuthentication(r.Context(), Authentication{Principal: AnonymousID})))
					return
				}
				unauth(w, r, ErrUnauthenticated)
				return
			}
			const prefix = "Bearer "
			if !strings.HasPrefix(raw, prefix) {
				unauth(w, r, errors.New("malformed Authorization header"))
				return
			}
			auth, err := cfg.Verifier.Verify(r.Context(), strings.TrimPrefix(raw, prefix))
			if err != nil {
				unauth(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithAuthentication(r.Context(), auth)))
		})
	}
}
