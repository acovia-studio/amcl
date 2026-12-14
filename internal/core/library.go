package core

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

func osName() string {
	if runtime.GOOS == "darwin" {
		return "osx"
	}
	return runtime.GOOS
}

func nativeArch() string {
	if runtime.GOARCH == "386" {
		return "32"
	}
	return "64"
}

// Key identifies a library independently of its version so an inherited
// parent entry can be replaced by the child entry (for example ASM 9.6 in
// vanilla versus ASM 9.10.1 shipped by Fabric).
func (l Library) Key() string {
	name := strings.TrimSpace(l.Name)
	extension := ""
	if at := strings.LastIndex(name, "@"); at >= 0 {
		extension = name[at+1:]
		name = name[:at]
	}
	parts := strings.Split(name, ":")
	if len(parts) < 3 {
		if l.Downloads.Artifact != nil && l.Downloads.Artifact.Path != "" {
			return l.Downloads.Artifact.Path
		}
		return name
	}
	key := parts[0] + ":" + parts[1]
	if len(parts) >= 4 && parts[3] != "" {
		key += ":" + parts[3]
	}
	if extension != "" {
		key += "@" + extension
	}
	return key
}

// MavenPath converts group:artifact:version[:classifier][@ext] to a repo path.
func MavenPath(name string) (string, error) {
	extension := "jar"
	if at := strings.LastIndex(name, "@"); at >= 0 {
		extension = name[at+1:]
		name = name[:at]
	}
	parts := strings.Split(name, ":")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid maven coordinate: %s", name)
	}
	group, artifact, version := parts[0], parts[1], parts[2]
	classifier := ""
	if len(parts) >= 4 {
		classifier = parts[3]
	}
	file := artifact + "-" + version
	if classifier != "" {
		file += "-" + classifier
	}
	file += "." + extension
	return path.Join(strings.ReplaceAll(group, ".", "/"), artifact, version, file), nil
}

func (l Library) ArtifactPath() (string, error) {
	if l.Downloads.Artifact != nil && l.Downloads.Artifact.Path != "" {
		return l.Downloads.Artifact.Path, nil
	}
	return MavenPath(l.Name)
}

func (l Library) ArtifactDownload() (Download, bool) {
	if l.Downloads.Artifact != nil && l.Downloads.Artifact.URL != "" {
		info := l.Downloads.Artifact
		return Download{URL: info.URL, SHA1: info.SHA1, Size: info.Size}, true
	}
	if len(l.Downloads.Classifiers) > 0 && l.Downloads.Artifact == nil {
		return Download{}, false
	}
	artifactPath, err := MavenPath(l.Name)
	if err != nil {
		return Download{}, false
	}
	base := strings.TrimSuffix(l.URL, "/")
	if base == "" {
		base = MojangLibrariesBase
	}
	return Download{URL: base + "/" + artifactPath}, true
}

func (l Library) NativeDownload() (Download, string, bool) {
	osKey := osName()
	template, ok := l.Natives[osKey]
	if !ok || template == "" {
		return Download{}, "", false
	}
	classifier := strings.ReplaceAll(template, "${arch}", nativeArch())
	info, ok := l.Downloads.Classifiers[classifier]
	if !ok {
		// Some metadata uses the arch-less key.
		if value, exists := l.Downloads.Classifiers[template]; exists {
			classifier, info, ok = template, value, true
		}
	}
	if !ok || info.URL == "" {
		return Download{}, "", false
	}
	return Download{URL: info.URL, SHA1: info.SHA1, Size: info.Size}, classifier, true
}

type nativeFile struct {
	classifier string
	dest       string
	library    Library
}

func (c *Client) collectLibraryTasks(resolved *ResolvedVersion, features Features) ([]downloadTask, []nativeFile) {
	librariesRoot := filepath.Join(c.DataDir, "libraries")
	byDest := make(map[string]downloadTask)
	var natives []nativeFile
	var order []string

	for _, library := range resolved.Libraries {
		if !library.Allowed(features) {
			continue
		}
		if download, ok := library.ArtifactDownload(); ok {
			artifactPath, err := library.ArtifactPath()
			if err == nil {
				dest := filepath.Join(librariesRoot, filepath.FromSlash(artifactPath))
				if _, exists := byDest[dest]; !exists {
					order = append(order, dest)
				}
				byDest[dest] = downloadTask{Download: download, Dest: dest}
			}
		}
		if download, classifier, ok := library.NativeDownload(); ok {
			cacheName := classifier + "-" + safeFilename(path.Base(download.URL))
			dest := filepath.Join(c.DataDir, "versions", resolved.ID, "natives-cache", cacheName)
			if _, exists := byDest[dest]; !exists {
				order = append(order, dest)
			}
			byDest[dest] = downloadTask{Download: download, Dest: dest}
			natives = append(natives, nativeFile{classifier: classifier, dest: dest, library: library})
		}
	}

	tasks := make([]downloadTask, 0, len(order))
	for _, dest := range order {
		tasks = append(tasks, byDest[dest])
	}
	return tasks, natives
}

func safeFilename(value string) string {
	value = strings.Map(func(char rune) rune {
		switch char {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '-'
		}
		return char
	}, value)
	if value == "" {
		return "file"
	}
	return value
}

func (c *Client) extractNatives(natives []nativeFile, resolvedID string) error {
	target := filepath.Join(c.DataDir, "versions", resolvedID, "natives")
	if len(natives) == 0 {
		// Modern versions ship natives as ordinary classpath jars. The
		// directory is still passed to java.library.path, so it must exist.
		return os.MkdirAll(target, 0o755)
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}

	for _, item := range natives {
		if _, err := os.Stat(item.dest); err != nil {
			continue
		}
		if err := extractZip(item.dest, target, item.library.Extract); err != nil {
			return fmt.Errorf("extract natives %s: %w", item.dest, err)
		}
	}
	return nil
}

func extractZip(source, target string, extract *Extract) error {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return err
	}
	defer archive.Close()

	excludes := []string{"META-INF/"}
	if extract != nil {
		excludes = append(excludes, extract.Exclude...)
	}

	for _, file := range archive.File {
		name := filepath.ToSlash(file.Name)
		if strings.HasSuffix(name, "/") || name == "" {
			continue
		}
		excluded := false
		for _, prefix := range excludes {
			if strings.HasPrefix(name, prefix) {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}
		dest, err := safeJoin(target, filepath.FromSlash(name))
		if err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		reader, err := file.Open()
		if err != nil {
			return err
		}
		mode := file.Mode()
		if mode == 0 {
			mode = 0o644
		}
		if runtime.GOOS != "windows" {
			mode |= 0o755
		}
		writer, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			_ = reader.Close()
			return err
		}
		_, copyErr := io.Copy(writer, reader)
		_ = reader.Close()
		closeErr := writer.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
