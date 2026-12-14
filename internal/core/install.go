package core

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
)

func (c *Client) Install(ctx context.Context, instance *Instance, reporter Reporter) error {
	return c.install(ctx, instance, reporter, false)
}

// Verify checks that all files exist and downloads only what is missing. It
// skips SHA1 hashing of existing assets, keeping every launch fast.
func (c *Client) Verify(ctx context.Context, instance *Instance, reporter Reporter) error {
	return c.install(ctx, instance, reporter, true)
}

func (c *Client) install(ctx context.Context, instance *Instance, reporter Reporter, quick bool) error {
	if instance == nil {
		return fmt.Errorf("instance is empty")
	}
	instance.Normalize(c.DataDir)

	report(reporter, Progress{Stage: "version", Message: "Fetching Minecraft " + instance.Version})
	if _, err := c.GetVersionJSON(ctx, instance.Version, false); err != nil {
		return err
	}

	var err error
	actualID := instance.Version
	switch instance.Loader {
	case LoaderVanilla:
	case LoaderFabric, LoaderQuilt:
		actualID = instance.ResolvedVersionID()
		if !c.localVersionExists(actualID) {
			metaURL := FabricMetaURL
			if instance.Loader == LoaderQuilt {
				metaURL = QuiltMetaURL
			}
			actualID, err = c.installFabricProfile(ctx, instance, metaURL)
			if err != nil {
				return err
			}
		}
	case LoaderForge, LoaderNeoForge:
		actualID = instance.ResolvedVersionID()
		if !c.localVersionExists(actualID) {
			actualID, err = c.installForge(ctx, instance, reporter)
			if err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown loader: %s", instance.Loader)
	}

	resolved, err := c.ResolveVersion(ctx, actualID)
	if err != nil {
		return fmt.Errorf("parse version %s: %w", actualID, err)
	}
	if resolved.MainClass == "" {
		return fmt.Errorf("version %s has no mainClass", actualID)
	}

	report(reporter, Progress{Stage: "client", Message: "Checking the game client"})
	if err := c.ensureClientJar(ctx, resolved, reporter, quick); err != nil {
		return err
	}

	features := Features{HasQuickPlaysSupport: true}
	tasks, natives := c.collectLibraryTasks(resolved, features)
	report(reporter, Progress{Stage: "libraries", Message: fmt.Sprintf("Checking %d library files", len(tasks))})
	if err := c.downloadMany(ctx, tasks, c.Config().Download.Concurrency, "libraries", reporter, quick); err != nil {
		return fmt.Errorf("download game libraries: %w", err)
	}

	if err := c.ensureLogging(ctx, resolved, reporter, quick); err != nil {
		return err
	}
	if err := c.EnsureAssets(ctx, resolved, instance.GameDir, reporter, quick); err != nil {
		return err
	}

	report(reporter, Progress{Stage: "natives", Message: "Extracting native libraries"})
	if err := c.extractNatives(natives, resolved.ID); err != nil {
		return err
	}

	if err := os.MkdirAll(instance.GameDir, 0o755); err != nil {
		return err
	}
	instance.VersionID = actualID
	instance.Installed = true
	report(reporter, Progress{
		Stage:   "done",
		Message: fmt.Sprintf("%s installed", instance.Name),
		Percent: 100,
	})
	return nil
}

func (c *Client) baseVersionID(id string) (string, error) {
	seen := make(map[string]bool)
	for depth := 0; depth < 16; depth++ {
		if seen[id] {
			return "", fmt.Errorf("version inheritance loop: %s", id)
		}
		seen[id] = true
		version, err := c.LocalVersionJSON(id)
		if err != nil {
			return "", err
		}
		if version.InheritsFrom == "" {
			return id, nil
		}
		id = version.InheritsFrom
	}
	return "", fmt.Errorf("version inheritance is too deep: %s", id)
}

func (c *Client) localVersionExists(id string) bool {
	_, err := c.baseVersionID(id)
	return err == nil
}

func (c *Client) ensureClientJar(ctx context.Context, resolved *ResolvedVersion, reporter Reporter, quick bool) error {
	download, ok := resolved.Downloads["client"]
	if !ok || download.URL == "" {
		return fmt.Errorf("version %s has no client download", resolved.BaseID)
	}
	return c.downloadOne(ctx, Download{URL: download.URL, SHA1: download.SHA1, Size: download.Size}, resolved.ClientJar(c.DataDir), "client", reporter, quick)
}

func (c *Client) ensureLogging(ctx context.Context, resolved *ResolvedVersion, reporter Reporter, quick bool) error {
	if resolved.Logging == nil || resolved.Logging.Client.File.URL == "" {
		return nil
	}
	file := resolved.Logging.Client.File
	dest := LoggingConfigPath(c.DataDir, resolved)
	report(reporter, Progress{Stage: "logging", Message: "Checking the logging configuration"})
	return c.downloadOne(ctx, Download{URL: file.URL, SHA1: file.SHA1, Size: file.Size}, dest, "logging", reporter, quick)
}

func LoggingConfigPath(dataDir string, resolved *ResolvedVersion) string {
	if resolved == nil || resolved.Logging == nil || resolved.Logging.Client.File.URL == "" {
		return ""
	}
	file := resolved.Logging.Client.File
	name := path.Base(file.URL)
	if name == "" || name == "." || name == "/" {
		name = "log4j.xml"
	}
	if len(file.SHA1) >= 12 {
		name = file.SHA1[:12] + "-" + name
	}
	return filepath.Join(dataDir, "assets", "log_configs", safeFilename(name))
}

func (c *Client) Installed(instance *Instance) bool {
	if instance == nil || instance.VersionID == "" {
		return false
	}
	base, err := c.baseVersionID(instance.VersionID)
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(c.DataDir, "versions", base, base+".jar"))
	return err == nil
}
