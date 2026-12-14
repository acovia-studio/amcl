package cli

import (
	"fmt"
	"strconv"
	"strings"

	"acovia.net/amcl/internal/core"
)

func emptyAs(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func humanCount(value int64) string {
	switch {
	case value >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(value)/1_000_000)
	case value >= 1_000:
		return fmt.Sprintf("%.1fk", float64(value)/1_000)
	default:
		return strconv.FormatInt(value, 10)
	}
}

func memoryLabel(value int) string {
	if value <= 0 {
		return "auto"
	}
	return fmt.Sprintf("%d MiB", value)
}

func memoryDetail(instance core.Instance) string {
	if instance.MemoryMB == 0 && instance.MinMemoryMB == 0 {
		return "automatic"
	}
	return fmt.Sprintf("%d MiB (min %d MiB)", instance.MemoryMB, instance.MinMemoryMB)
}
