package starterdomain

import (
	"context"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/eventsourcing"
	"github.com/fireflyframework/fireflyframework-go/startercore"
)

func TestDomainWiring(t *testing.T) {
	d := New(startercore.Config{AppName: "svc"})
	if d.Events == nil || d.Snapshots == nil || d.Projections == nil {
		t.Fatal("event-sourcing dependencies not wired")
	}
	if d.StarterName != "starter-domain" {
		t.Fatalf("starter name: %s", d.StarterName)
	}
	// Round-trip an event through the wired store.
	a := eventsourcing.AggregateRoot{ID: "u1", Type: "User"}
	a.Raise("UserCreated", []byte(`{}`))
	if err := d.Events.Append(context.Background(), a.ID, 0, a.Uncommitted()); err != nil {
		t.Fatal(err)
	}
}
