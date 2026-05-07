package testkit

import (
	"encoding/json"
	"testing"
)

// MustEncode JSON-encodes v or fails the test.
func MustEncode(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return b
}

// MustDecode JSON-decodes data into target or fails the test.
func MustDecode(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
}
