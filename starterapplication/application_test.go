package starterapplication

import (
	"context"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/startercore"
)

func TestApplicationWiring(t *testing.T) {
	a := New(startercore.Config{AppName: "svc"})
	if a.Plugins == nil {
		t.Fatal("plugin registry not wired")
	}
	if a.Bus == nil || a.Cache == nil {
		t.Fatal("core dependencies not wired")
	}
	if a.StarterName != "starter-application" {
		t.Fatalf("starter name: %s", a.StarterName)
	}
	// Plugin registry start/stop happy path.
	if err := a.Plugins.StartAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := a.Plugins.StopAll(context.Background()); err != nil {
		t.Fatal(err)
	}
}
