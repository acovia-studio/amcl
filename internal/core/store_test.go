package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreInstanceLifecycle(t *testing.T) {
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateInstance(Instance{
		Name:     "My World",
		Version:  "1.21.4",
		Loader:   LoaderVanilla,
		MemoryMB: 2048,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(created.GameDir, filepath.Join("instances", "My World")) {
		t.Fatalf("game dir does not include the instance name: %s", created.GameDir)
	}
	if created.VersionID != "1.21.4" {
		t.Fatalf("unexpected version id: %s", created.VersionID)
	}

	if _, err := store.CreateInstance(Instance{Name: "My World", Version: "1.21.4"}); err == nil {
		t.Fatal("duplicate name was accepted")
	}

	if err := store.MarkInstalled(created.Name, created.VersionID); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Instance(created.Name)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Installed || loaded.InstalledAt == nil {
		t.Fatal("installed state was not saved")
	}

	loaded.Version = "1.20.1"
	updated, err := store.UpdateInstance(created.Name, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Installed {
		t.Fatal("changing the version did not clear the installed state")
	}
	if updated.VersionID != "1.20.1" {
		t.Fatalf("unexpected version id after update: %s", updated.VersionID)
	}

	oldRoot := filepath.Join(dataDir, "instances", "My World")
	if err := os.MkdirAll(oldRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	renamed, err := store.UpdateInstance(updated.Name, Instance{
		Name: "Renamed World", Version: updated.Version, Loader: updated.Loader,
		GameDir: updated.GameDir, MemoryMB: updated.MemoryMB,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "instances", "Renamed World")); err != nil {
		t.Fatalf("renamed instance directory: %v", err)
	}
	if _, err := os.Stat(oldRoot); !os.IsNotExist(err) {
		t.Fatalf("old instance directory still exists")
	}
	if !strings.Contains(renamed.GameDir, filepath.Join("instances", "Renamed World")) {
		t.Fatalf("game dir was not remapped: %s", renamed.GameDir)
	}

	if err := store.DeleteInstance(renamed.Name, false); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Instance(renamed.Name); err == nil {
		t.Fatal("instance was not deleted")
	}
}

func TestStoreMigratesLegacyInstanceID(t *testing.T) {
	dataDir := t.TempDir()
	instanceRoot := filepath.Join(dataDir, "instances", "inst_0123456789ab")
	if err := os.MkdirAll(instanceRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"version":1,"instances":[{"id":"inst_0123456789ab","name":"Legacy World","version":"1.21.4","loader":"vanilla","game_dir":"` +
		filepath.Join(instanceRoot, "minecraft") + `"}]}`
	if err := os.WriteFile(filepath.Join(dataDir, "instances.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := store.Instance("Legacy World")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(instance.GameDir, filepath.Join("instances", "Legacy World")) {
		t.Fatalf("legacy game dir was not migrated: %s", instance.GameDir)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "instances", "Legacy World")); err != nil {
		t.Fatalf("migrated instance directory: %v", err)
	}
}

func TestStoreAccounts(t *testing.T) {
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	account, err := NewOfflineAccount("Steve")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.AddAccount(account)
	if err != nil {
		t.Fatal(err)
	}
	if store.DefaultAccountID() != saved.ID {
		t.Fatal("first account was not selected as default")
	}
	second, err := NewOfflineAccount("Alex")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddAccount(second); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDefaultAccount(second.Name); err != nil {
		t.Fatal(err)
	}
	if store.DefaultAccountID() != second.ID {
		t.Fatal("default account was not changed")
	}
	if err := store.DeleteAccount(second.ID); err != nil {
		t.Fatal(err)
	}
	if store.DefaultAccountID() != saved.ID {
		t.Fatal("default account was not reassigned")
	}
}
