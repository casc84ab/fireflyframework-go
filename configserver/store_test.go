package configserver

import (
	"context"
	"testing"
)

func TestMemoryStoreSoftMiss(t *testing.T) {
	s := NewMemoryStore()
	env, err := s.Lookup(context.Background(), "missing", "dev", "main")
	if err != nil {
		t.Fatal(err)
	}
	if env.Name != "missing" || len(env.Profiles) != 1 || env.Profiles[0] != "dev" {
		t.Fatalf("soft miss shape: %+v", env)
	}
}
