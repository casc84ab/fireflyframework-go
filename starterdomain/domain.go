package starterdomain

import (
	"github.com/fireflyframework/fireflyframework-go/eventsourcing"
	"github.com/fireflyframework/fireflyframework-go/startercore"
)

// Domain is [startercore.Core] + EventStore + SnapshotStore + Projections.
type Domain struct {
	*startercore.Core
	Events      eventsourcing.EventStore
	Snapshots   eventsourcing.SnapshotStore
	Projections *eventsourcing.ProjectionRunner
}

// New wires the domain starter with in-memory event stores.
func New(cfg startercore.Config) *Domain {
	c := startercore.New(cfg)
	if c.StarterName == "starter-core" {
		c.StarterName = "starter-domain"
	}
	return &Domain{
		Core:        c,
		Events:      eventsourcing.NewMemoryEventStore(),
		Snapshots:   eventsourcing.NewMemorySnapshotStore(),
		Projections: eventsourcing.NewProjectionRunner(),
	}
}
