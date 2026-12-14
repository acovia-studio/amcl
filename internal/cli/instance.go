package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"acovia.net/amcl/internal/core"
	"acovia.net/amcl/internal/record"
)

func (c *CLI) list(args []string) error {
	options, err := parseOptions(args, nil, map[string]bool{"--all": true})
	if err != nil {
		return err
	}
	if len(options.args) > 0 {
		return usageError("list", "[--all]")
	}
	instances := c.App.Store.Instances()
	if len(instances) == 0 {
		record.Info("no instances yet; create one with 'new <name>'")
		return nil
	}
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	if options.has("--all") {
		fmt.Fprintln(writer, "NAME\tVERSION\tLOADER\tMEMORY\tSTATUS\tGAME DIR")
	} else {
		fmt.Fprintln(writer, "NAME\tVERSION\tLOADER\tMEMORY\tSTATUS")
	}
	for _, instance := range instances {
		if options.has("--all") {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\n",
				instance.Name, instance.Version, instance.DisplayLoader(), memoryLabel(instance.MemoryMB),
				c.instanceStatus(instance), instance.GameDir)
		} else {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n",
				instance.Name, instance.Version, instance.DisplayLoader(), memoryLabel(instance.MemoryMB),
				c.instanceStatus(instance))
		}
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}

func (c *CLI) instanceStatus(instance core.Instance) string {
	if c.App.IsRunning(instance.Name) {
		return "running"
	}
	if instance.Installed || c.App.Client.Installed(&instance) {
		return "installed"
	}
	return "not installed"
}

var instanceValueFlags = map[string]bool{
	"--name": true, "--version": true, "--loader": true, "--loader-version": true,
	"--memory": true, "--min-memory": true,
	"--server": true, "--account": true, "--java": true,
}

// create takes the instance name positionally, so it excludes --name.
var instanceCreateValueFlags = flagsWithout(instanceValueFlags, "--name")

func flagsWithout(source map[string]bool, remove ...string) map[string]bool {
	result := make(map[string]bool, len(source))
	for flag := range source {
		result[flag] = true
	}
	for _, flag := range remove {
		delete(result, flag)
	}
	return result
}

var instanceBoolFlags = map[string]bool{"--fullscreen": true, "--windowed": true}

func (c *CLI) applyInstanceOptions(options *options, instance *core.Instance) error {
	if options.has("--name") {
		instance.Name = options.value("--name", instance.Name)
	}
	if options.has("--version") {
		instance.Version = options.value("--version", instance.Version)
	}
	if options.has("--loader") {
		instance.Loader = strings.ToLower(options.value("--loader", instance.Loader))
	}
	if options.has("--loader-version") {
		instance.LoaderVersion = options.value("--loader-version", "")
	}
	if instance.Loader == core.LoaderVanilla {
		instance.LoaderVersion = ""
	}
	memory, err := intOption(options, "--memory", instance.MemoryMB, 0, 0)
	if err != nil {
		return err
	}
	instance.MemoryMB = memory
	minMemory, err := intOption(options, "--min-memory", instance.MinMemoryMB, 0, 0)
	if err != nil {
		return err
	}
	instance.MinMemoryMB = minMemory
	if options.has("--windowed") {
		instance.Fullscreen = false
	} else if options.has("--fullscreen") {
		instance.Fullscreen = true
	}
	if options.has("--server") {
		instance.Server = options.value("--server", "")
	}
	if options.has("--java") {
		instance.JavaPath = options.value("--java", "")
	}
	if options.has("--account") {
		value := options.value("--account", "")
		if value == "" || value == "none" {
			instance.AccountID = ""
			return nil
		}
		account, err := c.App.Store.Account(value)
		if err != nil {
			return err
		}
		instance.AccountID = account.ID
	}
	return nil
}

func intOption(options *options, name string, fallback, min, max int) (int, error) {
	if !options.has(name) {
		return fallback, nil
	}
	value, err := strconv.Atoi(options.value(name, ""))
	if err != nil || value < min || (max > 0 && value > max) {
		if max > 0 {
			return 0, fmt.Errorf("%s must be an integer between %d and %d", name, min, max)
		}
		if min == 0 {
			return 0, fmt.Errorf("%s must be a non-negative integer", name)
		}
		return 0, fmt.Errorf("%s must be an integer of at least %d", name, min)
	}
	return value, nil
}

func (c *CLI) create(ctx context.Context, args []string) error {
	options, err := parseOptions(args, instanceCreateValueFlags, instanceBoolFlags)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("new", "<name> [options]")
	}
	if options.has("--name") {
		return fmt.Errorf("unknown option: %s", "--name")
	}

	instance := core.Instance{
		Name:       options.args[0],
		Version:    options.value("--version", ""),
		Loader:     options.value("--loader", core.LoaderVanilla),
		Fullscreen: true,
	}
	if err := c.applyInstanceOptions(options, &instance); err != nil {
		return err
	}
	if !core.IsLoader(instance.Loader) {
		return fmt.Errorf("unknown loader: %s", instance.Loader)
	}
	if instance.Version == "" {
		versions, err := c.App.Versions(ctx, false)
		if err != nil {
			return err
		}
		if len(versions) == 0 {
			return fmt.Errorf("the version manifest is empty")
		}
		instance.Version = versions[0].ID
		record.Info("version not given, using latest release:", instance.Version)
	}
	if instance.Loader != core.LoaderVanilla && instance.LoaderVersion == "" {
		instance.LoaderVersion, err = c.latestLoader(ctx, instance.Loader, instance.Version)
		if err != nil {
			return err
		}
		record.Info("loader version not given, using:", instance.LoaderVersion)
	}

	created, err := c.App.CreateInstance(instance)
	if err != nil {
		return err
	}
	record.OK("created instance", "'"+created.Name+"'")
	return c.install(ctx, []string{created.Name})
}

