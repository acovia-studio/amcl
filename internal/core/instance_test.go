package core

import (
	"path/filepath"
	"testing"
)

func TestInstanceAutomaticMemory(t *testing.T) {
	instance := Instance{Name: "Auto", Version: "1.21.4", Loader: LoaderVanilla}
	instance.Normalize(t.TempDir())
	if instance.MemoryMB != 0 || instance.MinMemoryMB != 0 {
		t.Fatalf("automatic memory = %d/%d, want 0/0", instance.MemoryMB, instance.MinMemoryMB)
	}
	if err := ValidateInstance(instance); err != nil {
		t.Fatalf("automatic memory should be valid: %v", err)
	}
	if args := appendMemoryArgs(nil, instance.MinMemoryMB, instance.MemoryMB); len(args) != 0 {
		t.Fatalf("automatic memory added args: %v", args)
	}
}

func TestDefaultWindowSize(t *testing.T) {
	width, height := (Instance{}).WindowSize()
	if width != 960 || height != 540 {
		t.Fatalf("default window = %dx%d, want 960x540", width, height)
	}
	width, height = (Instance{Width: 1280, Height: 720}).WindowSize()
	if width != 1280 || height != 720 {
		t.Fatalf("explicit window = %dx%d", width, height)
	}
}

func TestValidateInstanceName(t *testing.T) {
	for _, name := range []string{"My World", "26.4-fabric", "生存世界", ".hidden"} {
		if err := ValidateInstanceName(name); err != nil {
			t.Fatalf("ValidateInstanceName(%q) = %v", name, err)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", `a\b`, "CON", "name.", "name:bad"} {
		if err := ValidateInstanceName(name); err == nil {
			t.Fatalf("ValidateInstanceName(%q) accepted", name)
		}
	}
}

func TestInstanceDefaultGameDirUsesName(t *testing.T) {
	instance := Instance{Name: "My World", Version: "1.21.4"}
	instance.Normalize("/data")
	want := filepath.Join("/data", "instances", "My World", "minecraft")
	if instance.GameDir != want {
		t.Fatalf("GameDir = %q, want %q", instance.GameDir, want)
	}
}
