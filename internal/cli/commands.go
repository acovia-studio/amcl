package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"acovia.net/amcl/internal/app"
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
		fmt.Fprintln(writer, "NAME\tVERSION\tLOADER\tMEMORY\tSTATUS\tID\tGAME DIR")
	} else {
		fmt.Fprintln(writer, "NAME\tVERSION\tLOADER\tMEMORY\tSTATUS")
	}
	for _, instance := range instances {
		if options.has("--all") {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%d MiB\t%s\t%s\t%s\n",
				instance.Name, instance.Version, instance.DisplayLoader(), instance.MemoryMB,
				c.instanceStatus(instance), instance.ID, instance.GameDir)
		} else {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%d MiB\t%s\n",
				instance.Name, instance.Version, instance.DisplayLoader(), instance.MemoryMB,
				c.instanceStatus(instance))
		}
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}

func (c *CLI) instanceStatus(instance core.Instance) string {
	if c.App.IsRunning(instance.ID) {
		return "running"
	}
	if instance.Installed || c.App.Client.Installed(&instance) {
		return "installed"
	}
	return "not installed"
}

var instanceValueFlags = map[string]bool{
	"--name": true, "--version": true, "--loader": true, "--loader-version": true,
	"--memory": true, "--min-memory": true, "--width": true, "--height": true,
	"--server": true, "--account": true, "--java": true,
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
	memory, err := intOption(options, "--memory", instance.MemoryMB, 256, 0)
	if err != nil {
		return err
	}
	instance.MemoryMB = memory
	minMemory, err := intOption(options, "--min-memory", instance.MinMemoryMB, 0, 0)
	if err != nil {
		return err
	}
	instance.MinMemoryMB = minMemory
	width, err := intOption(options, "--width", instance.Width, 1, 0)
	if err != nil {
		return err
	}
	instance.Width = width
	height, err := intOption(options, "--height", instance.Height, 1, 0)
	if err != nil {
		return err
	}
	instance.Height = height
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
	options, err := parseOptions(args, instanceValueFlags, instanceBoolFlags)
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
		MemoryMB:   core.DefaultMemoryMB,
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
	record.OK("created instance", "'"+created.Name+"'", "("+created.ID+")")
	return c.install(ctx, []string{created.ID})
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
	updated, err := c.App.UpdateInstance(instance)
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
	if c.App.IsRunning(instance.ID) {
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
	if err := c.App.DeleteInstance(instance.ID, options.has("--files")); err != nil {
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
	installed, err := c.App.InstallDirect(ctx, instance.ID, printer.report)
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
	process, runningInstance, err := c.App.LaunchDirect(ctx, instance.ID, accountID, printer.report, func(line string) {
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
	if err := c.App.StopInstance(instance.ID); err != nil {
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
	record.Println("id:            ", instance.ID)
	record.Println("minecraft:     ", instance.Version)
	record.Println("loader:        ", instance.DisplayLoader())
	record.Println("version id:    ", instance.VersionID)
	record.Println("status:        ", status)
	record.Println("account:       ", account)
	record.Println("java:          ", javaPath)
	record.Println("memory:        ", fmt.Sprintf("%d MiB (min %d MiB)", instance.MemoryMB, instance.MinMemoryMB))
	width, height := instance.WindowSize()
	record.Println("window:        ", fmt.Sprintf("%dx%d", width, height))
	record.Println("server:        ", emptyAs(instance.Server, "none"))
	record.Println("game directory:", instance.GameDir)
	record.Println("created:       ", instance.CreatedAt.Format("2006-01-02 15:04"))
	return nil
}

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
	versions, err := c.App.Versions(ctx, options.has("--all"))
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

func (c *CLI) accounts() error {
	accounts := c.App.Store.Accounts()
	if len(accounts) == 0 {
		record.Info("no accounts yet; use 'login offline <name>' or 'login microsoft'")
		return nil
	}
	defaultID := c.App.Store.DefaultAccountID()
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "\tNAME\tTYPE\tUUID\tSTATUS")
	for _, account := range accounts {
		mark := ""
		if account.ID == defaultID {
			mark = "*"
		}
		status := "ready"
		if account.Expired(time.Now()) {
			status = "token expired"
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", mark, account.Name, account.TypeLabel(), account.UUID, status)
	}
	_ = writer.Flush()
	record.Print(builder.String())
	return nil
}

func (c *CLI) login(ctx context.Context, args []string) error {
	options, err := parseOptions(args, map[string]bool{"--client-id": true}, nil)
	if err != nil {
		return err
	}
	if len(options.args) < 1 {
		return usageError("login", "offline <name> | microsoft [--client-id <id>]")
	}
	switch options.args[0] {
	case "offline":
		return c.loginOffline(options)
	case "microsoft", "msa":
		return c.loginMicrosoft(ctx, options)
	default:
		return fmt.Errorf("unknown login type: %s", options.args[0])
	}
}

func (c *CLI) loginOffline(options *options) error {
	if len(options.args) < 2 {
		return usageError("login offline", "<name>")
	}
	name := strings.Join(options.args[1:], " ")
	account, err := c.App.AddOfflineAccount(name)
	if err != nil {
		return err
	}
	record.OK("added offline account", account.Name, "("+account.UUID+")")
	return nil
}

func (c *CLI) loginMicrosoft(ctx context.Context, options *options) error {
	job, err := c.App.StartMicrosoftLogin(options.value("--client-id", ""))
	if err != nil {
		return err
	}
	record.Info("starting Microsoft device-code login")
	lastMessage := ""
	deviceShown := false
	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()
	for {
		snapshot := job.Snapshot(false)
		if snapshot.DeviceCode != nil && !deviceShown {
			deviceShown = true
			record.Println()
			record.Println("Open:", snapshot.DeviceCode.VerificationURI)
			record.Println("Code:", snapshot.DeviceCode.UserCode)
			record.Println()
		}
		if snapshot.Message != "" && snapshot.Message != lastMessage {
			lastMessage = snapshot.Message
			record.Info(snapshot.Message)
		}
		switch snapshot.Status {
		case "succeeded":
			record.OK("signed in")
			if account, ok := snapshot.Result.(app.AccountView); ok {
				record.Info("account:", account.Name, "("+account.UUID+")")
			}
			return nil
		case "failed", "cancelled":
			if snapshot.Error != "" {
				return fmt.Errorf("%s", snapshot.Error)
			}
			return fmt.Errorf("Microsoft login did not complete")
		}
		select {
		case <-ctx.Done():
			job.Cancel()
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *CLI) logout(args []string) error {
	options, err := parseOptions(args, nil, map[string]bool{"--yes": true})
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("logout", "<account> [--yes]")
	}
	account, err := c.App.Store.Account(options.args[0])
	if err != nil {
		return err
	}
	if !options.has("--yes") && !c.confirm("Remove account '"+account.Name+"'?") {
		record.Info("cancelled")
		return nil
	}
	if err := c.App.Store.DeleteAccount(account.ID); err != nil {
		return err
	}
	record.OK("removed account", account.Name)
	return nil
}

func (c *CLI) use(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) != 1 {
		return usageError("use", "<account>")
	}
	account, err := c.App.Store.Account(options.args[0])
	if err != nil {
		return err
	}
	if err := c.App.Store.SetDefaultAccount(account.ID); err != nil {
		return err
	}
	record.OK("default account:", account.Name)
	return nil
}

func (c *CLI) config(args []string) error {
	if len(args) == 0 {
		data, err := json.MarshalIndent(c.App.Store.Config(), "", "  ")
		if err != nil {
			return err
		}
		record.Println(string(data))
		return nil
	}
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	if len(options.args) == 2 && options.args[0] == "get" {
		return c.getConfig(options.args[1])
	}
	if len(options.args) == 1 && options.args[0] == "get" {
		record.Println("usage: config get <key>")
		return nil
	}
	if len(options.args) < 3 || options.args[0] != "set" {
		return usageError("config", "[get|set <key> <value>]")
	}
	key := strings.ToLower(options.args[1])
	value := strings.Join(options.args[2:], " ")
	config := c.App.Store.Config()
	switch key {
	case "java", "java-path":
		config.JavaPath = value
	case "mirror":
		config.Download.Mirror = value
	case "concurrency":
		number, err := strconv.Atoi(value)
		if err != nil || number <= 0 {
			return fmt.Errorf("concurrency must be a positive integer")
		}
		config.Download.Concurrency = number
	case "retries":
		number, err := strconv.Atoi(value)
		if err != nil || number < 0 {
			return fmt.Errorf("retries must be a non-negative integer")
		}
		config.Download.Retries = number
	case "client-id", "microsoft-client-id":
		config.Auth.ClientID = value
	case "curseforge-key", "curseforge-api-key":
		config.Mods.CurseForgeAPIKey = value
	case "web-address", "address":
		config.Web.Address = value
	case "web-port", "port":
		number, err := strconv.Atoi(value)
		if err != nil || number <= 0 || number > 65535 {
			return fmt.Errorf("port must be between 1 and 65535")
		}
		config.Web.Port = number
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}
	if err := c.App.UpdateConfig(config); err != nil {
		return err
	}
	record.OK("updated", key)
	return nil
}

func (c *CLI) getConfig(key string) error {
	config := c.App.Store.Config()
	switch strings.ToLower(key) {
	case "java", "java-path":
		record.Println(emptyAs(config.JavaPath, "auto"))
	case "mirror":
		record.Println(config.Download.Mirror)
	case "concurrency":
		record.Println(config.Download.Concurrency)
	case "retries":
		record.Println(config.Download.Retries)
	case "client-id", "microsoft-client-id":
		record.Println(emptyAs(config.Auth.ClientID, "not set"))
	case "curseforge-key", "curseforge-api-key":
		record.Println(emptyAs(config.Mods.CurseForgeAPIKey, "not set"))
	case "web-address", "address":
		record.Println(config.Web.Address)
	case "web-port", "port":
		record.Println(config.Web.Port)
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}
	return nil
}

func (c *CLI) where(args []string) error {
	options, err := parseOptions(args, nil, nil)
	if err != nil {
		return err
	}
	record.Println("data:     ", c.App.Store.DataDir())
	if len(options.args) > 0 {
		instance, err := c.App.Store.Instance(options.args[0])
		if err != nil {
			return err
		}
		record.Println("game:     ", instance.GameDir)
	}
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

func emptyAs(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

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
		result, err := c.App.SearchMods(ctx, instance.ID, provider, query, 0, 20)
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
		mod, err := c.App.InstallMod(ctx, instance.ID, provider, options.args[2], options.value("--version", ""), printer.report)
		printer.done()
		if err != nil {
			return err
		}
		record.OK("installed mod", mod.Filename)
	case "list":
		mods, err := c.App.InstalledMods(instance.ID)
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

func humanCount(value int64) string {
	switch {
	case value >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(value)/1_000_000)
	case value >= 1_000:
		return fmt.Sprintf("%.1fk", float64(value)/1_000)
	default:
		return strconv.FormatInt(value, 10)
	}
}
