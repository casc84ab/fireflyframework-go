package kernel

import (
	"context"

	"crypto/rand"
	"encoding/hex"
)

// HeaderCorrelationID is the canonical header name used by every Firefly
// runtime — Java, .NET, Go — to propagate the correlation id.
const HeaderCorrelationID = "X-Correlation-Id"

// HeaderIdempotencyKey is the canonical header name for idempotent POSTs.
const HeaderIdempotencyKey = "Idempotency-Key"

type correlationKeyType struct{}

// correlationKey is the [context.Context] key under which the correlation
// id is stored.
var correlationKey correlationKeyType

// WithCorrelationID returns a child context carrying id.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationKey, id)
}

// CorrelationIDFrom extracts the correlation id, returning ("", false)
// when none is present.
func CorrelationIDFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(correlationKey).(string)
	return v, ok && v != ""
}

// NewCorrelationID returns a 32-character hex-encoded random id suitable
// for X-Correlation-Id propagation.
func NewCorrelationID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// rand.Read panics on its own only on truly broken systems —
		// we tolerate the unlikely case by returning an all-zeros id.
		return "00000000000000000000000000000000"
	}
	return hex.EncodeToString(buf[:])
}
