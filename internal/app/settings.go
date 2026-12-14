package app

import (
	"fmt"
	"strings"

	"acovia.net/amcl/internal/core"
)

func (a *App) SetDataDirInfo(info core.DataDirInfo) {
	a.dataDirInfo = info
}

func (a *App) DataDirInfo() core.DataDirInfo {
	info := a.dataDirInfo
	if info.Path == "" {
		info.Path = a.Store.DataDir()
		info.Default, _ = core.PlatformDataDir()
		info.Source = "default"
	}
	return info
}

func (a *App) SetDataDir(value string) (core.DataDirInfo, bool, error) {
	info, err := core.SaveDataDir(value)
	if err != nil {
		return info, false, err
	}
	a.dataDirInfo = info
	return info, info.Path != a.Store.DataDir(), nil
}

func (a *App) UpdateConfig(config core.Config) error {
	config.Download.Mirror = strings.ToLower(strings.TrimSpace(config.Download.Mirror))
	if config.Download.Mirror == "" {
		config.Download.Mirror = core.DefaultDownloadMirror
	}
	if !core.IsMirror(config.Download.Mirror) {
		return fmt.Errorf("unknown download source: %s", config.Download.Mirror)
	}
	return a.Store.SetConfig(config)
}
