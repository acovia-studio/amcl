package core

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ModpackModrinth   = "modrinth"
	ModpackCurseForge = "curseforge"
)

type ModpackFile struct {
	Path      string
	URL       string
	SHA1      string
	Size      int64
	Required  bool
	Provider  string
	ProjectID string
	FileID    string
}

type ModpackInfo struct {
	Format         string
	Name           string
	Version        string
	Minecraft      string
	Loader         string
	LoaderVersion  string
	Files          []ModpackFile
	OverridePrefix []string
}

type mrpackIndex struct {
	FormatVersion int    `json:"formatVersion"`
	Name          string `json:"name"`
	VersionID     string `json:"versionId"`
	Files         []struct {
		Path   string `json:"path"`
		Hashes struct {
			SHA1 string `json:"sha1"`
		} `json:"hashes"`
		Env struct {
			Client string `json:"client"`
			Server string `json:"server"`
		} `json:"env"`
		Downloads []string `json:"downloads"`
		FileSize  int64    `json:"fileSize"`
	} `json:"files"`
	Dependencies map[string]string `json:"dependencies"`
}

type curseManifest struct {
	Minecraft struct {
		Version    string `json:"version"`
		ModLoaders []struct {
			ID      string `json:"id"`
			Primary bool   `json:"primary"`
		} `json:"modLoaders"`
	} `json:"minecraft"`
	ManifestType string `json:"manifestType"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Overrides    string `json:"overrides"`
	Files        []struct {
		ProjectID int64 `json:"projectID"`
		FileID    int64 `json:"fileID"`
		Required  bool  `json:"required"`
	} `json:"files"`
}

func ReadModpack(packPath string) (ModpackInfo, error) {
	reader, err := zip.OpenReader(packPath)
	if err != nil {
		return ModpackInfo{}, fmt.Errorf("open modpack: %w", err)
	}
	defer reader.Close()
	if index := findZipEntry(&reader.Reader, "modrinth.index.json"); index != nil {
		return parseModrinthPack(index)
	}
	if manifest := findZipEntry(&reader.Reader, "manifest.json"); manifest != nil {
		return parseCurseForgePack(manifest)
	}
	return ModpackInfo{}, fmt.Errorf("unsupported modpack: expected modrinth.index.json or manifest.json")
}

func findZipEntry(reader *zip.Reader, name string) *zip.File {
	for _, file := range reader.File {
		if path.Clean(strings.ReplaceAll(file.Name, "\\", "/")) == name {
			return file
		}
	}
	return nil
}

func readZipJSON(file *zip.File, target any) error {
	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	if err := json.NewDecoder(io.LimitReader(reader, 16<<20)).Decode(target); err != nil {
		return fmt.Errorf("parse %s: %w", file.Name, err)
	}
	return nil
}

func parseModrinthPack(file *zip.File) (ModpackInfo, error) {
	var index mrpackIndex
	if err := readZipJSON(file, &index); err != nil {
		return ModpackInfo{}, err
	}
	minecraft := strings.TrimSpace(index.Dependencies["minecraft"])
	if minecraft == "" {
		return ModpackInfo{}, fmt.Errorf("the modpack does not specify a Minecraft version")
	}
	loader, loaderVersion := loaderFromModrinth(index.Dependencies)
	info := ModpackInfo{
		Format:         ModpackModrinth,
		Name:           strings.TrimSpace(index.Name),
		Version:        strings.TrimSpace(index.VersionID),
		Minecraft:      minecraft,
		Loader:         loader,
		LoaderVersion:  loaderVersion,
		OverridePrefix: []string{"overrides/", "client-overrides/"},
	}
	for _, file := range index.Files {
		if file.Env.Client == "unsupported" {
			continue
		}
		download := ""
		if len(file.Downloads) > 0 {
			download = file.Downloads[0]
		}
		if file.Path == "" || download == "" {
			continue
		}
		info.Files = append(info.Files, ModpackFile{
			Path:     file.Path,
			URL:      download,
			SHA1:     file.Hashes.SHA1,
			Size:     file.FileSize,
			Required: true,
			Provider: ModpackModrinth,
		})
	}
	return info, nil
}

func parseCurseForgePack(file *zip.File) (ModpackInfo, error) {
	var manifest curseManifest
	if err := readZipJSON(file, &manifest); err != nil {
		return ModpackInfo{}, err
	}
	minecraft := strings.TrimSpace(manifest.Minecraft.Version)
	if minecraft == "" {
		return ModpackInfo{}, fmt.Errorf("the modpack does not specify a Minecraft version")
	}
	loaderID := ""
	for _, item := range manifest.Minecraft.ModLoaders {
		if item.Primary {
			loaderID = item.ID
			break
		}
		if loaderID == "" {
			loaderID = item.ID
		}
	}
	loader, loaderVersion := loaderFromCurseForge(loaderID, minecraft)
	overrides := strings.Trim(strings.ReplaceAll(manifest.Overrides, "\\", "/"), "/")
	if overrides == "" {
		overrides = "overrides"
	}
	info := ModpackInfo{
		Format:         ModpackCurseForge,
		Name:           strings.TrimSpace(manifest.Name),
		Version:        strings.TrimSpace(manifest.Version),
		Minecraft:      minecraft,
		Loader:         loader,
		LoaderVersion:  loaderVersion,
		OverridePrefix: []string{overrides + "/"},
	}
	for _, file := range manifest.Files {
		if !file.Required || file.ProjectID == 0 || file.FileID == 0 {
			continue
		}
		info.Files = append(info.Files, ModpackFile{
			Provider:  ModpackCurseForge,
			ProjectID: strconv.FormatInt(file.ProjectID, 10),
			FileID:    strconv.FormatInt(file.FileID, 10),
			Required:  true,
		})
	}
	return info, nil
}

func loaderFromModrinth(dependencies map[string]string) (string, string) {
	for _, item := range []struct {
		key    string
		loader string
	}{
		{"fabric-loader", LoaderFabric},
		{"quilt-loader", LoaderQuilt},
		{"forge", LoaderForge},
		{"neoforge", LoaderNeoForge},
	} {
		if version := strings.TrimSpace(dependencies[item.key]); version != "" {
			return item.loader, version
		}
	}
	return LoaderVanilla, ""
}

func loaderFromCurseForge(id, minecraft string) (string, string) {
	parts := strings.SplitN(strings.TrimSpace(id), "-", 2)
	if len(parts) != 2 {
		return LoaderVanilla, ""
	}
	loader := LoaderVanilla
	switch strings.ToLower(parts[0]) {
	case "fabric":
		loader = LoaderFabric
	case "quilt":
		loader = LoaderQuilt
	case "forge":
		loader = LoaderForge
	case "neoforge":
		loader = LoaderNeoForge
	default:
		return LoaderVanilla, ""
	}
	version := parts[1]
	if loader == LoaderForge && strings.HasPrefix(version, minecraft+"-") {
		version = strings.TrimPrefix(version, minecraft+"-")
	}
	return loader, version
}

func (c *Client) ValidateModpack(info ModpackInfo) error {
	if info.Format == ModpackCurseForge && len(info.Files) > 0 {
		_, err := c.curseForgeKey()
		return err
	}
	return nil
}

func (c *Client) FetchModpackSource(ctx context.Context, source, dir string, reporter Reporter) (string, func(), error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return "", nil, fmt.Errorf("modpack source is required")
	}
	lower := strings.ToLower(source)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", nil, err
		}
		tmp, err := os.CreateTemp(dir, "amcl-modpack-*.zip")
		if err != nil {
			return "", nil, err
		}
		name := tmp.Name()
		_ = tmp.Close()
		_ = os.Remove(name)
		if err := c.downloadOne(ctx, Download{URL: source}, name, "modpack", reporter, false); err != nil {
			return "", nil, err
		}
		return name, func() { _ = os.Remove(name) }, nil
	}
	absolute, err := filepath.Abs(source)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", nil, err
	}
	if info.IsDir() {
		return "", nil, fmt.Errorf("modpack source is a directory: %s", absolute)
	}
	return absolute, nil, nil
}

func (c *Client) InstallModpackContents(ctx context.Context, instance *Instance, packPath string, info ModpackInfo, reporter Reporter) error {
	if instance == nil {
		return fmt.Errorf("instance is empty")
	}
	tasks, records, err := c.modpackTasks(ctx, instance, info)
	if err != nil {
		return err
	}
	if len(tasks) > 0 {
		if err := c.downloadMany(ctx, tasks, c.Config().Download.Concurrency, "modpack", reporter, false); err != nil {
			return err
		}
	}
	if err := extractOverrides(packPath, instance.GameDir, info.OverridePrefix); err != nil {
		return err
	}
	for _, record := range records {
		_ = c.upsertModRecord(instance, record)
	}
	return nil
}

func (c *Client) modpackTasks(ctx context.Context, instance *Instance, info ModpackInfo) ([]downloadTask, []modRecord, error) {
	remote := make([]*modFile, len(info.Files))
	if err := parallelDo(ctx, len(info.Files), 8, func(index int) error {
		file := info.Files[index]
		if !file.Required || file.Provider != ModpackCurseForge {
			return nil
		}
		resolved, err := c.curseForgeModpackFile(ctx, file.ProjectID, file.FileID)
		if err != nil {
			return err
		}
		remote[index] = &resolved
		return nil
	}); err != nil {
		return nil, nil, err
	}
	tasks := make([]downloadTask, 0, len(info.Files))
	records := make([]modRecord, 0, len(info.Files))
	for index, file := range info.Files {
		if !file.Required {
			continue
		}
		destination := ""
		filename := ""
		switch file.Provider {
		case ModpackModrinth:
			if file.Path == "" || file.URL == "" {
				continue
			}
			destination, _ = safeJoin(instance.GameDir, filepath.FromSlash(file.Path))
		case ModpackCurseForge:
			resolved := remote[index]
			if resolved == nil {
				continue
			}
			filename = safeFilename(resolved.Filename)
			destination = filepath.Join(instance.GameDir, "mods", filename)
			file.URL = resolved.URL
			file.SHA1 = resolved.SHA1
			file.Size = resolved.Size
			records = append(records, modRecord{
				Filename:  filename,
				Name:      resolved.Filename,
				Provider:  CurseForge,
				ProjectID: file.ProjectID,
				VersionID: file.FileID,
				Version:   resolved.Filename,
			})
		}
		if destination == "" {
			continue
		}
		tasks = append(tasks, downloadTask{Dest: destination, Download: Download{URL: file.URL, SHA1: file.SHA1, Size: file.Size}})
	}
	return tasks, records, nil
}

func (c *Client) curseForgeModpackFile(ctx context.Context, projectID, fileID string) (modFile, error) {
	apiKey, err := c.curseForgeKey()
	if err != nil {
		return modFile{}, err
	}
	rawURL := CurseForgeAPIBase + "/mods/" + url.PathEscape(projectID) + "/files/" + url.PathEscape(fileID)
	var response struct {
		Data struct {
			FileName    string `json:"fileName"`
			DownloadURL string `json:"downloadUrl"`
			FileLength  int64  `json:"fileLength"`
			Hashes      []struct {
				Value string `json:"value"`
				Algo  int    `json:"algo"`
			} `json:"hashes"`
		} `json:"data"`
	}
	if err := c.getModJSON(ctx, rawURL, map[string]string{"x-api-key": apiKey}, &response); err != nil {
		return modFile{}, fmt.Errorf("CurseForge file: %w", err)
	}
	if response.Data.DownloadURL == "" {
		return modFile{}, fmt.Errorf("the author disabled third-party downloads for %s", response.Data.FileName)
	}
	sha1 := ""
	for _, hash := range response.Data.Hashes {
		if hash.Algo == 1 {
			sha1 = hash.Value
			break
		}
	}
	return modFile{
		URL:      response.Data.DownloadURL,
		Filename: response.Data.FileName,
		SHA1:     sha1,
		Size:     response.Data.FileLength,
	}, nil
}

func extractOverrides(packPath, gameDir string, prefixes []string) error {
	reader, err := zip.OpenReader(packPath)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, file := range reader.File {
		name := strings.ReplaceAll(file.Name, "\\", "/")
		relative := ""
		for _, prefix := range prefixes {
			if strings.HasPrefix(name, prefix) {
				relative = strings.TrimPrefix(name, prefix)
				break
			}
		}
		if relative == "" || strings.HasSuffix(name, "/") {
			continue
		}
		destination, err := safeJoin(gameDir, filepath.FromSlash(relative))
		if err != nil {
			continue
		}
		if err := extractZipEntry(file, destination); err != nil {
			return err
		}
	}
	return nil
}

func extractZipEntry(file *zip.File, destination string) error {
	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(destination), "."+filepath.Base(destination)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(name)
	}()
	if _, err := io.Copy(tmp, reader); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if mode := file.Mode().Perm(); mode != 0 {
		_ = os.Chmod(name, mode)
	}
	return replaceFile(name, destination)
}
