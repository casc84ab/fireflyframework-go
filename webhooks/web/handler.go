package webhooksweb

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	core "github.com/fireflyframework/fireflyframework-go/webhooks/core"
	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
)

// Handler returns an http.Handler mounting POST /api/webhooks/{provider}.
// The provider segment selects the registered [whi.Validator]; the body
// is validated, enriched, then handed to the matching processors.
func Handler(p *core.Pipeline) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		provider := strings.TrimPrefix(r.URL.Path, "/api/webhooks/")
		if provider == "" {
			http.Error(w, "provider required", http.StatusBadRequest)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_ = r.Body.Close()
		// Restore the body so validators that re-parse it still see it.
		r.Body = io.NopCloser(strings.NewReader(string(body)))

		validators := p.Validators()
		v, ok := validators[provider]
		if !ok {
			http.Error(w, "unknown provider", http.StatusNotFound)
			return
		}
		if err := v.Verify(r, body); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		ev := whi.Inbound{
			ID:         newID(),
			Provider:   provider,
			EventType:  r.Header.Get("X-Event-Type"),
			Headers:    flattenHeaders(r.Header),
			Payload:    body,
			ReceivedAt: time.Now().UTC(),
		}
		if err := p.Process(r.Context(), ev); err != nil {
			if errors.Is(err, core.ErrSignatureMismatch) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
}

func flattenHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, v := range h {
		if len(v) > 0 {
			out[k] = v[0]
		}
	}
	return out
}

func newID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
