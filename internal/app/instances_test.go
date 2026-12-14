package app

import (
	"testing"

	"acovia.net/amcl/internal/core"
)

func TestUpdateInstanceRejectsCaseOnlyRenameWhileRunning(t *testing.T) {
	store, err := core.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateInstance(core.Instance{Name: "world", Version: "1.21.4", Loader: core.LoaderVanilla})
	if err != nil {
		t.Fatal(err)
	}
	app := New(store)
	app.procs[created.Name] = &core.RunningProcess{}
	if _, err := app.UpdateInstance(created.Name, core.Instance{Name: "World", Version: created.Version, Loader: created.Loader}); err == nil {
		t.Fatal("case-only rename of a running instance was accepted")
	}
}

func TestRenameInstanceUpdatesTarget(t *testing.T) {
	jobs := NewJobs(NewHub())
	jobs.jobs["job"] = &Job{InstanceName: "world", Target: "world"}
	jobs.order = []string{"job"}
	jobs.RenameInstance("world", "World")
	job := jobs.jobs["job"]
	if job.InstanceName != "World" || job.Target != "World" {
		t.Fatalf("job = %q/%q", job.InstanceName, job.Target)
	}
}
