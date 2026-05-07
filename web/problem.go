package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// WriteProblem serialises pd to w with the canonical
// application/problem+json content type and the pd.Status status code.
func WriteProblem(w http.ResponseWriter, pd *kernel.ProblemDetail) {
	w.Header().Set("Content-Type", kernel.ProblemContentType)
	status := pd.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(pd)
}

// WriteError converts err to a ProblemDetail (using kernel.AsProblem)
// and writes it to w. Use this from any handler that returns an error
// it wants surfaced as RFC 7807.
func WriteError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	WriteProblem(w, kernel.AsProblem(err))
}

// recoverMiddleware traps panics and turns them into 500 problem
// responses — never let an unhandled panic escape the request.
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				var msg string
				if e, ok := rec.(error); ok {
					msg = e.Error()
				} else {
					msg = "panic"
				}
				WriteProblem(w, kernel.ProblemInternal(msg))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ProblemMiddleware combines panic recovery + automatic ProblemDetail
// rendering into a single composable middleware. Apply at the outermost
// layer of the handler chain.
func ProblemMiddleware(next http.Handler) http.Handler {
	return recoverMiddleware(next)
}

// ErrorHandler is the canonical typed handler signature used by Firefly
// services — the handler returns an error which the framework converts
// to an RFC 7807 ProblemDetail before writing.
type ErrorHandler func(w http.ResponseWriter, r *http.Request) error

// AsHandler adapts an [ErrorHandler] to a stdlib [http.Handler].
func (h ErrorHandler) AsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			// If the handler already wrote (e.g. 4xx on validation), don't
			// override; rely on writers being idempotent (they aren't), so
			// be careful in handlers about returning err only on hard fail.
			var fe *kernel.FireflyError
			if errors.As(err, &fe) {
				WriteProblem(w, fe.ToProblem())
				return
			}
			WriteError(w, err)
		}
	})
}
