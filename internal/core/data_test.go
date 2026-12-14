package core

import (
	"strings"
	"testing"
)

func TestDataURLs(t *testing.T) {
	values := map[string]string{
		"project":           ProjectURL,
		"version manifest":  VersionManifestURL,
		"resources":         MojangResourcesBase,
		"libraries":         MojangLibrariesBase,
		"fabric":            FabricMetaURL,
		"quilt":             QuiltMetaURL,
		"forge promotions":  ForgePromotionsURL,
		"forge maven":       ForgeMavenBase,
		"forge metadata":    ForgeMetadataURL,
		"neoforge maven":    NeoForgeMavenBase,
		"neoforge metadata": NeoForgeMetadataURL,
		"microsoft device":  MicrosoftDeviceCodeURL,
		"microsoft token":   MicrosoftTokenURL,
		"xbox user":         XboxUserAuthURL,
		"xbox xsts":         XboxXSTSURL,
		"minecraft login":   MinecraftLoginURL,
		"minecraft profile": MinecraftProfileURL,
	}
	for name, value := range values {
		if strings.TrimSpace(value) == "" {
			t.Fatalf("%s URL is empty", name)
		}
		if !strings.HasPrefix(value, "https://") {
			t.Fatalf("%s does not use HTTPS: %s", name, value)
		}
	}
	if !strings.Contains(ForgeInstallerURL("1.20.1", "47.2.0"), "forge-1.20.1-47.2.0-installer.jar") {
		t.Fatal("forge installer URL is wrong")
	}
	if !strings.Contains(NeoForgeInstallerURL("21.1.80"), "neoforge-21.1.80-installer.jar") {
		t.Fatal("neoforge installer URL is wrong")
	}
	if !IsMirror("mojang") || !IsMirror("bmclapi") || IsMirror("unknown") {
		t.Fatal("mirror validation is wrong")
	}
}

func TestMirrorURL(t *testing.T) {
	mirror := "bmclapi"
	client := NewClient(t.TempDir(), func() Config {
		config := DefaultConfig()
		config.Download.Mirror = mirror
		return config
	})
	got := client.mirrorURL(VersionManifestURL)
	if !strings.HasPrefix(got, BMCLAPIBase+"/") {
		t.Fatalf("unexpected mirror URL: %s", got)
	}
	mirror = "mojang"
	if got := client.mirrorURL(VersionManifestURL); got != VersionManifestURL {
		t.Fatalf("official URL was rewritten: %s", got)
	}
}
