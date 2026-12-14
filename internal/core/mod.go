package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	Modrinth    = "modrinth"
	CurseForge  = "curseforge"
	curseGameID = 432 // Minecraft
	curseModID  = 6   // Mods
)

type ModProject struct {
	Provider    string `json:"provider"`
	ID          string `json:"id"`
	Slug        string `json:"slug,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Author      string `json:"author,omitempty"`
	Downloads   int64  `json:"downloads"`
}

type ModSearchResult struct {
	Projects []ModProject `json:"projects"`
	Total    int          `json:"total"`
	Offset   int          `json:"offset"`
	Limit    int          `json:"limit"`
}

type InstalledMod struct {
	Filename  string `json:"filename"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Enabled   bool   `json:"enabled"`
	Name      string `json:"name,omitempty"`
	Provider  string `json:"provider,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	VersionID string `json:"version_id,omitempty"`
	Version   string `json:"version,omitempty"`
}

type ModDependency struct {
	ProjectID string `json:"project_id"`
	VersionID string `json:"version_id,omitempty"`
	Required  bool   `json:"required,omitempty"`
}

type ModUpdate struct {
	Filename       string          `json:"filename"`
	Name           string          `json:"name,omitempty"`
	Provider       string          `json:"provider"`
	ProjectID      string          `json:"project_id"`
	VersionID      string          `json:"version_id"`
	CurrentVersion string          `json:"current_version,omitempty"`
	LatestVersion  string          `json:"latest_version,omitempty"`
	Enabled        bool            `json:"enabled"`
	Dependencies   []ModDependency `json:"dependencies,omitempty"`
}

type modFile struct {
	URL      string
	Filename string
	SHA1     string
	Size     int64
}

type modVersion struct {
	ID           string
	Provider     string
	ProjectID    string
	Name         string
	Version      string
	File         modFile
	Dependencies []ModDependency
}

func (c *Client) getModJSON(ctx context.Context, rawURL string, headers map[string]string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, compactBody(data))
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	return nil
}

// ModLoader returns the Modrinth/CurseForge loader name for an instance.
func ModLoader(instance *Instance) (string, error) {
	switch instance.Loader {
	case LoaderFabric, LoaderQuilt, LoaderForge, LoaderNeoForge:
		return instance.Loader, nil
	default:
		return "", fmt.Errorf("Vanilla instances cannot load mods")
	}
}

func (c *Client) SearchMods(ctx context.Context, instance *Instance, provider, query string, offset, limit int) (ModSearchResult, error) {
	loader, err := ModLoader(instance)
	if err != nil {
		return ModSearchResult{}, err
	}
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	switch strings.ToLower(provider) {
	case Modrinth, "":
		return c.searchModrinth(ctx, query, instance.Version, loader, offset, limit)
	case CurseForge:
		return c.searchCurseForge(ctx, query, instance.Version, loader, offset, limit)
	default:
		return ModSearchResult{}, fmt.Errorf("unknown mod provider: %s", provider)
	}
}

func (c *Client) searchModrinth(ctx context.Context, query, gameVersion, loader string, offset, limit int) (ModSearchResult, error) {
	facets, err := json.Marshal([][]string{
		{"project_type:mod"},
		{"versions:" + gameVersion},
		{"categories:" + loader},
	})
	if err != nil {
		return ModSearchResult{}, err
	}
	values := url.Values{
		"query":  {query},
		"offset": {strconv.Itoa(offset)},
		"limit":  {strconv.Itoa(limit)},
		"index":  {"relevance"},
		"facets": {string(facets)},
	}
	var response struct {
		TotalHits int `json:"total_hits"`
		Hits      []struct {
			ProjectID   string `json:"project_id"`
			Slug        string `json:"slug"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Author      string `json:"author"`
			Downloads   int64  `json:"downloads"`
		} `json:"hits"`
	}
	if err := c.getModJSON(ctx, ModrinthAPIBase+"/search?"+values.Encode(), nil, &response); err != nil {
		return ModSearchResult{}, fmt.Errorf("Modrinth search: %w", err)
	}
	result := ModSearchResult{Total: response.TotalHits, Offset: offset, Limit: limit, Projects: make([]ModProject, 0, len(response.Hits))}
	for _, hit := range response.Hits {
		result.Projects = append(result.Projects, ModProject{
			Provider:    Modrinth,
			ID:          hit.ProjectID,
			Slug:        hit.Slug,
			Name:        hit.Title,
			Description: hit.Description,
			Author:      hit.Author,
			Downloads:   hit.Downloads,
		})
	}
	return result, nil
}

