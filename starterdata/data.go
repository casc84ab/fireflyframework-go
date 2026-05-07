package starterdata

import (
	"github.com/fireflyframework/fireflyframework-go/startercore"
)

// Data is [startercore.Core]; the consumer composes their own
// repository / DB driver and registers it on the bus or via DI.
type Data struct {
	*startercore.Core
}

// New wires the data starter.
func New(cfg startercore.Config) *Data {
	c := startercore.New(cfg)
	if c.StarterName == "starter-core" {
		c.StarterName = "starter-data"
	}
	return &Data{Core: c}
}
