package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type VersionManifest struct {
	Versions []VersionSummary `json:"versions"`
}

type VersionSummary struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	ReleaseTime string `json:"releaseTime"`
}

type VersionJSON struct {
	ID                 string                  `json:"id"`
	Type               string                  `json:"type"`
	InheritsFrom       string                  `json:"inheritsFrom,omitempty"`
	MainClass          string                  `json:"mainClass,omitempty"`
	MinecraftArguments string                  `json:"minecraftArguments,omitempty"`
	Arguments          VersionArguments        `json:"arguments"`
	Libraries          []Library               `json:"libraries"`
	Downloads          map[string]DownloadInfo `json:"downloads"`
	AssetIndex         *AssetIndex             `json:"assetIndex,omitempty"`
	Assets             string                  `json:"assets,omitempty"`
	JavaVersion        *JavaVersion            `json:"javaVersion,omitempty"`
	Logging            *Logging                `json:"logging,omitempty"`
	Jar                string                  `json:"jar,omitempty"`
}

type VersionArguments struct {
	Game []Argument `json:"game"`
	JVM  []Argument `json:"jvm"`
}

type Argument struct {
	Values []string
	Rules  []Rule
}

func (a Argument) MarshalJSON() ([]byte, error) {
	if len(a.Rules) == 0 && len(a.Values) == 1 {
		return json.Marshal(a.Values[0])
	}
	var value any = a.Values
	if len(a.Values) == 1 {
		value = a.Values[0]
	}
	return json.Marshal(struct {
		Value any    `json:"value"`
		Rules []Rule `json:"rules,omitempty"`
	}{Value: value, Rules: a.Rules})
}

func (a *Argument) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		a.Values = []string{value}
		return nil
	}
	var raw struct {
		Value json.RawMessage `json:"value"`
		Rules []Rule          `json:"rules"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	a.Rules = raw.Rules
	value := strings.TrimSpace(string(raw.Value))
	if strings.HasPrefix(value, "[") {
		return json.Unmarshal(raw.Value, &a.Values)
	}
	var single string
	if err := json.Unmarshal(raw.Value, &single); err != nil {
		return err
	}
	a.Values = []string{single}
	return nil
}

type Rule struct {
	Action   string          `json:"action"`
	OS       *OSRule         `json:"os,omitempty"`
	Features map[string]bool `json:"features,omitempty"`
}

type OSRule struct {
	Name    string `json:"name,omitempty"`
	Arch    string `json:"arch,omitempty"`
	Version string `json:"version,omitempty"`
}

type Library struct {
	Name      string            `json:"name"`
	Downloads LibraryDownloads  `json:"downloads"`
	Natives   map[string]string `json:"natives,omitempty"`
	Rules     []Rule            `json:"rules,omitempty"`
	Extract   *Extract          `json:"extract,omitempty"`
	URL       string            `json:"url,omitempty"`
}

type LibraryDownloads struct {
	Artifact    *DownloadInfo           `json:"artifact,omitempty"`
	Classifiers map[string]DownloadInfo `json:"classifiers,omitempty"`
}

type DownloadInfo struct {
	Path string `json:"path,omitempty"`
	SHA1 string `json:"sha1,omitempty"`
	Size int64  `json:"size,omitempty"`
	URL  string `json:"url,omitempty"`
}

type Extract struct {
	Exclude []string `json:"exclude,omitempty"`
}

type AssetIndex struct {
	ID             string `json:"id"`
	SHA1           string `json:"sha1"`
	Size           int64  `json:"size"`
	URL            string `json:"url"`
	Virtual        bool   `json:"virtual,omitempty"`
	MapToResources bool   `json:"map_to_resources,omitempty"`
}

type JavaVersion struct {
	MajorVersion int `json:"majorVersion"`
}

type Logging struct {
	Client struct {
		Argument string       `json:"argument"`
		File     DownloadInfo `json:"file"`
	} `json:"client"`
}

func (c *Client) GetVersionManifest(ctx context.Context, force bool) (*VersionManifest, error) {
	path := filepath.Join(c.DataDir, "meta", versionManifest)
	data, err := c.fetchJSON(ctx, VersionManifestURL, path, 10*time.Minute, force)
	if err != nil {
		return nil, fmt.Errorf("fetch the Minecraft version manifest: %w", err)
	}
	var manifest VersionManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse the version manifest: %w", err)
	}
	return &manifest, nil
}

func (c *Client) VersionSummary(ctx context.Context, id string) (VersionSummary, error) {
	manifest, err := c.GetVersionManifest(ctx, false)
	if err != nil {
		return VersionSummary{}, err
	}
	for _, version := range manifest.Versions {
		if version.ID == id {
			return version, nil
		}
	}
	return VersionSummary{}, fmt.Errorf("Minecraft version not found: %s", id)
}

func (c *Client) GetVersionJSON(ctx context.Context, id string, force bool) (*VersionJSON, error) {
	path := filepath.Join(c.DataDir, "versions", id, id+".json")
	if !force {
		if data, err := os.ReadFile(path); err == nil && len(data) > 2 {
			var version VersionJSON
			if json.Unmarshal(data, &version) == nil && version.ID != "" {
				return &version, nil
			}
		}
	}

	summary, err := c.VersionSummary(ctx, id)
	if err != nil {
		return nil, err
	}
	data, err := c.fetchJSON(ctx, summary.URL, "", 0, true)
	if err != nil {
		return nil, fmt.Errorf("fetch version %s: %w", id, err)
	}
	var version VersionJSON
	if err := json.Unmarshal(data, &version); err != nil {
		return nil, fmt.Errorf("parse version %s: %w", id, err)
	}
	if version.ID == "" {
		version.ID = id
	}
	if err := writeFileAtomic(path, data, 0o644); err != nil {
		return nil, err
	}
	return &version, nil
}

func (c *Client) SaveVersionJSON(id string, data []byte) error {
	var check VersionJSON
	if err := json.Unmarshal(data, &check); err != nil {
		return err
	}
	path := filepath.Join(c.DataDir, "versions", id, id+".json")
	return writeFileAtomic(path, data, 0o644)
}

func (c *Client) LocalVersionJSON(id string) (*VersionJSON, error) {
	path := filepath.Join(c.DataDir, "versions", id, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var version VersionJSON
	if err := json.Unmarshal(data, &version); err != nil {
		return nil, err
	}
	return &version, nil
}
