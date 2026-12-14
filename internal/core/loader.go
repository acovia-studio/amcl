package core

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type LoaderVersion struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
	Build   int    `json:"build,omitempty"`
}

func (c *Client) LoaderVersions(ctx context.Context, loader, minecraftVersion string) ([]LoaderVersion, error) {
	switch strings.ToLower(loader) {
	case LoaderVanilla:
		return []LoaderVersion{{Version: minecraftVersion, Stable: true}}, nil
	case LoaderFabric:
		return c.fabricVersions(ctx, FabricMetaURL, minecraftVersion)
	case LoaderQuilt:
		return c.fabricVersions(ctx, QuiltMetaURL, minecraftVersion)
	case LoaderForge:
		return c.forgeVersions(ctx, minecraftVersion)
	case LoaderNeoForge:
		return c.neoforgeVersions(ctx, minecraftVersion)
	default:
		return nil, fmt.Errorf("unknown loader: %s", loader)
	}
}

func (c *Client) fabricVersions(ctx context.Context, base, minecraftVersion string) ([]LoaderVersion, error) {
	rawURL := base + "/versions/loader/" + minecraftVersion
	data, err := c.fetchJSON(ctx, rawURL, "", 0, true)
	if err != nil {
		return nil, fmt.Errorf("fetch %s loader versions: %w", base, err)
	}
	var items []struct {
		Loader struct {
			Build   int    `json:"build"`
			Version string `json:"version"`
			Stable  bool   `json:"stable"`
		} `json:"loader"`
		// Older meta responses put these fields at the top level.
		Build   int    `json:"build"`
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	result := make([]LoaderVersion, 0, len(items))
	for _, item := range items {
		version := item.Loader.Version
		build := item.Loader.Build
		stable := item.Loader.Stable
		if version == "" {
			version = item.Version
			build = item.Build
			stable = item.Stable
		}
		if version == "" {
			continue
		}
		lower := strings.ToLower(version)
		if !stable && !strings.Contains(lower, "beta") && !strings.Contains(lower, "alpha") {
			stable = true
		}
		result = append(result, LoaderVersion{Version: version, Stable: stable, Build: build})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Stable != result[j].Stable {
			return result[i].Stable
		}
		return compareVersions(result[i].Version, result[j].Version) > 0
	})
	return result, nil
}

func (c *Client) forgeVersions(ctx context.Context, minecraftVersion string) ([]LoaderVersion, error) {
	data, err := c.fetchJSON(ctx, ForgePromotionsURL, "", 0, true)
	if err == nil {
		var promotions struct {
			Promos map[string]string `json:"promos"`
		}
		if json.Unmarshal(data, &promotions) == nil && promotions.Promos != nil {
			seen := make(map[string]bool)
			var result []LoaderVersion
			for _, suffix := range []string{"recommended", "latest"} {
				version := promotions.Promos[minecraftVersion+"-"+suffix]
				if version == "" || seen[version] {
					continue
				}
				seen[version] = true
				result = append(result, LoaderVersion{Version: version, Stable: suffix == "recommended"})
			}
			if len(result) > 0 {
				return result, nil
			}
		}
	}

	metadata, err := c.mavenVersions(ctx, ForgeMetadataURL)
	if err != nil {
		return nil, fmt.Errorf("fetch Forge versions: %w", err)
	}
	prefix := minecraftVersion + "-"
	var result []LoaderVersion
	for _, value := range metadata {
		if strings.HasPrefix(value, prefix) {
			loader := strings.TrimPrefix(value, prefix)
			if loader != "" {
				result = append(result, LoaderVersion{Version: loader, Stable: true})
			}
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return compareVersions(result[i].Version, result[j].Version) > 0
	})
	return result, nil
}

func (c *Client) neoforgeVersions(ctx context.Context, minecraftVersion string) ([]LoaderVersion, error) {
	metadata, err := c.mavenVersions(ctx, NeoForgeMetadataURL)
	if err != nil {
		return nil, fmt.Errorf("fetch NeoForge versions: %w", err)
	}
	prefix := neoforgePrefix(minecraftVersion)
	var result []LoaderVersion
	for _, value := range metadata {
		if strings.HasPrefix(value, prefix) {
			result = append(result, LoaderVersion{Version: value, Stable: !strings.Contains(value, "-beta") && !strings.Contains(value, "-alpha")})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return compareVersions(result[i].Version, result[j].Version) > 0
	})
	return result, nil
}

func neoforgePrefix(minecraftVersion string) string {
	if minecraftVersion == "1.20.1" {
		return "47."
	}
	value := strings.TrimPrefix(minecraftVersion, "1.")
	if value == minecraftVersion {
		return minecraftVersion + "."
	}
	parts := strings.Split(value, ".")
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1] + "."
	}
	return value + "."
}

func (c *Client) mavenVersions(ctx context.Context, rawURL string) ([]string, error) {
	response, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	var metadata struct {
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := xml.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&metadata); err != nil {
		return nil, err
	}
	return metadata.Versions, nil
}

func compareVersions(a, b string) int {
	split := func(value string) []int {
		fields := strings.FieldsFunc(value, func(char rune) bool {
			return char == '.' || char == '-' || char == '+' || char == '_'
		})
		result := make([]int, 0, len(fields))
		for _, field := range fields {
			number := 0
			for _, char := range field {
				if char < '0' || char > '9' {
					break
				}
				number = number*10 + int(char-'0')
			}
			result = append(result, number)
		}
		return result
	}
	left, right := split(a), split(b)
	for index := 0; index < len(left) || index < len(right); index++ {
		var l, r int
		if index < len(left) {
			l = left[index]
		}
		if index < len(right) {
			r = right[index]
		}
		if l != r {
			if l < r {
				return -1
			}
			return 1
		}
	}
	return 0
}

