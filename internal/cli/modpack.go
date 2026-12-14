package cli

import (
	"context"
	"strings"

	"acovia.net/amcl/internal/record"
)

func (c *CLI) pack(ctx context.Context, args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 2 || strings.ToLower(options.args[0]) != "install" {
		return usageError("pack", "install <file|url>")
	}
	printer := newProgressPrinter()
	instance, err := c.App.ImportModpack(ctx, options.args[1], false, printer.report)
	printer.done()
	if err != nil {
		return err
	}
	record.OK("installed", "'"+instance.Name+"'", "from modpack")
	return nil
}
