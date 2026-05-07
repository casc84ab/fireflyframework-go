package security

import (
	"net/http"
	"strings"

	"github.com/fireflyframework/fireflyframework-go/kernel"
	"github.com/fireflyframework/fireflyframework-go/web"
)

// Rule maps an HTTP path prefix to a set of required roles. The empty
// roles slice means "authentication required, any role".
type Rule struct {
	Method string // "" matches any
	Prefix string
	Roles  []string
	Allow  bool // when true, no auth required (skip guard)
}

// FilterChain is an ordered list of [Rule]s evaluated in declaration order;
// the first matching rule decides. Use it to express coarse RBAC like
//
//	chain := security.NewFilterChain().
//	    Permit("/actuator/health").
//	    Permit("/actuator/info").
//	    Require("/admin/", "ADMIN").
//	    Require("/api/", "USER")
type FilterChain struct {
	rules []Rule
}

// NewFilterChain returns an empty chain.
func NewFilterChain() *FilterChain { return &FilterChain{} }

// Permit appends a public-path rule (no auth required).
func (c *FilterChain) Permit(prefix string) *FilterChain {
	c.rules = append(c.rules, Rule{Prefix: prefix, Allow: true})
	return c
}

// PermitMethod appends a public-path rule restricted to a specific method.
func (c *FilterChain) PermitMethod(method, prefix string) *FilterChain {
	c.rules = append(c.rules, Rule{Method: method, Prefix: prefix, Allow: true})
	return c
}

// Require appends an auth-required rule with optional role gating.
func (c *FilterChain) Require(prefix string, roles ...string) *FilterChain {
	c.rules = append(c.rules, Rule{Prefix: prefix, Roles: roles})
	return c
}

// Middleware applies the rules to the request. Auth must already have
// been populated by [BearerMiddleware] for non-`Allow` rules.
func (c *FilterChain) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, rule := range c.rules {
				if rule.Method != "" && !strings.EqualFold(rule.Method, r.Method) {
					continue
				}
				if !strings.HasPrefix(r.URL.Path, rule.Prefix) {
					continue
				}
				if rule.Allow {
					next.ServeHTTP(w, r)
					return
				}
				auth, ok := AuthenticationFrom(r.Context())
				if !ok || auth.Principal == "" || auth.Principal == AnonymousID {
					web.WriteProblem(w, kernel.ProblemUnauthorized("authentication required"))
					return
				}
				if len(rule.Roles) > 0 && !auth.HasAnyRole(rule.Roles...) {
					web.WriteProblem(w, kernel.ProblemForbidden("required role missing"))
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			// No rule matched — default-allow keeps the chain composable
			// with any upstream auth middleware.
			next.ServeHTTP(w, r)
		})
	}
}
