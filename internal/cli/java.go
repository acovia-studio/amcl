package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

func (c *CLI) java() error {
	config := c.App.Store.Config()
	installations := core.DetectJavas(config.JavaPath)
	if len(installations) == 0 {
		record.Warn("no Java installation found")
		return nil
	}
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "MAJOR\tVERSION\tVENDOR\tPATH")
	for _, installation := range installations {
		vendor := installation.Vendor
		if vendor == "" {
			vendor = "-"
		}
		fmt.Fprintf(writer, "%d\t%s\t%s\t%s\n", installation.Major, installation.Version, vendor, installation.Path)
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}
