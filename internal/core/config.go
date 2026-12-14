package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	DefaultConcurrency    = 16
	DefaultWebAddress     = "127.0.0.1"
	DefaultWebPort        = 3280
	DefaultDownloadMirror = "mojang"
)

// Config is stored in <data_dir>/config.json.
type Config struct {
	JavaPath string         `json:"java_path,omitempty"`
	Download DownloadConfig `json:"download"`
	Web      WebConfig      `json:"web"`
}

type DownloadConfig struct {
	Concurrency int    `json:"concurrency"`
	Retries     int    `json:"retries"`
	Mirror      string `json:"mirror,omitempty"`
}

type WebConfig struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
}

func DefaultConfig() Config {
	return Config{
		Download: DownloadConfig{
			Concurrency: DefaultConcurrency,
			Retries:     3,
			Mirror:      DefaultDownloadMirror,
		},
		Web: WebConfig{
			Address: DefaultWebAddress,
			Port:    DefaultWebPort,
		},
	}
}

func (c *Config) Normalize() {
	if c.Download.Concurrency <= 0 {
		c.Download.Concurrency = DefaultConcurrency
	}
	if c.Download.Concurrency > 128 {
		c.Download.Concurrency = 128
	}
	if c.Download.Retries < 0 {
		c.Download.Retries = 0
	}
	c.Download.Mirror = strings.ToLower(strings.TrimSpace(c.Download.Mirror))
	if c.Download.Mirror == "" {
		c.Download.Mirror = DefaultDownloadMirror
	}
	if !IsMirror(c.Download.Mirror) {
		c.Download.Mirror = DefaultDownloadMirror
	}
	c.JavaPath = strings.TrimSpace(c.JavaPath)
	c.Web.Address = strings.TrimSpace(c.Web.Address)
	if c.Web.Address == "" {
		c.Web.Address = DefaultWebAddress
	}
	if c.Web.Port <= 0 || c.Web.Port > 65535 {
		c.Web.Port = DefaultWebPort
	}
}

// DataDirInfo describes the effective launcher root and where it came from.
type DataDirInfo struct {
	Path    string `json:"path"`
	Default string `json:"default"`
	Source  string `json:"source"`
}

type launcherConfig struct {
	DataDir string `json:"data_dir,omitempty"`
}

// LauncherConfigPath is the small bootstrap file that remembers a custom
// data root before the store itself can be opened.
func LauncherConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "amcl", "launcher.json"), nil
}

// PlatformDataDir is the default location for launcher data, ignoring
// overrides. It is shown as the default in the web UI.
func PlatformDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if value := os.Getenv("APPDATA"); value != "" {
			return filepath.Join(value, "amcl"), nil
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "amcl"), nil
	default:
		if value := os.Getenv("XDG_DATA_HOME"); value != "" {
			return filepath.Join(value, "amcl"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "amcl"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".amcl"), nil
}

// ResolveDataDir picks the data root: CLI flag, environment, saved root,
// then the platform default.
func ResolveDataDir(flagValue string) (DataDirInfo, error) {
	fallback, err := PlatformDataDir()
	if err != nil {
		return DataDirInfo{}, err
	}
	info := DataDirInfo{Path: fallback, Default: fallback, Source: "default"}
	apply := func(value, source string) (bool, error) {
		value = strings.TrimSpace(value)
		if value == "" {
			return false, nil
		}
		path, err := expandHome(value)
		if err != nil {
			return false, err
		}
		info.Path, info.Source = path, source
		return true, nil
	}
	if ok, err := apply(flagValue, "flag"); err != nil || ok {
		return info, err
	}
	if ok, err := apply(os.Getenv("AMCL_DATA_DIR"), "env"); err != nil || ok {
		return info, err
	}
	configPath, err := LauncherConfigPath()
	if err != nil {
		return info, nil
	}
	var config launcherConfig
	if err := readJSON(configPath, &config, true); err != nil {
		return info, nil
	}
	if _, err := apply(config.DataDir, "config"); err != nil {
		return info, err
	}
	return info, nil
}

// SaveDataDir remembers a custom data root for the next launch. An empty
// value removes the override and falls back to the platform default.
func SaveDataDir(value string) (DataDirInfo, error) {
	configPath, err := LauncherConfigPath()
	if err != nil {
		return DataDirInfo{}, err
	}
	config := launcherConfig{}
	if value = strings.TrimSpace(value); value != "" {
		path, err := expandHome(value)
		if err != nil {
			return DataDirInfo{}, err
		}
		config.DataDir = path
	}
	if err := saveJSON(configPath, config); err != nil {
		return DataDirInfo{}, err
	}
	return ResolveDataDir("")
}

func expandHome(value string) (string, error) {
	if value == "~" || strings.HasPrefix(value, "~/") || strings.HasPrefix(value, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if value == "~" {
			return home, nil
		}
		return filepath.Join(home, value[2:]), nil
	}
	return filepath.Abs(value)
}

func loadConfig(path string) (Config, error) {
	config := DefaultConfig()
	if err := readJSON(path, &config, true); err != nil {
		return config, fmt.Errorf("read config: %w", err)
	}
	config.Normalize()
	return config, nil
}

func saveConfig(path string, config Config) error {
	config.Normalize()
	return saveJSON(path, config)
}