func curseLoaderType(loader string) int {
	switch loader {
	case LoaderForge:
		return 1
	case LoaderFabric:
		return 4
	case LoaderQuilt:
		return 5
	case LoaderNeoForge:
		return 6
	default:
		return 0
	}
}

func (c *Client) curseForgeKey() (string, error) {
	if apiKey := strings.TrimSpace(os.Getenv("AMCL_CURSEFORGE_API_KEY")); apiKey != "" {
		return apiKey, nil
	}
	if DefaultCurseForgeAPIKey != "" {
		return DefaultCurseForgeAPIKey, nil
	}
	return "", fmt.Errorf("CurseForge API key is not configured")
}

func (c *Client) searchCurseForge(ctx context.Context, query, gameVersion, loader string, offset, limit int) (ModSearchResult, error) {
	apiKey, err := c.curseForgeKey()
	if err != nil {
		return ModSearchResult{}, err
	}
	values := url.Values{
		"gameId":        {strconv.Itoa(curseGameID)},
		"classId":       {strconv.Itoa(curseModID)},
		"searchFilter":  {query},
		"gameVersion":   {gameVersion},
		"modLoaderType": {strconv.Itoa(curseLoaderType(loader))},
		"sortField":     {"2"},
		"sortOrder":     {"desc"},
		"index":         {strconv.Itoa(offset)},
		"pageSize":      {strconv.Itoa(limit)},
	}
	var response struct {
		Data []struct {
			ID            int64  `json:"id"`
			Name          string `json:"name"`
			Slug          string `json:"slug"`
			Summary       string `json:"summary"`
			DownloadCount int64  `json:"downloadCount"`
			Authors       []struct {
				Name string `json:"name"`
			} `json:"authors"`
		} `json:"data"`
		Pagination struct {
			TotalCount int `json:"totalCount"`
		} `json:"pagination"`
	}
	headers := map[string]string{"x-api-key": apiKey}
	if err := c.getModJSON(ctx, CurseForgeAPIBase+"/mods/search?"+values.Encode(), headers, &response); err != nil {
		return ModSearchResult{}, fmt.Errorf("CurseForge search: %w", err)
	}
	result := ModSearchResult{Total: response.Pagination.TotalCount, Offset: offset, Limit: limit, Projects: make([]ModProject, 0, len(response.Data))}
	for _, item := range response.Data {
		author := ""
		if len(item.Authors) > 0 {
			author = item.Authors[0].Name
		}
		result.Projects = append(result.Projects, ModProject{
			Provider:    CurseForge,
			ID:          strconv.FormatInt(item.ID, 10),
			Slug:        item.Slug,
			Name:        item.Name,
			Description: item.Summary,
			Author:      author,
			Downloads:   item.DownloadCount,
		})
	}
	return result, nil
}

func (c *Client) modVersion(ctx context.Context, instance *Instance, provider, projectID, versionID string) (modVersion, error) {
	loader, err := ModLoader(instance)
	if err != nil {
		return modVersion{}, err
	}
	switch strings.ToLower(provider) {
	case Modrinth, "":
		return c.modrinthVersion(ctx, projectID, versionID, instance.Version, loader)
	case CurseForge:
		return c.curseForgeVersion(ctx, projectID, versionID, instance.Version, loader)
	default:
		return modVersion{}, fmt.Errorf("unknown mod provider: %s", provider)
	}
}

type modrinthVersionResponse struct {
	ID            string `json:"id"`
	ProjectID     string `json:"project_id"`
	Name          string `json:"name"`
	VersionNumber string `json:"version_number"`
	Files         []struct {
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Primary  bool   `json:"primary"`
		Size     int64  `json:"size"`
		Hashes   struct {
			SHA1 string `json:"sha1"`
		} `json:"hashes"`
	} `json:"files"`
	Dependencies []struct {
		VersionID      string `json:"version_id"`
		ProjectID      string `json:"project_id"`
		DependencyType string `json:"dependency_type"`
	} `json:"dependencies"`
}

func (r modrinthVersionResponse) version() (modVersion, error) {
	if len(r.Files) == 0 {
		return modVersion{}, fmt.Errorf("the Modrinth version has no files")
	}
	selected := r.Files[0]
	for _, file := range r.Files {
		if file.Primary {
			selected = file
			break
		}
	}
	version := r.VersionNumber
	if version == "" {
		version = r.Name
	}
	dependencies := make([]ModDependency, 0, len(r.Dependencies))
	for _, dependency := range r.Dependencies {
		if dependency.DependencyType != "required" || dependency.ProjectID == "" {
			continue
		}
		dependencies = append(dependencies, ModDependency{
			ProjectID: dependency.ProjectID,
			VersionID: dependency.VersionID,
			Required:  true,
		})
	}
	return modVersion{
		ID:           r.ID,
		Provider:     Modrinth,
		ProjectID:    r.ProjectID,
		Name:         r.Name,
		Version:      version,
		Dependencies: dependencies,
		File: modFile{
			URL:      selected.URL,
			Filename: selected.Filename,
			SHA1:     selected.Hashes.SHA1,
			Size:     selected.Size,
		},
	}, nil
}

