package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"acovia.net/amcl/internal/record"
)

func (c *CLI) versions(ctx context.Context, args []string) error {
	options, err := parseOptions(args, map[string]bool{"--limit": true, "--search": true}, map[string]bool{"--all": true})
	if err != nil {
		return err
	}
	if len(options.args) > 0 {
		return usageError("versions", "[--all] [--limit <n>] [--search <text>]")
	}
	limit := 30
	if options.has("--limit") {
		value, err := strconv.Atoi(options.value("--limit", ""))
		if err != nil || value <= 0 {
			return fmt.Errorf("--limit must be a positive integer")
		}
		limit = value
	}
	search := strings.ToLower(options.value("--search", ""))
	versions, err := c.App.Versions(ctx, options.enabled("--all"))
	if err != nil {
		return err
	}
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "VERSION\tTYPE\tRELEASED")
	count := 0
	for _, version := range versions {
		if search != "" && !strings.Contains(strings.ToLower(version.ID), search) {
			continue
		}
		date := version.ReleaseTime
		if len(date) >= 10 {
			date = date[:10]
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\n", version.ID, version.Type, date)
		count++
		if count >= limit {
			break
		}
	}
	_ = writer.Flush()
	if count == 0 {
		record.Info("no versions matched")
		return nil
	}
	record.Print(builder.String())
	if count >= limit {
		record.Info("showing", count, "versions; use --limit to see more")
	}
	return nil
}

func (c *CLI) loaders(ctx context.Context, args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 2 {
		return usageError("loaders", "<loader> <minecraft-version>")
	}
	loader := strings.ToLower(options.args[0])
	version := options.args[1]
	versions, err := c.App.LoaderVersions(ctx, loader, version)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		record.Info("no versions found")
		return nil
	}
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "VERSION\tFLAGS")
	limit := len(versions)
	if limit > 30 {
		limit = 30
	}
	for _, item := range versions[:limit] {
		flags := ""
		if item.Stable {
			flags = "stable"
		} else {
			flags = "unstable"
		}
		if item.Build > 0 {
			flags += fmt.Sprintf(" build %d", item.Build)
		}
		fmt.Fprintf(writer, "%s\t%s\n", item.Version, flags)
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}

func (c *CLI) latestLoader(ctx context.Context, loader, version string) (string, error) {
	versions, err := c.App.LoaderVersions(ctx, loader, version)
	if err != nil {
		return "", err
	}
	if len(versions) == 0 {
		return "", fmt.Errorf("no %s versions found for %s", loader, version)
	}
	for _, item := range versions {
		if item.Stable {
			return item.Version, nil
		}
	}
	return versions[0].Version, nil
}
