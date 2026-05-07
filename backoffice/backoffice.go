package backoffice

import (
	"context"
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/kernel"
	"github.com/fireflyframework/fireflyframework-go/starterapplication"
	"github.com/fireflyframework/fireflyframework-go/startercore"
	"github.com/fireflyframework/fireflyframework-go/web"
)

// HeaderBranch is the canonical back-office branch identifier header.
const HeaderBranch = "X-BackOffice-Branch"

// HeaderOperator is the canonical back-office operator identifier header.
const HeaderOperator = "X-BackOffice-Operator"

type ctxKey struct{ k string }

var (
	branchKey   = ctxKey{"branch"}
	operatorKey = ctxKey{"operator"}
)

// Branch extracts the back-office branch from ctx.
func Branch(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(branchKey).(string)
	return v, ok && v != ""
}

// Operator extracts the back-office operator from ctx.
func Operator(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(operatorKey).(string)
	return v, ok && v != ""
}

// Middleware reads the branch/operator headers and stores them on the
// context. Missing headers result in a 400 ProblemDetail.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		branch := r.Header.Get(HeaderBranch)
		operator := r.Header.Get(HeaderOperator)
		if branch == "" || operator == "" {
			web.WriteProblem(w, kernel.ProblemBadRequest("missing back-office headers"))
			return
		}
		ctx := context.WithValue(r.Context(), branchKey, branch)
		ctx = context.WithValue(ctx, operatorKey, operator)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// BackOffice is [starterapplication.Application] with back-office context
// middleware enabled by default.
type BackOffice struct {
	*starterapplication.Application
}

// New wires the back-office starter.
func New(cfg startercore.Config) *BackOffice {
	app := starterapplication.New(cfg)
	if app.StarterName == "starter-application" {
		app.StarterName = "starter-backoffice"
	}
	return &BackOffice{Application: app}
}

// MiddlewareChain returns Core's middleware composed with the
// back-office context middleware as the innermost layer.
func (b *BackOffice) MiddlewareChain() func(http.Handler) http.Handler {
	core := b.Middleware()
	return func(next http.Handler) http.Handler { return core(Middleware(next)) }
}
