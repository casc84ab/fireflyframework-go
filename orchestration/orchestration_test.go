package orchestration

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSagaCompletes(t *testing.T) {
	var ran []string
	step := func(name string) Step {
		return Step{
			Name:    name,
			Execute: func(_ context.Context) error { ran = append(ran, name); return nil },
		}
	}
	s := Saga{Name: "checkout", Steps: []Step{step("reserve"), step("charge"), step("ship")}}
	out, err := s.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != "completed" || len(out.StepsExecuted) != 3 {
		t.Fatalf("outcome: %+v", out)
	}
	if len(ran) != 3 {
		t.Fatalf("ran: %v", ran)
	}
}

func TestSagaCompensatesOnFailure(t *testing.T) {
	var rollbacks []string
	step := func(name string, fail bool) Step {
		return Step{
			Name: name,
			Execute: func(_ context.Context) error {
				if fail {
					return errors.New("boom")
				}
				return nil
			},
			Compensate: func(_ context.Context) error {
				rollbacks = append(rollbacks, name)
				return nil
			},
		}
	}
	s := Saga{Name: "checkout", Steps: []Step{step("reserve", false), step("charge", false), step("ship", true)}}
	out, err := s.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if out.Status != "compensated" {
		t.Fatalf("status: %s", out.Status)
	}
	// Reverse order: charge, reserve.
	if len(rollbacks) != 2 || rollbacks[0] != "charge" || rollbacks[1] != "reserve" {
		t.Fatalf("rollbacks: %v", rollbacks)
	}
}

func TestSagaCompensationStopOnError(t *testing.T) {
	step := func(name string, compErr error) Step {
		return Step{
			Name:       name,
			Execute:    func(_ context.Context) error { return nil },
			Compensate: func(_ context.Context) error { return compErr },
		}
	}
	failingStep := Step{Name: "trigger", Execute: func(_ context.Context) error { return errors.New("trigger") }}
	s := Saga{
		Name:   "policy",
		Policy: CompensateStopOnError,
		Steps:  []Step{step("a", nil), step("b", errors.New("compensate-fail")), failingStep},
	}
	_, err := s.Run(context.Background())
	if !IsCompensationError(err) {
		t.Fatalf("expected CompensationError: %v", err)
	}
}

func TestWorkflowParallel(t *testing.T) {
	var counter int32
	mk := func(name string, deps ...string) Node {
		return Node{
			Name:      name,
			DependsOn: deps,
			Run: func(_ context.Context) error {
				atomic.AddInt32(&counter, 1)
				return nil
			},
		}
	}
	w := Workflow{Name: "w", Nodes: []Node{mk("a"), mk("b"), mk("c", "a", "b")}}
	if err := w.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&counter) != 3 {
		t.Fatalf("counter: %d", counter)
	}
}

func TestWorkflowFailsFast(t *testing.T) {
	var ran sync.Map
	mk := func(name string, fail bool, deps ...string) Node {
		return Node{
			Name:      name,
			DependsOn: deps,
			Run: func(ctx context.Context) error {
				ran.Store(name, true)
				if fail {
					return errors.New("boom")
				}
				return nil
			},
		}
	}
	w := Workflow{Name: "w", Nodes: []Node{mk("a", true), mk("b", false, "a")}}
	err := w.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := ran.Load("b"); ok {
		t.Fatal("downstream node should not run after upstream failure")
	}
}

func TestTCCSucceedsAndCancels(t *testing.T) {
	var actions []string
	mk := func(name string, tryFail bool) TCCParticipant {
		return TCCParticipant{
			Name: name,
			Try: func(_ context.Context) error {
				actions = append(actions, "try-"+name)
				if tryFail {
					return errors.New("boom")
				}
				return nil
			},
			Confirm: func(_ context.Context) error { actions = append(actions, "confirm-"+name); return nil },
			Cancel:  func(_ context.Context) error { actions = append(actions, "cancel-"+name); return nil },
		}
	}
	t1 := TCC{Name: "happy", Participants: []TCCParticipant{mk("a", false), mk("b", false)}}
	if err := t1.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(actions) != 4 {
		t.Fatalf("actions: %v", actions)
	}

	actions = nil
	t2 := TCC{Name: "fail", Participants: []TCCParticipant{mk("a", false), mk("b", true)}}
	if err := t2.Run(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	// Should have tried both, then cancel-a.
	if len(actions) != 3 || actions[2] != "cancel-a" {
		t.Fatalf("actions: %v", actions)
	}
}
