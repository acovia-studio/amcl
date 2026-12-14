package cli

import (
	"context"
	"fmt"
	"strings"
	"text/tabwriter"

	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

func (c *CLI) mods(ctx context.Context, args []string) error {
	options, err := parseOptions(args, map[string]bool{"--provider": true, "--version": true}, nil)
	if err != nil {
		return err
	}
	if len(options.args) < 2 {
		return fmt.Errorf("usage: mods search <instance> [query] | mods install <instance> <project-id> | mods list <instance>")
	}
	instance, err := c.App.Store.Instance(options.args[1])
	if err != nil {
		return err
	}
	provider := options.value("--provider", core.Modrinth)
	switch options.args[0] {
	case "search":
		query := strings.Join(options.args[2:], " ")
		result, err := c.App.SearchMods(ctx, instance.Name, provider, query, 0, 20)
		if err != nil {
			return err
		}
		if len(result.Projects) == 0 {
			record.Info("no mods found")
			return nil
		}
		var builder strings.Builder
		writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
		fmt.Fprintln(writer, "NAME\tAUTHOR\tDOWNLOADS\tID")
		for _, project := range result.Projects {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", project.Name, emptyAs(project.Author, "—"), humanCount(project.Downloads), project.ID)
		}
		_ = writer.Flush()
		record.Print(builder.String())
	case "install":
		if len(options.args) < 3 {
			return fmt.Errorf("usage: mods install <instance> <project-id>")
		}
		printer := newProgressPrinter()
		mod, err := c.App.InstallMod(ctx, instance.Name, provider, options.args[2], options.value("--version", ""), printer.report)
		printer.done()
		if err != nil {
			return err
		}
		record.OK("installed mod", mod.Filename)
	case "list":
		mods, err := c.App.InstalledMods(instance.Name)
		if err != nil {
			return err
		}
		if len(mods) == 0 {
			record.Info("no mods installed")
			return nil
		}
		var builder strings.Builder
		writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
		fmt.Fprintln(writer, "FILE\tSIZE")
		for _, mod := range mods {
			fmt.Fprintf(writer, "%s\t%s\n", mod.Filename, humanBytes(mod.Size))
		}
		_ = writer.Flush()
		record.Print(builder.String())
	default:
		return fmt.Errorf("unknown mods command: %s", options.args[0])
	}
	return nil
}
