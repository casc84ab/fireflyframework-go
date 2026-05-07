package orchestration

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Node is a single workflow vertex. DependsOn lists the names of nodes
// that must complete before this one runs.
type Node struct {
	Name      string
	DependsOn []string
	Run       func(ctx context.Context) error
}

// Workflow runs a DAG of [Node]s. Independent nodes execute in parallel.
// A failure short-circuits remaining nodes and returns the aggregated
// errors.
type Workflow struct {
	Name  string
	Nodes []Node
}

// Run executes the workflow. Returns the first node error encountered
// (joined with ctx.Err if cancelled).
func (w *Workflow) Run(ctx context.Context) error {
	byName := make(map[string]Node, len(w.Nodes))
	for _, n := range w.Nodes {
		if _, dup := byName[n.Name]; dup {
			return fmt.Errorf("workflow %q: duplicate node %q", w.Name, n.Name)
		}
		byName[n.Name] = n
	}
	for _, n := range w.Nodes {
		for _, dep := range n.DependsOn {
			if _, ok := byName[dep]; !ok {
				return fmt.Errorf("workflow %q: node %q depends on unknown %q", w.Name, n.Name, dep)
			}
		}
	}

	var (
		mu             sync.Mutex
		done           = make(map[string]struct{})
		errs           []error
		runCtx, cancel = context.WithCancel(ctx)
	)
	defer cancel()

	pending := append([]Node(nil), w.Nodes...)
	for len(pending) > 0 {
		var ready []Node
		var stillPending []Node
		mu.Lock()
		for _, n := range pending {
			ok := true
			for _, dep := range n.DependsOn {
				if _, found := done[dep]; !found {
					ok = false
					break
				}
			}
			if ok {
				ready = append(ready, n)
			} else {
				stillPending = append(stillPending, n)
			}
		}
		mu.Unlock()
		if len(ready) == 0 {
			return fmt.Errorf("workflow %q: no progress (dependency cycle?)", w.Name)
		}

		var wg sync.WaitGroup
		for _, n := range ready {
			n := n
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := runCtx.Err(); err != nil {
					mu.Lock()
					errs = append(errs, err)
					mu.Unlock()
					return
				}
				if err := n.Run(runCtx); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("node %q: %w", n.Name, err))
					mu.Unlock()
					cancel()
					return
				}
				mu.Lock()
				done[n.Name] = struct{}{}
				mu.Unlock()
			}()
		}
		wg.Wait()
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		pending = stillPending
	}
	return nil
}
