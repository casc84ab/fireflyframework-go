package starterdata

import (
	"testing"

	"github.com/fireflyframework/fireflyframework-go/startercore"
)

func TestDataWiring(t *testing.T) {
	d := New(startercore.Config{AppName: "svc"})
	if d.Bus == nil {
		t.Fatal("core bus not wired")
	}
	if d.StarterName != "starter-data" {
		t.Fatalf("starter name: %s", d.StarterName)
	}
}
