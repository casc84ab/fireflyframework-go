package webhookscore

import (
	"context"
	"sync"
	"time"

	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
)

// DLQ is the dead-letter queue contract. The default in-memory
// implementation buffers events for inspection; production deployments
// supply a database- or broker-backed implementation.
type DLQ interface {
	Push(ctx context.Context, ev whi.Inbound, err error) error
}

// MemoryDLQ is an in-process DLQ.
type MemoryDLQ struct {
	mu     sync.Mutex
	Events []DLQEntry
}

// DLQEntry is one dead-letter record.
type DLQEntry struct {
	Event whi.Inbound
	Err   string
	Time  time.Time
}

// NewMemoryDLQ returns an empty in-memory DLQ.
func NewMemoryDLQ() *MemoryDLQ { return &MemoryDLQ{} }

// Push implements [DLQ].
func (q *MemoryDLQ) Push(_ context.Context, ev whi.Inbound, err error) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Events = append(q.Events, DLQEntry{Event: ev, Err: err.Error(), Time: time.Now().UTC()})
	return nil
}

// Pipeline is the validate → enrich → dispatch → DLQ chain that runs on
// every inbound webhook.
type Pipeline struct {
	mu         sync.RWMutex
	validators map[string]whi.Validator
	processors map[string][]whi.Processor
	dlq        DLQ
	enrich     func(ev *whi.Inbound)
}

// NewPipeline returns an empty pipeline.
func NewPipeline(dlq DLQ) *Pipeline {
	return &Pipeline{
		validators: make(map[string]whi.Validator),
		processors: make(map[string][]whi.Processor),
		dlq:        dlq,
	}
}

// RegisterValidator installs a validator (one per provider).
func (p *Pipeline) RegisterValidator(v whi.Validator) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.validators[v.Provider()] = v
}

// RegisterProcessor installs a processor (multiple per provider allowed).
func (p *Pipeline) RegisterProcessor(pr whi.Processor) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.processors[pr.Provider()] = append(p.processors[pr.Provider()], pr)
}

// Enrich registers an enrichment hook applied to every event after
// validation and before dispatch.
func (p *Pipeline) Enrich(fn func(ev *whi.Inbound)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.enrich = fn
}

// Validators returns a copy of the registered validator map — used by
// the web layer to look up the right validator per request.
func (p *Pipeline) Validators() map[string]whi.Validator {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make(map[string]whi.Validator, len(p.validators))
	for k, v := range p.validators {
		out[k] = v
	}
	return out
}

// Process runs the pipeline against ev.
func (p *Pipeline) Process(ctx context.Context, ev whi.Inbound) error {
	p.mu.RLock()
	enrich := p.enrich
	procs := append([]whi.Processor(nil), p.processors[ev.Provider]...)
	p.mu.RUnlock()
	if enrich != nil {
		enrich(&ev)
	}
	for _, pr := range procs {
		if err := pr.Process(ctx, ev); err != nil {
			if p.dlq != nil {
				_ = p.dlq.Push(ctx, ev, err)
			}
			return err
		}
	}
	return nil
}
