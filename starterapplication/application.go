package starterapplication

import (
	"github.com/fireflyframework/fireflyframework-go/plugins"
	"github.com/fireflyframework/fireflyframework-go/startercore"
)

// Application is [startercore.Core] + [plugins.Registry].
type Application struct {
	*startercore.Core
	Plugins *plugins.Registry
}

// New wires the application starter.
func New(cfg startercore.Config) *Application {
	c := startercore.New(cfg)
	if c.StarterName == "starter-core" {
		c.StarterName = "starter-application"
	}
	return &Application{Core: c, Plugins: plugins.New()}
}
