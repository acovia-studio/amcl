package app

import (
	"context"
	"fmt"

	"acovia.net/amcl/internal/core"
)

func (a *App) SearchMods(ctx context.Context, instanceName, provider, query string, offset, limit int) (core.ModSearchResult, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return core.ModSearchResult{}, err
	}
	return a.Client.SearchMods(ctx, &instance, provider, query, offset, limit)
}

func (a *App) InstallMod(ctx context.Context, instanceName, provider, projectID, versionID string, reporter core.Reporter) (core.InstalledMod, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return core.InstalledMod{}, err
	}
	return a.Client.InstallMod(ctx, &instance, provider, projectID, versionID, reporter)
}

func (a *App) StartInstallMod(instanceName, provider, projectID, versionID string) (*Job, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	if instance.Loader == "vanilla" {
		return nil, fmt.Errorf("Vanilla instances cannot load mods")
	}
	return a.Jobs.Start("mod", instance.Name, instance.Name, func(ctx context.Context, job *Job) (any, error) {
		job.Update("mods", "Installing mod")
		return a.Client.InstallMod(ctx, &instance, provider, projectID, versionID, job.Report)
	}), nil
}

func (a *App) ModUpdates(ctx context.Context, instanceName string) ([]core.ModUpdate, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	return a.Client.CheckModUpdates(ctx, &instance)
}

func (a *App) StartUpdateMods(instanceName string, updates []core.ModUpdate, dependencies bool) (*Job, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	if instance.Loader == "vanilla" {
		return nil, fmt.Errorf("Vanilla instances cannot load mods")
	}
	if len(updates) == 0 {
		return nil, fmt.Errorf("no mods selected")
	}
	return a.Jobs.Start("mod-update", instance.Name, instance.Name, func(ctx context.Context, job *Job) (any, error) {
		updated := make([]core.InstalledMod, 0, len(updates))
		selected := make(map[string]bool)
		for _, update := range updates {
			label := update.Name
			if label == "" {
				label = update.Filename
			}
			job.Update("mods", "Updating "+label)
			mod, err := a.Client.UpdateMod(ctx, &instance, update.Filename, update.Provider, update.ProjectID, update.VersionID, job.Report)
			if err != nil {
				return nil, err
			}
			updated = append(updated, mod)
			selected[update.Provider+"\n"+update.ProjectID] = true
		}
		if dependencies {
			seen := make(map[string]bool)
			for _, update := range updates {
				for _, dependency := range update.Dependencies {
					if !dependency.Required || dependency.ProjectID == "" {
						continue
					}
					key := update.Provider + "\n" + dependency.ProjectID
					if selected[key] || seen[key] {
						continue
					}
					seen[key] = true
					job.Update("mods", "Installing dependency")
					if _, err := a.Client.InstallMod(ctx, &instance, update.Provider, dependency.ProjectID, dependency.VersionID, job.Report); err != nil {
						return nil, err
					}
				}
			}
		}
		return updated, nil
	}), nil
}

func (a *App) InstalledMods(instanceName string) ([]core.InstalledMod, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	return a.Client.InstalledMods(&instance)
}

func (a *App) SetModEnabled(instanceName, filename string, enabled bool) error {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return err
	}
	return a.Client.SetModEnabled(&instance, filename, enabled)
}

func (a *App) OpenInstanceDir(instanceName string) error {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return err
	}
	return core.OpenFolder(instance.GameDir)
}

func (a *App) RemoveMod(instanceName, filename string) error {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return err
	}
	return a.Client.RemoveMod(&instance, filename)
}