func (c *Client) modrinthVersion(ctx context.Context, projectID, versionID, gameVersion, loader string) (modVersion, error) {
	loaders, _ := json.Marshal([]string{loader})
	versions, _ := json.Marshal([]string{gameVersion})
	values := url.Values{"loaders": {string(loaders)}, "game_versions": {string(versions)}}
	rawURL := ModrinthAPIBase + "/project/" + url.PathEscape(projectID) + "/version?" + values.Encode()
	var response []modrinthVersionResponse
	if err := c.getModJSON(ctx, rawURL, nil, &response); err != nil {
		return modVersion{}, fmt.Errorf("Modrinth versions: %w", err)
	}
	if len(response) == 0 {
		return modVersion{}, fmt.Errorf("no compatible Modrinth file was found")
	}
	selected := response[0]
	if versionID != "" {
		found := false
		for _, item := range response {
			if item.ID == versionID {
				selected = item
				found = true
				break
			}
		}
		if !found {
			return modVersion{}, fmt.Errorf("Modrinth version %s is not compatible with this instance", versionID)
		}
	}
	return selected.version()
}

func (c *Client) modrinthVersionByHash(ctx context.Context, hash string) (modVersion, error) {
	rawURL := ModrinthAPIBase + "/version_file/" + url.PathEscape(hash) + "?algorithm=sha1"
	var response modrinthVersionResponse
	if err := c.getModJSON(ctx, rawURL, nil, &response); err != nil {
		return modVersion{}, fmt.Errorf("Modrinth version lookup: %w", err)
	}
	return response.version()
}

func (c *Client) curseForgeVersion(ctx context.Context, projectID, versionID, gameVersion, loader string) (modVersion, error) {
	apiKey, err := c.curseForgeKey()
	if err != nil {
		return modVersion{}, err
	}
	values := url.Values{
		"gameVersion":   {gameVersion},
		"modLoaderType": {strconv.Itoa(curseLoaderType(loader))},
		"pageSize":      {"50"},
	}
	rawURL := CurseForgeAPIBase + "/mods/" + url.PathEscape(projectID) + "/files?" + values.Encode()
	var response struct {
		Data []struct {
			ID           int64  `json:"id"`
			FileName     string `json:"fileName"`
			ReleaseType  int    `json:"releaseType"`
			FileDate     string `json:"fileDate"`
			DownloadURL  string `json:"downloadUrl"`
			FileLength   int64  `json:"fileLength"`
			Dependencies []struct {
				ModID        int64 `json:"modId"`
				RelationType int   `json:"relationType"`
			} `json:"dependencies"`
			Hashes []struct {
				Value string `json:"value"`
				Algo  int    `json:"algo"`
			} `json:"hashes"`
		} `json:"data"`
	}
	headers := map[string]string{"x-api-key": apiKey}
	if err := c.getModJSON(ctx, rawURL, headers, &response); err != nil {
		return modVersion{}, fmt.Errorf("CurseForge files: %w", err)
	}
	if len(response.Data) == 0 {
		return modVersion{}, fmt.Errorf("no compatible CurseForge file was found")
	}
	sort.SliceStable(response.Data, func(i, j int) bool {
		return response.Data[i].FileDate > response.Data[j].FileDate
	})
	selected := response.Data[0]
	if versionID != "" {
		found := false
		for _, item := range response.Data {
			if strconv.FormatInt(item.ID, 10) == versionID {
				selected = item
				found = true
				break
			}
		}
		if !found {
			return modVersion{}, fmt.Errorf("CurseForge file %s is not compatible with this instance", versionID)
		}
	} else {
		for _, item := range response.Data {
			if item.ReleaseType == 1 {
				selected = item
				break
			}
		}
	}
	if selected.DownloadURL == "" {
		return modVersion{}, fmt.Errorf("the author disabled third-party downloads for this file")
	}
	sha1 := ""
	for _, hash := range selected.Hashes {
		if hash.Algo == 1 {
			sha1 = hash.Value
			break
		}
	}
	dependencies := make([]ModDependency, 0, len(selected.Dependencies))
	for _, dependency := range selected.Dependencies {
		if dependency.RelationType != 3 || dependency.ModID == 0 {
			continue
		}
		dependencies = append(dependencies, ModDependency{
			ProjectID: strconv.FormatInt(dependency.ModID, 10),
			Required:  true,
		})
	}
	return modVersion{
		ID:           strconv.FormatInt(selected.ID, 10),
		Provider:     CurseForge,
		ProjectID:    projectID,
		Name:         selected.FileName,
		Version:      selected.FileName,
		Dependencies: dependencies,
		File: modFile{
			URL:      selected.DownloadURL,
			Filename: selected.FileName,
			SHA1:     sha1,
			Size:     selected.FileLength,
		},
	}, nil
}

