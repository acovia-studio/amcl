package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type ResolvedVersion struct {
	ID              string
	BaseID          string
	Type            string
	MainClass       string
	Assets          string
	AssetIndex      *AssetIndex
	JavaVersion     *JavaVersion
	Libraries       []Library
	JVMArguments    []Argument
	GameArguments   []Argument
	LegacyArguments string
	Logging         *Logging
	Downloads       map[string]DownloadInfo
	Jar             string
	Chain           []string
}

func (v ResolvedVersion) NativeDir(dataDir string) string {
	return filepath.Join(dataDir, "versions", v.ID, "natives")
}

func (v ResolvedVersion) ClientJar(dataDir string) string {
	jar := v.Jar
	if jar == "" {
		jar = v.BaseID
	}
	return filepath.Join(dataDir, "versions", jar, jar+".jar")
}

func (c *Client) ResolveVersion(ctx context.Context, id string) (*ResolvedVersion, error) {
	chain, err := c.versionChain(ctx, id, nil, 0)
	if err != nil {
		return nil, err
	}
	if len(chain) == 0 {
		return nil, fmt.Errorf("version chain is empty: %s", id)
	}

	resolved := &ResolvedVersion{
		ID:        id,
		BaseID:    chain[0].ID,
		Downloads: make(map[string]DownloadInfo),
		Chain:     make([]string, 0, len(chain)),
	}
	libraryIndex := make(map[string]int)
	for _, version := range chain {
		resolved.Chain = append(resolved.Chain, version.ID)
		if version.Type != "" {
			resolved.Type = version.Type
		}
		if version.MainClass != "" {
			resolved.MainClass = version.MainClass
		}
		if version.Assets != "" {
			resolved.Assets = version.Assets
		}
		if version.AssetIndex != nil {
			resolved.AssetIndex = version.AssetIndex
		}
		if version.JavaVersion != nil {
			resolved.JavaVersion = version.JavaVersion
		}
		if version.Logging != nil {
			resolved.Logging = version.Logging
		}
		if version.Jar != "" {
			resolved.Jar = version.Jar
		}
		if version.MinecraftArguments != "" {
			resolved.LegacyArguments = version.MinecraftArguments
		}
		for _, library := range version.Libraries {
			key := library.Key()
			if index, exists := libraryIndex[key]; exists {
				resolved.Libraries[index] = library
				continue
			}
			libraryIndex[key] = len(resolved.Libraries)
			resolved.Libraries = append(resolved.Libraries, library)
		}
		resolved.JVMArguments = append(resolved.JVMArguments, version.Arguments.JVM...)
		resolved.GameArguments = append(resolved.GameArguments, version.Arguments.Game...)
		for key, value := range version.Downloads {
			resolved.Downloads[key] = value
		}
	}
	if resolved.BaseID == "" {
		resolved.BaseID = id
	}
	if resolved.Assets == "" {
		resolved.Assets = resolved.BaseID
	}
	if resolved.Jar == "" {
		resolved.Jar = resolved.BaseID
	}
	if resolved.Type == "" {
		resolved.Type = "release"
	}
	return resolved, nil
}

func (c *Client) versionChain(ctx context.Context, id string, seen map[string]bool, depth int) ([]*VersionJSON, error) {
	if depth > 16 {
		return nil, fmt.Errorf("version inheritance is too deep: %s", id)
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	if seen[id] {
		return nil, fmt.Errorf("version inheritance loop: %s", id)
	}
	seen[id] = true

	version, err := c.LocalVersionJSON(id)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		version, err = c.GetVersionJSON(ctx, id, false)
		if err != nil {
			return nil, err
		}
	}
	if version.ID == "" {
		version.ID = id
	}

	var chain []*VersionJSON
	if version.InheritsFrom != "" {
		parent, err := c.versionChain(ctx, version.InheritsFrom, seen, depth+1)
		if err != nil {
			return nil, err
		}
		chain = append(chain, parent...)
	}
	chain = append(chain, version)
	return chain, nil
}
