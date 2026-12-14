package app

import (
	"context"
	"fmt"
	"os"
	"strings"

	"acovia.net/amcl/internal/core"
)

func (a *App) uniqueInstanceName(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "Modpack"
	}
	runes := []rune(base)
	if len(runes) > 64 {
		base = string(runes[:64])
	}
	used := make(map[string]bool)
	for _, instance := range a.Store.Instances() {
		used[strings.ToLower(instance.Name)] = true
	}
	name := base
	for index := 2; used[strings.ToLower(name)]; index++ {
		suffix := fmt.Sprintf(" (%d)", index)
		trimmed := []rune(base)
		if room := 64 - len([]rune(suffix)); len(trimmed) > room {
			trimmed = trimmed[:room]
		}
		name = string(trimmed) + suffix
	}
	return name
}

func (a *App) ImportModpack(ctx context.Context, source string, cleanup bool, reporter core.Reporter) (core.Instance, error) {
	packPath, removeSource, err := a.Client.FetchModpackSource(ctx, source, os.TempDir(), reporter)
	if err != nil {
		return core.Instance{}, err
	}
	if removeSource != nil {
		defer removeSource()
	}
	if cleanup {
		defer os.Remove(packPath)
	}
	info, err := core.ReadModpack(packPath)
	if err != nil {
		return core.Instance{}, err
	}
	if err := a.Client.ValidateModpack(info); err != nil {
		return core.Instance{}, err
	}
	created, err := a.Store.CreateInstance(core.Instance{
		Name:          a.uniqueInstanceName(info.Name),
		Version:       info.Minecraft,
		Loader:        info.Loader,
		LoaderVersion: info.LoaderVersion,
		Fullscreen:    true,
	})
	if err != nil {
		return core.Instance{}, err
	}
	installed, err := a.installInstance(ctx, created, false, reporter)
	if err != nil {
		_ = a.Store.DeleteInstance(created.Name, true)
		return core.Instance{}, err
	}
	if err := a.Client.InstallModpackContents(ctx, &installed, packPath, info, reporter); err != nil {
		_ = a.Store.DeleteInstance(installed.Name, true)
		return core.Instance{}, err
	}
	return installed, nil
}

func (a *App) StartImportModpack(source string, cleanup bool) (*Job, error) {
	if strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("modpack source is required")
	}
	return a.Jobs.Start("modpack", "Modpack", "", func(ctx context.Context, job *Job) (any, error) {
		instance, err := a.ImportModpack(ctx, source, cleanup, job.Report)
		if err != nil {
			return nil, err
		}
		return a.view(instance), nil
	}), nil
}
