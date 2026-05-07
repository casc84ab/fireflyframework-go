package client

import (
	"errors"
	"testing"
)

func TestNonRESTPlaceholders(t *testing.T) {
	if err := NewSOAP("https://x"); !errors.Is(err, ErrTransportNotRegistered) {
		t.Errorf("NewSOAP: %v", err)
	}
	if err := NewGRPC("dns:///x"); !errors.Is(err, ErrTransportNotRegistered) {
		t.Errorf("NewGRPC: %v", err)
	}
	if err := NewWebSocket("wss://x"); !errors.Is(err, ErrTransportNotRegistered) {
		t.Errorf("NewWebSocket: %v", err)
	}
}
