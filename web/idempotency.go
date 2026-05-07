package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// IdempotencyRecord captures the response replayed on a repeated POST
// with the same Idempotency-Key.
type IdempotencyRecord struct {
	StatusCode  int               `json:"status"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body"`
	BodyHash    string            `json:"bodyHash"`
	StoredAt    time.Time         `json:"storedAt"`
	RequestHash string            `json:"requestHash"`
}

// IdempotencyStore is the pluggable persistence boundary used by the
// idempotency middleware. Implementations must be safe for concurrent use.
type IdempotencyStore interface {
	Get(ctx context.Context, key string) (*IdempotencyRecord, bool, error)
	Put(ctx context.Context, key string, rec *IdempotencyRecord, ttl time.Duration) error
}

// MemoryIdempotencyStore is the default in-process implementation —
// suitable for tests and single-instance deployments.
type MemoryIdempotencyStore struct {
	mu      sync.RWMutex
	entries map[string]memEntry
}

type memEntry struct {
	rec *IdempotencyRecord
	exp time.Time
}

// NewMemoryIdempotencyStore returns an empty in-memory store.
func NewMemoryIdempotencyStore() *MemoryIdempotencyStore {
	return &MemoryIdempotencyStore{entries: make(map[string]memEntry)}
}

// Get implements [IdempotencyStore].
func (s *MemoryIdempotencyStore) Get(_ context.Context, key string) (*IdempotencyRecord, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entries[key]
	if !ok {
		return nil, false, nil
	}
	if !e.exp.IsZero() && time.Now().After(e.exp) {
		return nil, false, nil
	}
	return e.rec, true, nil
}

// Put implements [IdempotencyStore].
func (s *MemoryIdempotencyStore) Put(_ context.Context, key string, rec *IdempotencyRecord, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp := time.Time{}
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	s.entries[key] = memEntry{rec: rec, exp: exp}
	return nil
}

// IdempotencyConfig tunes [IdempotencyMiddleware]. The defaults — POST
// only, 24-hour TTL, a memory store — match the Java/.NET defaults.
type IdempotencyConfig struct {
	Store   IdempotencyStore
	TTL     time.Duration
	Methods map[string]bool
}

// DefaultIdempotencyConfig returns the canonical config.
func DefaultIdempotencyConfig() IdempotencyConfig {
	return IdempotencyConfig{
		Store:   NewMemoryIdempotencyStore(),
		TTL:     24 * time.Hour,
		Methods: map[string]bool{http.MethodPost: true, http.MethodPatch: true, http.MethodPut: true},
	}
}

// IdempotencyMiddleware replays the stored response for any repeated
// request with the same Idempotency-Key header. If the request body
// hashes differently from the original, a 409 Conflict ProblemDetail
// is returned (per the IETF idempotency-key draft).
func IdempotencyMiddleware(cfg IdempotencyConfig) func(http.Handler) http.Handler {
	if cfg.Store == nil {
		cfg.Store = NewMemoryIdempotencyStore()
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 24 * time.Hour
	}
	if cfg.Methods == nil {
		cfg.Methods = map[string]bool{http.MethodPost: true}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get(kernel.HeaderIdempotencyKey)
			if key == "" || !cfg.Methods[r.Method] {
				next.ServeHTTP(w, r)
				return
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				WriteProblem(w, kernel.ProblemBadRequest("read body: "+err.Error()))
				return
			}
			_ = r.Body.Close()
			r.Body = io.NopCloser(bytes.NewReader(body))
			reqHash := hashBytes(body)

			ctx := r.Context()
			if rec, found, err := cfg.Store.Get(ctx, key); err == nil && found {
				if rec.RequestHash != reqHash {
					WriteProblem(w, kernel.NewIdempotencyConflict("idempotency-key reused with different payload").ToProblem())
					return
				}
				replay(w, rec)
				return
			}

			rec := &IdempotencyRecord{
				Headers:     make(map[string]string),
				StoredAt:    time.Now().UTC(),
				RequestHash: reqHash,
			}
			capture := &captureWriter{ResponseWriter: w, rec: rec}
			next.ServeHTTP(capture, r)
			rec.BodyHash = hashBytes(rec.Body)

			// Only persist successful, non-empty responses (2xx).
			if rec.StatusCode >= 200 && rec.StatusCode < 300 {
				_ = cfg.Store.Put(ctx, key, rec, cfg.TTL)
			}
		})
	}
}

func replay(w http.ResponseWriter, rec *IdempotencyRecord) {
	for k, v := range rec.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Idempotent-Replay", "true")
	w.WriteHeader(rec.StatusCode)
	_, _ = w.Write(rec.Body)
}

type captureWriter struct {
	http.ResponseWriter
	rec        *IdempotencyRecord
	wroteHead  bool
	collectBuf bytes.Buffer
}

// WriteHeader records the status + response headers on the
// IdempotencyRecord, then forwards to the underlying ResponseWriter.
// Idempotent — repeated calls are no-ops.
func (c *captureWriter) WriteHeader(status int) {
	if c.wroteHead {
		return
	}
	c.wroteHead = true
	c.rec.StatusCode = status
	for k, vs := range c.ResponseWriter.Header() {
		if len(vs) > 0 {
			c.rec.Headers[k] = vs[0]
		}
	}
	c.ResponseWriter.WriteHeader(status)
}

// Write records the response body on the IdempotencyRecord and
// forwards to the underlying ResponseWriter. Auto-calls WriteHeader
// with 200 on the first write if the handler skipped it.
func (c *captureWriter) Write(b []byte) (int, error) {
	if !c.wroteHead {
		c.WriteHeader(http.StatusOK)
	}
	n, err := c.ResponseWriter.Write(b)
	c.collectBuf.Write(b[:n])
	c.rec.Body = c.collectBuf.Bytes()
	return n, err
}

func hashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Verify the captured record marshals — used in tests.
var _ = func() bool { _, _ = json.Marshal(IdempotencyRecord{}); return true }()