func modFilename(file modFile, projectID string) string {
	filename := path.Base(file.Filename)
	if filename == "" || filename == "." || filename == "/" {
		filename = path.Base(file.URL)
	}
	if filename == "" || filename == "." || filename == "/" {
		filename = "mod-" + safeFilename(projectID) + ".jar"
	}
	return safeFilename(filename)
}

func (c *Client) installModFile(ctx context.Context, instance *Instance, version modVersion, reporter Reporter, replace string) (InstalledMod, error) {
	if instance == nil {
		return InstalledMod{}, fmt.Errorf("instance is empty")
	}
	file := version.File
	if file.URL == "" {
		return InstalledMod{}, fmt.Errorf("the mod file has no download URL")
	}
	if replace == "" {
		if record, ok := c.recordForProject(instance, version.Provider, version.ProjectID); ok {
			replace = record.Filename
		}
	}
	disabled := strings.HasSuffix(strings.ToLower(replace), ".disabled")
	filename := modFilename(file, version.ProjectID)
	if disabled {
		filename += ".disabled"
	}
	modsDir := filepath.Join(instance.GameDir, "mods")
	dest := filepath.Join(modsDir, filename)
	report(reporter, Progress{Stage: "mods", Message: "Downloading " + filename})
	if err := c.downloadOne(ctx, Download{URL: file.URL, SHA1: file.SHA1, Size: file.Size}, dest, "mods", reporter, false); err != nil {
		return InstalledMod{}, err
	}
	if replace != "" {
		if oldPath, err := modPath(instance, replace); err == nil && oldPath != dest {
			_ = os.Remove(oldPath)
		}
	}
	if record, ok := c.recordForProject(instance, version.Provider, version.ProjectID); ok && record.Filename != filename {
		if oldPath, err := modPath(instance, record.Filename); err == nil && oldPath != dest {
			_ = os.Remove(oldPath)
		}
	}
	_ = c.upsertModRecord(instance, modRecord{
		Filename:  filename,
		Name:      version.Name,
		Provider:  version.Provider,
		ProjectID: version.ProjectID,
		VersionID: version.ID,
		Version:   version.Version,
	})
	info, _ := os.Stat(dest)
	size := file.Size
	if info != nil {
		size = info.Size()
	}
	return InstalledMod{
		Filename:  filename,
		Path:      dest,
		Size:      size,
		Enabled:   !disabled,
		Name:      version.Name,
		Provider:  version.Provider,
		ProjectID: version.ProjectID,
		VersionID: version.ID,
		Version:   version.Version,
	}, nil
}

func (c *Client) InstallMod(ctx context.Context, instance *Instance, provider, projectID, versionID string, reporter Reporter) (InstalledMod, error) {
	version, err := c.modVersion(ctx, instance, provider, projectID, versionID)
	if err != nil {
		return InstalledMod{}, err
	}
	return c.installModFile(ctx, instance, version, reporter, "")
}

func (c *Client) UpdateMod(ctx context.Context, instance *Instance, oldFilename, provider, projectID, versionID string, reporter Reporter) (InstalledMod, error) {
	version, err := c.modVersion(ctx, instance, provider, projectID, versionID)
	if err != nil {
		return InstalledMod{}, err
	}
	return c.installModFile(ctx, instance, version, reporter, oldFilename)
}

