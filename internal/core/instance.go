package core

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	LoaderVanilla  = "vanilla"
	LoaderFabric   = "fabric"
	LoaderQuilt    = "quilt"
	LoaderForge    = "forge"
	LoaderNeoForge = "neoforge"

	DefaultWindowWidth  = 854
	DefaultWindowHeight = 480
)

var LoaderTypes = []string{
	LoaderVanilla,
	LoaderFabric,
	LoaderQuilt,
	LoaderForge,
	LoaderNeoForge,
}

// Instance is one launchable game installation.
type Instance struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Version       string     `json:"version"`
	Loader        string     `json:"loader"`
	LoaderVersion string     `json:"loader_version,omitempty"`
	VersionID     string     `json:"version_id,omitempty"`
	AccountID     string     `json:"account_id,omitempty"`
	GameDir       string     `json:"game_dir,omitempty"`
	JavaPath      string     `json:"java_path,omitempty"`
	MemoryMB      int        `json:"memory_mb,omitempty"`
	MinMemoryMB   int        `json:"min_memory_mb,omitempty"`
	Width         int        `json:"width,omitempty"`
	Height        int        `json:"height,omitempty"`
	Fullscreen    bool       `json:"fullscreen,omitempty"`
	Server        string     `json:"server,omitempty"`
	JVMArgs       []string   `json:"jvm_args,omitempty"`
	GameArgs      []string   `json:"game_args,omitempty"`
	Installed     bool       `json:"installed,omitempty"`
	InstalledAt   *time.Time `json:"installed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (in *Instance) Normalize(dataDir string) {
	in.Name = strings.TrimSpace(in.Name)
	in.Version = strings.TrimSpace(in.Version)
	in.Loader = strings.ToLower(strings.TrimSpace(in.Loader))
	if in.Loader == "" {
		in.Loader = LoaderVanilla
	}
	if in.Loader == LoaderVanilla {
		in.LoaderVersion = ""
	}
	if in.MemoryMB <= 0 {
		in.MemoryMB = DefaultMemoryMB
	}
	if in.MemoryMB < 256 {
		in.MemoryMB = 256
	}
	if in.MinMemoryMB <= 0 || in.MinMemoryMB > in.MemoryMB {
		in.MinMemoryMB = DefaultMinMemoryMB
		if in.MinMemoryMB > in.MemoryMB {
			in.MinMemoryMB = in.MemoryMB
		}
	}
	if in.VersionID == "" {
		in.VersionID = in.ResolvedVersionID()
	}
	if in.GameDir == "" {
		in.GameDir = filepath.Join(dataDir, "instances", in.ID, "minecraft")
	}
	if in.UpdatedAt.IsZero() {
		in.UpdatedAt = time.Now()
	}
	if in.CreatedAt.IsZero() {
		in.CreatedAt = in.UpdatedAt
	}
}

// ResolvedVersionID is the directory name under versions/.
func (in Instance) ResolvedVersionID() string {
	if in.VersionID != "" {
		return in.VersionID
	}
	switch in.Loader {
	case LoaderFabric:
		if in.LoaderVersion != "" {
			return "fabric-loader-" + in.LoaderVersion + "-" + in.Version
		}
	case LoaderQuilt:
		if in.LoaderVersion != "" {
			return "quilt-loader-" + in.LoaderVersion + "-" + in.Version
		}
	case LoaderForge:
		if in.LoaderVersion != "" {
			return in.Version + "-forge-" + in.LoaderVersion
		}
	case LoaderNeoForge:
		if in.LoaderVersion != "" {
			return in.Version + "-neoforge-" + in.LoaderVersion
		}
	}
	return in.Version
}

func (in Instance) DisplayLoader() string {
	if in.Loader == "" || in.Loader == LoaderVanilla {
		return "Vanilla"
	}
	if in.LoaderVersion == "" {
		return in.Loader
	}
	switch in.Loader {
	case LoaderFabric:
		return "Fabric " + in.LoaderVersion
	case LoaderQuilt:
		return "Quilt " + in.LoaderVersion
	case LoaderForge:
		return "Forge " + in.LoaderVersion
	case LoaderNeoForge:
		return "NeoForge " + in.LoaderVersion
	default:
		return in.Loader + " " + in.LoaderVersion
	}
}

// WindowSize returns the configured window size with the launcher defaults
// applied, so callers do not repeat the fallback values.
func (in Instance) WindowSize() (int, int) {
	width, height := in.Width, in.Height
	if width <= 0 {
		width = DefaultWindowWidth
	}
	if height <= 0 {
		height = DefaultWindowHeight
	}
	return width, height
}

func ValidateInstance(in Instance) error {
	if in.Name == "" {
		return fmt.Errorf("instance name is required")
	}
	if len([]rune(in.Name)) > 64 {
		return fmt.Errorf("instance name must be at most 64 characters")
	}
	if in.Version == "" {
		return fmt.Errorf("a Minecraft version is required")
	}
	if !IsLoader(in.Loader) {
		return fmt.Errorf("unknown loader: %s", in.Loader)
	}
	if in.Loader != LoaderVanilla && in.LoaderVersion == "" {
		return fmt.Errorf("%s requires a loader version", in.Loader)
	}
	if in.MemoryMB < 256 {
		return fmt.Errorf("memory must be at least 256 MiB")
	}
	return nil
}

func IsLoader(value string) bool {
	for _, loader := range LoaderTypes {
		if value == loader {
			return true
		}
	}
	return false
}

func NewInstanceID() string {
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return fmt.Sprintf("inst_%d", time.Now().UnixNano())
	}
	return "inst_" + hex.EncodeToString(suffix)
}