func (c *Client) installFabricProfile(ctx context.Context, inst *Instance, baseURL string) (string, error) {
	rawURL := baseURL + "/versions/loader/" + inst.Version + "/" + inst.LoaderVersion + "/profile/json"
	data, err := c.fetchJSON(ctx, rawURL, "", 0, true)
	if err != nil {
		return "", fmt.Errorf("fetch the %s profile: %w", inst.Loader, err)
	}
	var profile VersionJSON
	if err := json.Unmarshal(data, &profile); err != nil {
		return "", err
	}
	if profile.ID == "" {
		profile.ID = inst.ResolvedVersionID()
	}
	if profile.InheritsFrom == "" {
		profile.InheritsFrom = inst.Version
	}
	// The meta server normally includes both fields, but writing the
	// normalized profile keeps offline resolution correct if it does not.
	normalized, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return "", err
	}
	if err := c.SaveVersionJSON(profile.ID, normalized); err != nil {
		return "", err
	}
	return profile.ID, nil
}

func (c *Client) installForge(ctx context.Context, inst *Instance, reporter Reporter) (string, error) {
	requiredJava := GuessJavaMajor(inst.Version)
	if requiredJava < 8 {
		requiredJava = 8
	}
	java, err := SelectJava(c.JavaPreference(inst.JavaPath), requiredJava)
	if err != nil {
		return "", fmt.Errorf("Installing Forge requires Java: %w", err)
	}

	installerURL := ""
	filename := ""
	switch inst.Loader {
	case LoaderForge:
		filename = fmt.Sprintf("forge-%s-%s-installer.jar", inst.Version, inst.LoaderVersion)
		installerURL = ForgeInstallerURL(inst.Version, inst.LoaderVersion)
	case LoaderNeoForge:
		filename = fmt.Sprintf("neoforge-%s-installer.jar", inst.LoaderVersion)
		installerURL = NeoForgeInstallerURL(inst.LoaderVersion)
	default:
		return "", fmt.Errorf("unsupported installer type: %s", inst.Loader)
	}

	installerDir := filepath.Join(c.DataDir, "meta", "installers")
	installerPath := filepath.Join(installerDir, filename)
	report(reporter, Progress{Stage: "loader", Message: "Downloading " + inst.DisplayLoader()})
	if err := c.downloadOne(ctx, Download{URL: installerURL}, installerPath, "loader", reporter, false); err != nil {
		return "", fmt.Errorf("download installer: %w", err)
	}

	// The Forge installer expects a launcher profile file in the target.
	profilePath := filepath.Join(c.DataDir, "launcher_profiles.json")
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		_ = writeFileAtomic(profilePath, []byte("{\n  \"profiles\": {},\n  \"settings\": {},\n  \"version\": 3\n}\n"), 0o644)
	}

	report(reporter, Progress{Stage: "loader", Message: "Running " + inst.DisplayLoader() + " installer"})
	command := exec.CommandContext(ctx, java.Path, "-jar", installerPath, "--installClient", c.DataDir)
	command.Dir = c.DataDir
	stdout, err := command.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := command.Start(); err != nil {
		return "", fmt.Errorf("start installer: %w", err)
	}
	var outputMu sync.Mutex
	var scanWait sync.WaitGroup
	scanErr := make(chan error, 2)
	lastLine := ""
	lineHandler := func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}
		outputMu.Lock()
		lastLine = line
		report(reporter, Progress{Stage: "loader", Message: line})
		outputMu.Unlock()
	}
	scanWait.Add(2)
	go func() {
		defer scanWait.Done()
		scanErr <- scanOutput(stdout, lineHandler)
	}()
	go func() {
		defer scanWait.Done()
		scanErr <- scanOutput(stderr, lineHandler)
	}()
	waitErr := command.Wait()
	scanWait.Wait()
	close(scanErr)
	for err := range scanErr {
		if err != nil && waitErr == nil {
			waitErr = err
		}
	}
	if waitErr != nil {
		outputMu.Lock()
		finalLine := lastLine
		outputMu.Unlock()
		if finalLine != "" {
			return "", fmt.Errorf("installer failed: %v (%s)", waitErr, finalLine)
		}
		return "", fmt.Errorf("installer failed: %w", waitErr)
	}

	expected := inst.ResolvedVersionID()
	if _, err := os.Stat(filepath.Join(c.DataDir, "versions", expected, expected+".json")); err == nil {
		return expected, nil
	}
	// Some NeoForge builds choose neoforge-<version> as the profile id.
	for _, candidate := range []string{"neoforge-" + inst.LoaderVersion, inst.LoaderVersion} {
		if _, err := os.Stat(filepath.Join(c.DataDir, "versions", candidate, candidate+".json")); err == nil {
			return candidate, nil
		}
	}
	// Last resort: find a version directory created around the installer that
	// mentions the loader.
	entries, _ := os.ReadDir(filepath.Join(c.DataDir, "versions"))
	for _, entry := range entries {
		if !entry.IsDir() || !strings.Contains(strings.ToLower(entry.Name()), inst.Loader) {
			continue
		}
		path := filepath.Join(c.DataDir, "versions", entry.Name(), entry.Name()+".json")
		if info, statErr := os.Stat(path); statErr == nil && time.Since(info.ModTime()) < 30*time.Minute {
			return entry.Name(), nil
		}
	}
	return "", fmt.Errorf("installer finished but no version profile was generated")
}
