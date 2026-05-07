package plugins

import (
	"context"
	"errors"
	"testing"
)

type stub struct {
	name       string
	startErr   error
	stopErr    error
	started    bool
	stopped    bool
	startCalls int
	stopCalls  int
}

func (s *stub) Name() string { return s.name }
func (s *stub) Start(_ context.Context) error {
	s.startCalls++
	if s.startErr != nil {
		return s.startErr
	}
	s.started = true
	return nil
}
func (s *stub) Stop(_ context.Context) error {
	s.stopCalls++
	if s.stopErr != nil {
		return s.stopErr
	}
	s.stopped = true
	return nil
}

func TestRegistryStartStop(t *testing.T) {
	r := New()
	a, b := &stub{name: "a"}, &stub{name: "b"}
	r.Register(a)
	r.Register(b)
	if err := r.StartAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !a.started || !b.started {
		t.Fatal("plugins not started")
	}
	if err := r.StopAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !a.stopped || !b.stopped {
		t.Fatal("plugins not stopped")
	}
}

func TestRegistryRollbackOnStartFailure(t *testing.T) {
	r := New()
	a, b := &stub{name: "a"}, &stub{name: "b", startErr: errors.New("boom")}
	r.Register(a)
	r.Register(b)
	err := r.StartAll(context.Background())
	if err == nil {
		t.Fatal("expected start failure")
	}
	if !a.stopped {
		t.Fatal("a should be stopped after b's start failed")
	}
}

func TestRegistryReplaceByName(t *testing.T) {
	r := New()
	r.Register(&stub{name: "a"})
	r.Register(&stub{name: "a"})
	if names := r.Names(); len(names) != 1 {
		t.Fatalf("dedup failed: %v", names)
	}
}
