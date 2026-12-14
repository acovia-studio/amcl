package core

import "testing"

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	config.Normalize()
	if config.Download.Concurrency != DefaultConcurrency {
		t.Fatalf("concurrency = %d", config.Download.Concurrency)
	}
	if config.Download.Mirror != DefaultDownloadMirror {
		t.Fatalf("mirror = %q", config.Download.Mirror)
	}
	if config.Web.Address != DefaultWebAddress || config.Web.Port != 3280 {
		t.Fatalf("web defaults = %s:%d", config.Web.Address, config.Web.Port)
	}
	config.Download.Mirror = "unknown"
	config.Normalize()
	if config.Download.Mirror != DefaultDownloadMirror {
		t.Fatalf("unknown mirror was not reset: %q", config.Download.Mirror)
	}
}
