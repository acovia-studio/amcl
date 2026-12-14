// Package modes lists the launcher frontends. Add or remove an entry here to
// change which modes are compiled into the binary.
package modes

import (
	"context"

	"acovia.net/amcl/internal/app"
	"acovia.net/amcl/internal/cli"
	"acovia.net/amcl/internal/web"
)

type Mode struct {
	Name    string
	Summary string
	Default bool
	Run     func(ctx context.Context, application *app.App, args []string) error
}

func All() []Mode {
	return []Mode{
		{Name: "web", Summary: "Start the web console", Default: true, Run: web.Run},
		{Name: "cli", Summary: "Open the interactive CLI or run a command", Run: cli.Run},
	}
}

func Default() (Mode, bool) {
	for _, mode := range All() {
		if mode.Default {
			return mode, true
		}
	}
	return Mode{}, false
}

func Find(name string) (Mode, bool) {
	for _, mode := range All() {
		if mode.Name == name {
			return mode, true
		}
	}
	return Mode{}, false
}
