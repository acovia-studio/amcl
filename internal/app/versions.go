package app

import (
	"context"
	"fmt"
	"strings"

	"acovia.net/amcl/internal/core"
)

func (a *App) Versions(ctx context.Context, includeAll bool) ([]VersionView, error) {
	manifest, err := a.Client.GetVersionManifest(ctx, false)
	if err != nil {
		return nil, err
	}
	result := make([]VersionView, 0, len(manifest.Versions))
	for _, version := range manifest.Versions {
		if !includeAll && version.Type != "release" {
			continue
		}
		result = append(result, VersionView{
			ID:          version.ID,
			Type:        version.Type,
			ReleaseTime: version.ReleaseTime,
		})
	}
	return result, nil
}

func (a *App) LoaderVersions(ctx context.Context, loader, minecraftVersion string) ([]core.LoaderVersion, error) {
	loader = strings.ToLower(strings.TrimSpace(loader))
	if !core.IsLoader(loader) {
		return nil, fmt.Errorf("unknown loader: %s", loader)
	}
	return a.Client.LoaderVersions(ctx, loader, minecraftVersion)
}
