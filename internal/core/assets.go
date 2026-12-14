package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type assetIndexFile struct {
	Objects map[string]assetObject `json:"objects"`
}

type assetObject struct {
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

func (c *Client) EnsureAssets(ctx context.Context, resolved *ResolvedVersion, gameDir string, reporter Reporter, quick bool) error {
	index := resolved.AssetIndex
	if index == nil || index.ID == "" {
		return nil
	}

	indexesDir := filepath.Join(c.DataDir, "assets", "indexes")
	indexPath := filepath.Join(indexesDir, index.ID+".json")
	markerPath := filepath.Join(indexesDir, index.ID+".done")
	marker := index.SHA1
	if marker == "" {
		marker = index.ID
	}
	if !quick {
		if data, err := os.ReadFile(markerPath); err == nil && strings.TrimSpace(string(data)) == marker {
			if _, err := os.Stat(indexPath); err == nil {
				return nil
			}
		}
	}

	report(reporter, Progress{Stage: "assets", Message: "Downloading asset index " + index.ID})
	if err := c.downloadOne(ctx, Download{URL: index.URL, SHA1: index.SHA1, Size: index.Size}, indexPath, "assets index", reporter, quick); err != nil {
		return fmt.Errorf("download asset index: %w", err)
	}

	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	var parsed assetIndexFile
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("parse asset index %s: %w", index.ID, err)
	}

	objectsDir := filepath.Join(c.DataDir, "assets", "objects")
	tasks := make([]downloadTask, 0, len(parsed.Objects))
	seen := make(map[string]bool, len(parsed.Objects))
	for _, object := range parsed.Objects {
		if object.Hash == "" || len(object.Hash) < 2 || seen[object.Hash] {
			continue
		}
		seen[object.Hash] = true
		dest := filepath.Join(objectsDir, object.Hash[:2], object.Hash)
		tasks = append(tasks, downloadTask{
			Download: Download{
				URL:  MojangResourcesBase + "/" + object.Hash[:2] + "/" + object.Hash,
				SHA1: object.Hash,
				Size: object.Size,
			},
			Dest: dest,
		})
	}

	if err := c.downloadMany(ctx, tasks, c.Config().Download.Concurrency, "assets", reporter, quick); err != nil {
		return fmt.Errorf("download game assets: %w", err)
	}

	if index.Virtual || index.MapToResources {
		report(reporter, Progress{Stage: "assets", Message: "Preparing legacy assets"})
		targetRoot := filepath.Join(c.DataDir, "assets", "virtual", index.ID)
		if index.MapToResources {
			targetRoot = filepath.Join(gameDir, "resources")
		}
		for name, object := range parsed.Objects {
			source := filepath.Join(objectsDir, object.Hash[:2], object.Hash)
			dest, err := safeJoin(targetRoot, filepath.FromSlash(name))
			if err != nil {
				continue
			}
			if regularFile(dest, object.Size) {
				continue
			}
			if err := copyFile(source, dest, 0o644); err != nil {
				return err
			}
		}
	}

	return writeFileAtomic(markerPath, []byte(marker+"\n"), 0o644)
}
