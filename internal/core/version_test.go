package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeVersion(t *testing.T, dataDir, id, body string) {
	t.Helper()
	dir := filepath.Join(dataDir, "versions", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolveVersionInheritance(t *testing.T) {
	dataDir := t.TempDir()
	writeVersion(t, dataDir, "1.20.1", `{
		"id":"1.20.1",
		"type":"release",
		"mainClass":"net.minecraft.client.main.Main",
		"arguments":{
			"jvm":["-cp","${classpath}","-Djava.library.path=${natives_directory}"],
			"game":["--username","${auth_player_name}","--version","${version_name}"]
		},
		"libraries":[{"name":"a:b:1"},{"name":"org.ow2.asm:asm:9.6"}],
		"downloads":{"client":{"url":"https://example.invalid/client.jar","sha1":"00","size":1}},
		"assetIndex":{"id":"5","sha1":"00","size":1,"totalSize":1,"url":"https://example.invalid/index.json"},
		"javaVersion":{"component":"java-runtime-gamma","majorVersion":17}
	}`)
	writeVersion(t, dataDir, "fabric-loader-0.15.0-1.20.1", `{
		"id":"fabric-loader-0.15.0-1.20.1",
		"inheritsFrom":"1.20.1",
		"mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient",
		"arguments":{"game":["--fabric"]},
		"libraries":[{"name":"c:d:2"},{"name":"org.ow2.asm:asm:9.10.1"}]
	}`)

	client := NewClient(dataDir, func() Config { return DefaultConfig() })
	resolved, err := client.ResolveVersion(context.Background(), "fabric-loader-0.15.0-1.20.1")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.MainClass != "net.fabricmc.loader.impl.launch.knot.KnotClient" {
		t.Fatalf("unexpected mainClass: %s", resolved.MainClass)
	}
	if resolved.BaseID != "1.20.1" {
		t.Fatalf("unexpected base: %s", resolved.BaseID)
	}
	if len(resolved.Chain) != 2 || resolved.Chain[0] != "1.20.1" {
		t.Fatalf("unexpected chain: %#v", resolved.Chain)
	}
	if len(resolved.Libraries) != 3 {
		t.Fatalf("unexpected libraries: %#v", resolved.Libraries)
	}
	if resolved.Libraries[1].Name != "org.ow2.asm:asm:9.10.1" {
		t.Fatalf("child library did not override the parent: %#v", resolved.Libraries[1])
	}
	if len(resolved.GameArguments) != 5 {
		t.Fatalf("unexpected game arguments: %#v", resolved.GameArguments)
	}
	if resolved.JavaVersion == nil || resolved.JavaVersion.MajorVersion != 17 {
		t.Fatalf("java version was not inherited")
	}
}

func TestResolveVersionCycle(t *testing.T) {
	dataDir := t.TempDir()
	writeVersion(t, dataDir, "a", `{"id":"a","inheritsFrom":"b","mainClass":"A"}`)
	writeVersion(t, dataDir, "b", `{"id":"b","inheritsFrom":"a","mainClass":"B"}`)
	client := NewClient(dataDir, func() Config { return DefaultConfig() })
	if _, err := client.ResolveVersion(context.Background(), "a"); err == nil {
		t.Fatal("cycle was accepted")
	}
}