func (c *CLI) edit(ctx context.Context, args []string) error {
	options, err := parseOptions(args, instanceValueFlags, instanceBoolFlags)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("edit", "<instance> [options]")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	previousName := instance.Name
	versionChanged := options.has("--version")
	loaderChanged := options.has("--loader")
	if err := c.applyInstanceOptions(options, &instance); err != nil {
		return err
	}
	if (versionChanged || loaderChanged) && instance.Loader != core.LoaderVanilla && !options.has("--loader-version") {
		instance.LoaderVersion, err = c.latestLoader(ctx, instance.Loader, instance.Version)
		if err != nil {
			return err
		}
		record.Info("using latest loader for", instance.Version+":", instance.LoaderVersion)
	}
	if !core.IsLoader(instance.Loader) {
		return fmt.Errorf("unknown loader: %s", instance.Loader)
	}
	updated, err := c.App.UpdateInstance(previousName, instance)
	if err != nil {
		return err
	}
	record.OK("updated instance", "'"+updated.Name+"'")
	if versionChanged || loaderChanged {
		record.Info("the instance must be installed again before launching")
	}
	return nil
}

func (c *CLI) remove(args []string) error {
	options, err := parseOptions(args, nil, map[string]bool{"--files": true, "--yes": true})
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("rm", "<instance> [--files] [--yes]")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	if c.App.IsRunning(instance.Name) {
		return fmt.Errorf("the instance is running")
	}
	if !options.has("--yes") {
		text := "Delete instance '" + instance.Name + "'?"
		if options.has("--files") {
			text += " Its game directory will be removed."
		}
		if !c.confirm(text) {
			record.Info("cancelled")
			return nil
		}
	}
	if err := c.App.DeleteInstance(instance.Name, options.has("--files")); err != nil {
		return err
	}
	record.OK("deleted instance", "'"+instance.Name+"'")
	return nil
}

func (c *CLI) install(ctx context.Context, args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("install", "<instance>")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	record.Info("installing", "'"+instance.Name+"'", instance.Version, instance.DisplayLoader())
	printer := newProgressPrinter()
	installed, err := c.App.InstallDirect(ctx, instance.Name, printer.report)
	printer.done()
	if err != nil {
		return err
	}
	record.OK("installed", "'"+installed.Name+"'")
	return nil
}

func (c *CLI) launch(ctx context.Context, args []string) error {
	options, err := parseOptions(args, map[string]bool{"--account": true}, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("launch", "<instance> [--account <name>]")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	accountID := ""
	if options.has("--account") {
		account, err := c.App.Store.Account(options.value("--account", ""))
		if err != nil {
			return err
		}
		accountID = account.ID
	}
	record.Info("verifying game files")
	printer := newProgressPrinter()
	process, runningInstance, err := c.App.LaunchDirect(ctx, instance.Name, accountID, printer.report, func(line string) {
		printer.done()
		record.Println(line)
	})
	printer.done()
	if err != nil {
		return err
	}
	record.OK("launched", "'"+runningInstance.Name+"'", "at", processStarted(process))
	<-process.Done()
	record.Info("game exited")
	return nil
}

func processStarted(process *core.RunningProcess) string {
	if process == nil {
		return ""
	}
	return process.StartedAt.Format("15:04:05")
}

func (c *CLI) stop(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("stop", "<instance>")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	if err := c.App.StopInstance(instance.Name); err != nil {
		return err
	}
	record.OK("stopping", "'"+instance.Name+"'")
	return nil
}

func (c *CLI) info(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("info", "<instance>")
	}
	instance, err := c.App.Store.Instance(options.args[0])
	if err != nil {
		return err
	}
	status := c.instanceStatus(instance)
	account := "none"
	if instance.AccountID != "" {
		if selected, err := c.App.Store.Account(instance.AccountID); err == nil {
			account = selected.Name
		}
	}
	javaPath := instance.JavaPath
	if javaPath == "" {
		javaPath = "auto"
	}
	record.Println("name:          ", instance.Name)
	record.Println("minecraft:     ", instance.Version)
	record.Println("loader:        ", instance.DisplayLoader())
	record.Println("version id:    ", instance.VersionID)
	record.Println("status:        ", status)
	record.Println("account:       ", account)
	record.Println("java:          ", javaPath)
	record.Println("memory:        ", memoryDetail(instance))
	width, height := instance.WindowSize()
	record.Println("window:        ", fmt.Sprintf("%dx%d", width, height))
	record.Println("server:        ", emptyAs(instance.Server, "none"))
	record.Println("game directory:", instance.GameDir)
	record.Println("created:       ", instance.CreatedAt.Format("2006-01-02 15:04"))
	return nil
}
