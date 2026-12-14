package cli

import (
	"context"

	"acovia.net/amcl/internal/app"
)

// Run opens the interactive CLI when no command is given, or executes one.
func Run(ctx context.Context, application *app.App, args []string) error {
	c := New(application)
	if len(args) == 0 {
		return c.Run(ctx)
	}
	return c.Execute(ctx, args)
}
