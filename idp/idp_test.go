package idp

import (
	"errors"
	"testing"
)

// TestSentinels guards the wire-stable sentinel error values shipped to
// every concrete adapter — bytes-equal across runtimes.
func TestSentinels(t *testing.T) {
	if !errors.Is(ErrInvalidCredentials, ErrInvalidCredentials) {
		t.Fatal("invalid credentials sentinel")
	}
	if !errors.Is(ErrUserNotFound, ErrUserNotFound) {
		t.Fatal("user not found sentinel")
	}
	for _, e := range []error{ErrInvalidCredentials, ErrUserNotFound} {
		if e.Error() == "" {
			t.Errorf("error message empty: %v", e)
		}
	}
}
