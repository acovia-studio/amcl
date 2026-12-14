package core

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeTestPack(t *testing.T, name string, entries map[string]string) string {
	t.Helper()
	packPath := filepath.Join(t.TempDir(), name)
	file, err := os.Create(packPath)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for path, body := range entries {
		entry, err := writer.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return packPath
}

func TestReadModrinthPack(t *testing.T) {
	pack := writeTestPack(t, "test.mrpack", map[string]string{
		"modrinth.index.json": `{
			"formatVersion": 1,
			"name": "Test Pack",
			"versionId": "1.0.0",
			"files": [{"path":"mods/example.jar","hashes":{"sha1":"abc"},"downloads":["https://example.com/example.jar"],"fileSize":123}],
			"dependencies": {"minecraft":"1.21.4","fabric-loader":"0.20.1"}
		}`,
		"overrides/config/test.txt": "ok",
	})
	info, err := ReadModpack(pack)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != ModpackModrinth || info.Name != "Test Pack" || info.Minecraft != "1.21.4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.Loader != LoaderFabric || info.LoaderVersion != "0.20.1" {
		t.Fatalf("unexpected loader: %s %s", info.Loader, info.LoaderVersion)
	}
	if len(info.Files) != 1 || info.Files[0].Path != "mods/example.jar" || info.Files[0].SHA1 != "abc" {
		t.Fatalf("unexpected files: %+v", info.Files)
	}
}

func TestReadCurseForgePack(t *testing.T) {
	pack := writeTestPack(t, "test.zip", map[string]string{
		"manifest.json": `{
			"minecraft": {"version":"1.21.4","modLoaders":[{"id":"forge-1.21.4-52.0.0","primary":true}]},
			"manifestType": "minecraftModpack",
			"name": "Forge Pack",
			"version": "2.0",
			"files": [{"projectID":123,"fileID":456,"required":true}],
			"overrides": "overrides"
		}`,
		"overrides/config/test.txt": "ok",
	})
	info, err := ReadModpack(pack)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != ModpackCurseForge || info.Name != "Forge Pack" || info.Minecraft != "1.21.4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.Loader != LoaderForge || info.LoaderVersion != "52.0.0" {
		t.Fatalf("unexpected loader: %s %s", info.Loader, info.LoaderVersion)
	}
	if len(info.Files) != 1 || info.Files[0].ProjectID != "123" || info.Files[0].FileID != "456" {
		t.Fatalf("unexpected files: %+v", info.Files)
	}
}

func TestExtractOverridesRejectsTraversal(t *testing.T) {
	pack := writeTestPack(t, "test.mrpack", map[string]string{
		"overrides/config/test.txt":   "ok",
		"overrides/../escaped.txt":    "bad",
		"overrides/nested/inside.txt": "ok",
	})
	gameDir := t.TempDir()
	if err := extractOverrides(pack, gameDir, []string{"overrides/"}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(gameDir, "config", "test.txt")); err != nil || string(data) != "ok" {
		t.Fatalf("config override missing: %v %q", err, data)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(gameDir), "escaped.txt")); !os.IsNotExist(err) {
		t.Fatal("zip traversal escaped the game directory")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "nested", "inside.txt")); err != nil {
		t.Fatal("nested override missing")
	}
}
