package core

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type JavaInstallation struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Major   int    `json:"major"`
	Vendor  string `json:"vendor,omitempty"`
}

var javaVersionPattern = regexp.MustCompile(`(?i)(?:java|openjdk) version "([^"]+)"`)
var javaGenericVersion = regexp.MustCompile(`(?i)version "([^"]+)"`)

func DetectJavas(preferred string) []JavaInstallation {
	candidates := make([]string, 0, 32)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if !filepath.IsAbs(value) {
			if resolved, err := exec.LookPath(value); err == nil {
				value = resolved
			}
		}
		candidates = append(candidates, value)
	}

	add(preferred)
	if value := os.Getenv("JAVA_HOME"); value != "" {
		add(filepath.Join(value, "bin", javaExecutable()))
	}
	if path, err := exec.LookPath("java"); err == nil {
		add(path)
	}

	patterns := []string{}
	switch runtime.GOOS {
	case "linux":
		patterns = []string{
			"/usr/lib/jvm/*/bin/" + javaExecutable(),
			"/usr/lib64/jvm/*/bin/" + javaExecutable(),
			"/usr/java/*/bin/" + javaExecutable(),
			"/opt/java/*/bin/" + javaExecutable(),
			"/opt/*/bin/" + javaExecutable(),
		}
		if home, err := os.UserHomeDir(); err == nil {
			patterns = append(patterns,
				filepath.Join(home, ".sdkman", "candidates", "java", "*", "bin", javaExecutable()),
				filepath.Join(home, ".jdks", "*", "bin", javaExecutable()),
				filepath.Join(home, ".gradle", "jdks", "*", "*", "bin", javaExecutable()),
				filepath.Join(home, ".local", "share", "amcl", "java", "*", "bin", javaExecutable()),
			)
		}
	case "darwin":
		patterns = []string{
			"/Library/Java/JavaVirtualMachines/*/Contents/Home/bin/" + javaExecutable(),
			"/System/Library/Java/JavaVirtualMachines/*/Contents/Home/bin/" + javaExecutable(),
		}
		if home, err := os.UserHomeDir(); err == nil {
			patterns = append(patterns,
				filepath.Join(home, "Library", "Java", "JavaVirtualMachines", "*", "Contents", "Home", "bin", javaExecutable()),
				filepath.Join(home, ".sdkman", "candidates", "java", "*", "bin", javaExecutable()),
			)
		}
	case "windows":
		for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
			if root == "" {
				continue
			}
			patterns = append(patterns,
				filepath.Join(root, "Java", "*", "bin", javaExecutable()),
				filepath.Join(root, "Eclipse Adoptium", "*", "bin", javaExecutable()),
				filepath.Join(root, "Microsoft", "jdk-*", "bin", javaExecutable()),
				filepath.Join(root, "Programs", "Eclipse Adoptium", "*", "bin", javaExecutable()),
				filepath.Join(root, "Programs", "Microsoft", "jdk-*", "bin", javaExecutable()),
			)
		}
	}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, match := range matches {
			add(match)
		}
	}

	seen := make(map[string]bool)
	installations := make([]JavaInstallation, 0, len(candidates))
	for _, candidate := range candidates {
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		if real, err := filepath.EvalSymlinks(absolute); err == nil {
			absolute = real
		}
		if seen[absolute] {
			continue
		}
		info, err := os.Stat(absolute)
		if err != nil || info.IsDir() {
			continue
		}
		seen[absolute] = true
		installation := inspectJava(absolute)
		if installation.Major > 0 {
			installations = append(installations, installation)
		}
	}

	sort.Slice(installations, func(i, j int) bool {
		if installations[i].Major != installations[j].Major {
			return installations[i].Major < installations[j].Major
		}
		return installations[i].Path < installations[j].Path
	})
	return installations
}

func inspectJava(path string) JavaInstallation {
	installation := JavaInstallation{Path: path}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, path, "-version")
	output, _ := command.CombinedOutput()
	text := string(output)
	matches := javaVersionPattern.FindStringSubmatch(text)
	if len(matches) < 2 {
		matches = javaGenericVersion.FindStringSubmatch(text)
	}
	if len(matches) >= 2 {
		installation.Version = matches[1]
		installation.Major = parseJavaMajor(matches[1])
	}
	if strings.Contains(strings.ToLower(text), "openjdk") {
		installation.Vendor = "OpenJDK"
	}
	if strings.Contains(text, "Microsoft") {
		installation.Vendor = "Microsoft"
	} else if strings.Contains(text, "Temurin") || strings.Contains(text, "Adoptium") {
		installation.Vendor = "Eclipse Temurin"
	} else if strings.Contains(text, "GraalVM") {
		installation.Vendor = "GraalVM"
	} else if strings.Contains(text, "Zulu") {
		installation.Vendor = "Azul Zulu"
	}
	return installation
}

func parseJavaMajor(version string) int {
	version = strings.TrimSpace(version)
	if version == "" {
		return 0
	}
	parts := strings.FieldsFunc(version, func(char rune) bool {
		return char == '.' || char == '_' || char == '-' || char == '+'
	})
	if len(parts) == 0 {
		return 0
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}
	if major == 1 && len(parts) > 1 {
		second, err := strconv.Atoi(parts[1])
		if err == nil {
			return second
		}
	}
	return major
}

func javaExecutable() string {
	if runtime.GOOS == "windows" {
		return "java.exe"
	}
	return "java"
}

func GuessJavaMajor(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return 8
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 8
	}
	patch := 0
	if len(parts) > 2 {
		patch, _ = strconv.Atoi(parts[2])
	}
	switch {
	case minor >= 21:
		return 21
	case minor >= 20 && patch >= 5:
		return 21
	case minor >= 18:
		return 17
	case minor == 17:
		return 16
	default:
		return 8
	}
}

func (c *Client) JavaPreference(instancePath string) string {
	if strings.TrimSpace(instancePath) != "" {
		return instancePath
	}
	return c.Config().JavaPath
}

func SelectJava(preferred string, required int) (JavaInstallation, error) {
	installations := DetectJavas(preferred)
	if len(installations) == 0 {
		return JavaInstallation{}, fmt.Errorf("No Java installation found. Install Java %d or set a Java path in Settings.", max(required, 8))
	}
	if strings.TrimSpace(preferred) != "" {
		for _, installation := range installations {
			if samePath(installation.Path, preferred) {
				if required > 0 && installation.Major < required {
					return JavaInstallation{}, fmt.Errorf("Java %d is lower than the required version %d: %s", installation.Major, required, installation.Path)
				}
				return installation, nil
			}
		}
		return JavaInstallation{}, fmt.Errorf("the configured Java was not found: %s", preferred)
	}
	if required <= 0 {
		return installations[len(installations)-1], nil
	}
	for _, installation := range installations {
		if installation.Major >= required {
			return installation, nil
		}
	}
	return JavaInstallation{}, fmt.Errorf("Java %d or newer is required, but no compatible Java was found", required)
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	if realA, err := filepath.EvalSymlinks(absA); err == nil {
		absA = realA
	}
	if realB, err := filepath.EvalSymlinks(absB); err == nil {
		absB = realB
	}
	return absA == absB
}