func (c *Client) InstalledMods(instance *Instance) ([]InstalledMod, error) {
	modsDir := filepath.Join(instance.GameDir, "mods")
	entries, err := os.ReadDir(modsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	records := make(map[string]modRecord)
	for _, record := range c.modRecords(instance) {
		records[record.Filename] = record
	}
	var result []InstalledMod
	for _, entry := range entries {
		name := entry.Name()
		lower := strings.ToLower(name)
		enabled := strings.HasSuffix(lower, ".jar")
		if !enabled && !strings.HasSuffix(lower, ".jar.disabled") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		mod := InstalledMod{
			Filename: name,
			Path:     filepath.Join(modsDir, name),
			Size:     info.Size(),
			Enabled:  enabled,
		}
		if record, ok := records[name]; ok {
			mod.Name = record.Name
			mod.Provider = record.Provider
			mod.ProjectID = record.ProjectID
			mod.VersionID = record.VersionID
			mod.Version = record.Version
		}
		result = append(result, mod)
	}
	sort.Slice(result, func(i, j int) bool {
		left, right := strings.TrimSuffix(result[i].Filename, ".disabled"), strings.TrimSuffix(result[j].Filename, ".disabled")
		if left == right {
			return result[i].Enabled && !result[j].Enabled
		}
		return left < right
	})
	return result, nil
}

func (c *Client) CheckModUpdates(ctx context.Context, instance *Instance) ([]ModUpdate, error) {
	mods, err := c.InstalledMods(instance)
	if err != nil {
		return nil, err
	}
	records := make(map[string]modRecord)
	for _, record := range c.modRecords(instance) {
		records[record.Filename] = record
	}
	checked := make([]*ModUpdate, len(mods))
	_ = parallelDo(ctx, len(mods), 4, func(index int) error {
		checked[index] = c.checkModUpdate(ctx, instance, mods[index], records[mods[index].Filename])
		return nil
	})
	updates := make([]ModUpdate, 0, len(mods))
	for _, update := range checked {
		if update != nil {
			updates = append(updates, *update)
		}
	}
	return updates, nil
}

func (c *Client) checkModUpdate(ctx context.Context, instance *Instance, mod InstalledMod, record modRecord) *ModUpdate {
	if record.Provider == "" || record.ProjectID == "" || record.VersionID == "" {
		if hash, err := fileSHA1(mod.Path); err == nil {
			if version, err := c.modrinthVersionByHash(ctx, hash); err == nil {
				record = modRecord{
					Filename:  mod.Filename,
					Name:      version.Name,
					Provider:  version.Provider,
					ProjectID: version.ProjectID,
					VersionID: version.ID,
					Version:   version.Version,
				}
				_ = c.upsertModRecord(instance, record)
			}
		}
	}
	if record.Provider == "" || record.ProjectID == "" {
		return nil
	}
	latest, err := c.modVersion(ctx, instance, record.Provider, record.ProjectID, "")
	if err != nil || latest.ID == "" || latest.ID == record.VersionID {
		return nil
	}
	name := record.Name
	if name == "" {
		name = latest.Name
	}
	if name == "" {
		name = mod.Filename
	}
	current := record.Version
	if current == "" {
		current = mod.Filename
	}
	latestVersion := latest.Version
	if latestVersion == "" {
		latestVersion = latest.Name
	}
	return &ModUpdate{
		Filename:       mod.Filename,
		Name:           name,
		Provider:       record.Provider,
		ProjectID:      record.ProjectID,
		VersionID:      latest.ID,
		CurrentVersion: current,
		LatestVersion:  latestVersion,
		Enabled:        mod.Enabled,
		Dependencies:   latest.Dependencies,
	}
}

func modPath(instance *Instance, filename string) (string, error) {
	if instance == nil {
		return "", fmt.Errorf("instance is empty")
	}
	filename = filepath.Base(strings.TrimSpace(filename))
	lower := strings.ToLower(filename)
	if filename == "" || filename == "." || filename == ".." {
		return "", fmt.Errorf("invalid mod file name")
	}
	if !strings.HasSuffix(lower, ".jar") && !strings.HasSuffix(lower, ".jar.disabled") {
		return "", fmt.Errorf("not a mod file: %s", filename)
	}
	return filepath.Join(instance.GameDir, "mods", filename), nil
}

func (c *Client) SetModEnabled(instance *Instance, filename string, enabled bool) error {
	source, err := modPath(instance, filename)
	if err != nil {
		return err
	}
	target := source
	if enabled && strings.HasSuffix(strings.ToLower(source), ".jar.disabled") {
		target = strings.TrimSuffix(source, ".disabled")
	}
	if !enabled && strings.HasSuffix(strings.ToLower(source), ".jar") {
		target += ".disabled"
	}
	if source == target {
		return nil
	}
	if _, err := os.Stat(source); err != nil {
		return err
	}
	if err := os.Rename(source, target); err != nil {
		return err
	}
	return c.renameModRecord(instance, filepath.Base(source), filepath.Base(target))
}

func (c *Client) RemoveMod(instance *Instance, filename string) error {
	target, err := modPath(instance, filename)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return err
	}
	_ = c.removeModRecord(instance, filepath.Base(target))
	return nil
}
