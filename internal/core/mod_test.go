package core

import "testing"

func TestModLoader(t *testing.T) {
	for _, loader := range []string{LoaderFabric, LoaderQuilt, LoaderForge, LoaderNeoForge} {
		instance := &Instance{Loader: loader}
		got, err := ModLoader(instance)
		if err != nil || got != loader {
			t.Fatalf("ModLoader(%s) = %q, %v", loader, got, err)
		}
	}
	if _, err := ModLoader(&Instance{Loader: LoaderVanilla}); err == nil {
		t.Fatal("vanilla was accepted")
	}
}

func TestCurseLoaderType(t *testing.T) {
	tests := map[string]int{
		LoaderForge:    1,
		LoaderFabric:   4,
		LoaderQuilt:    5,
		LoaderNeoForge: 6,
		LoaderVanilla:  0,
	}
	for loader, want := range tests {
		if got := curseLoaderType(loader); got != want {
			t.Fatalf("curseLoaderType(%s) = %d, want %d", loader, got, want)
		}
	}
}
