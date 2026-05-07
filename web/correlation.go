package web

import (
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// CorrelationMiddleware extracts X-Correlation-Id from the incoming
// request, generating one when absent, stores it in the request context
// via [kernel.WithCorrelationID], and echoes it back on the response.
func CorrelationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(kernel.HeaderCorrelationID)
		if id == "" {
			id = kernel.NewCorrelationID()
		}
		w.Header().Set(kernel.HeaderCorrelationID, id)
		next.ServeHTTP(w, r.WithContext(kernel.WithCorrelationID(r.Context(), id)))
	})
}
