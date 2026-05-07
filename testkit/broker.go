package testkit

import (
	"context"
	"sync"
)

// RecordedEvent is the test view of an event handed to [SpyBroker.Publish].
type RecordedEvent struct {
	Topic   string
	Type    string
	Payload []byte
}

// SpyBroker is an EDA-compatible recorder used by tests to assert which
// events a handler emitted. It does NOT fan out to subscribers — see
// [eda.NewInMemory] when you need real fan-out.
type SpyBroker struct {
	mu    sync.Mutex
	Items []RecordedEvent
}

// NewSpyBroker returns an empty SpyBroker.
func NewSpyBroker() *SpyBroker { return &SpyBroker{} }

// Publish records the event. Compatible with the eda.Publisher contract.
type spyEvent struct {
	Topic   string
	Type    string
	Payload []byte
}

// Record stores an event-shaped tuple — call it from your custom test
// publisher closure to bridge into SpyBroker without depending on the
// eda module.
func (s *SpyBroker) Record(_ context.Context, topic, eventType string, payload []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Items = append(s.Items, RecordedEvent{Topic: topic, Type: eventType, Payload: append([]byte(nil), payload...)})
}

// FindByType returns every recorded event whose Type equals eventType.
func (s *SpyBroker) FindByType(eventType string) []RecordedEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedEvent, 0)
	for _, e := range s.Items {
		if e.Type == eventType {
			out = append(out, e)
		}
	}
	return out
}

// Reset clears the recorder.
func (s *SpyBroker) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Items = nil
}

// Len returns the number of recorded events.
func (s *SpyBroker) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.Items)
}

var _ = spyEvent{} // referenced by docs and future callers
