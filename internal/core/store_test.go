package core

import (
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
	if created.ID == "" {
		t.Fatal("instance id is empty")
	}
	if !strings.Contains(created.GameDir, created.ID) {
		t.Fatalf("game dir does not include the id: %s", created.GameDir)
	}
	if created.VersionID != "1.21.4" {
		t.Fatalf("unexpected version id: %s", created.VersionID)
	}

	if _, err := store.CreateInstance(Instance{Name: "My World", Version: "1.21.4"}); err == nil {
		t.Fatal("duplicate name was accepted")
	}

	if err := store.MarkInstalled(created.ID, created.VersionID); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Instance(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Installed || loaded.InstalledAt == nil {
		t.Fatal("installed state was not saved")
	}

	loaded.Version = "1.20.1"
	updated, err := store.UpdateInstance(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Installed {
		t.Fatal("changing the version did not clear the installed state")
	}
	if updated.VersionID != "1.20.1" {
		t.Fatalf("unexpected version id after update: %s", updated.VersionID)
	}

	if err := store.DeleteInstance(created.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Instance(created.ID); err == nil {
		t.Fatal("instance was not deleted")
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
