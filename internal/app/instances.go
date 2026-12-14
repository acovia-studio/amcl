package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"acovia.net/amcl/internal/core"
)

func (a *App) InstanceView(name string) (InstanceView, error) {
	instance, err := a.Store.Instance(name)
	if err != nil {
		return InstanceView{}, err
	}
	return a.view(instance), nil
}

func (a *App) CreateInstance(instance core.Instance) (core.Instance, error) {
	return a.Store.CreateInstance(instance)
}

func (a *App) UpdateInstance(previousName string, instance core.Instance) (core.Instance, error) {
	existing, err := a.Store.Instance(previousName)
	if err != nil {
		return core.Instance{}, err
	}
	renamed := existing.Name != strings.TrimSpace(instance.Name)
	if renamed {
		if a.IsRunning(existing.Name) {
			return core.Instance{}, fmt.Errorf("The instance is running and cannot be renamed")
		}
		if a.Jobs.ActiveFor(existing.Name) {
			return core.Instance{}, fmt.Errorf("A task is running and the instance cannot be renamed")
		}
	}
	updated, err := a.Store.UpdateInstance(existing.Name, instance)
	if err != nil {
		return core.Instance{}, err
	}
	if updated.Name != existing.Name {
		a.Jobs.RenameInstance(existing.Name, updated.Name)
	}
	return updated, nil
}

func (a *App) DeleteInstance(name string, deleteFiles bool) error {
	instance, err := a.Store.Instance(name)
	if err != nil {
		return err
	}
	if a.IsRunning(instance.Name) {
		return fmt.Errorf("The instance is running and cannot be deleted")
	}
	return a.Store.DeleteInstance(instance.Name, deleteFiles)
}

func (a *App) StartInstall(instanceName string) (*Job, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	if a.IsRunning(instance.Name) {
		return nil, fmt.Errorf("The instance is running")
	}
	return a.Jobs.Start("install", instance.Name, instance.Name, func(ctx context.Context, job *Job) (any, error) {
		installed, err := a.installInstance(ctx, instance, false, job.Report)
		if err != nil {
			return nil, err
		}
		return a.view(installed), nil
	}), nil
}

func (a *App) StartLaunch(instanceName, accountID string) (*Job, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, err
	}
	if a.IsRunning(instance.Name) {
		return nil, fmt.Errorf("The instance is running")
	}
	account, err := a.SelectAccount(&instance, accountID)
	if err != nil {
		return nil, err
	}
	return a.Jobs.Start("launch", instance.Name, instance.Name, func(ctx context.Context, job *Job) (any, error) {
		job.Update("verify", "Verifying game files")
		verified, err := a.installInstance(ctx, instance, true, job.Report)
		if err != nil {
			return nil, err
		}
		job.Update("launch", "Starting Minecraft")
		guard := newStartupGuard(job.Log)
		process, err := a.Client.Launch(ctx, &verified, &account, guard.Line)
		if err != nil {
			return nil, err
		}
		a.setProcess(verified.Name, process)
		defer a.clearProcess(verified.Name)
		job.Update("running", "Minecraft is running")
		fatal, waitErr := waitForLaunch(process, guard.Fatal())
		if fatal != "" {
			job.Update("failed", fatal)
			return nil, fmt.Errorf("%s", fatal)
		}
		if waitErr != nil {
			if a.stopWasRequested(verified.Name) || ctx.Err() != nil {
				job.Update("stopped", "The game has stopped")
				return nil, nil
			}
			return nil, fmt.Errorf("The game exited with an error: %w", waitErr)
		}
		return a.view(verified), nil
	}), nil
}

// installInstance installs or verifies one instance and records the resulting
// version id, returning the freshly stored instance.
func (a *App) installInstance(ctx context.Context, instance core.Instance, verify bool, reporter core.Reporter) (core.Instance, error) {
	var err error
	if verify {
		err = a.Client.Verify(ctx, &instance, reporter)
	} else {
		err = a.Client.Install(ctx, &instance, reporter)
	}
	if err != nil {
		return core.Instance{}, err
	}
	if err := a.Store.MarkInstalled(instance.Name, instance.VersionID); err != nil {
		return core.Instance{}, err
	}
	return a.Store.Instance(instance.Name)
}

func (a *App) InstallDirect(ctx context.Context, instanceName string, reporter core.Reporter) (core.Instance, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return core.Instance{}, err
	}
	if a.IsRunning(instance.Name) {
		return core.Instance{}, fmt.Errorf("The instance is running")
	}
	return a.installInstance(ctx, instance, false, reporter)
}

func (a *App) LaunchDirect(ctx context.Context, instanceName, accountID string, reporter core.Reporter, onLine func(string)) (*core.RunningProcess, core.Instance, error) {
	instance, err := a.Store.Instance(instanceName)
	if err != nil {
		return nil, core.Instance{}, err
	}
	if a.IsRunning(instance.Name) {
		return nil, instance, fmt.Errorf("The instance is running")
	}
	account, err := a.SelectAccount(&instance, accountID)
	if err != nil {
		return nil, instance, err
	}
	verified, err := a.installInstance(ctx, instance, true, reporter)
	if err != nil {
		return nil, instance, err
	}
	guard := newStartupGuard(onLine)
	process, err := a.Client.Launch(ctx, &verified, &account, guard.Line)
	if err != nil {
		return nil, verified, err
	}
	a.setProcess(verified.Name, process)
	go func() {
		_, _ = waitForLaunch(process, guard.Fatal())
		a.clearProcess(verified.Name)
	}()
	return process, verified, nil
}

func (a *App) StopInstance(name string) error {
	instance, err := a.Store.Instance(name)
	if err != nil {
		return err
	}
	a.mu.Lock()
	process := a.procs[instance.Name]
	if process != nil {
		a.stopRequested[instance.Name] = true
	}
	a.mu.Unlock()
	if process == nil {
		return fmt.Errorf("The instance is not running")
	}
	return process.Stop(6 * time.Second)
}

func (a *App) RunningInstances() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make([]string, 0, len(a.procs))
	for name := range a.procs {
		result = append(result, name)
	}
	return result
}

func (a *App) IsRunning(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.procs[name]
	return ok
}

func (a *App) setProcess(name string, process *core.RunningProcess) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.procs[name] = process
	delete(a.stopRequested, name)
}

func (a *App) clearProcess(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.procs, name)
}

func (a *App) stopWasRequested(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stopRequested[name]
}
