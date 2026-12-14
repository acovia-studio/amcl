package core

import (
	"regexp"
	"runtime"
	"strings"
)

type Features struct {
	IsDemoUser              bool
	HasCustomResolution     bool
	HasQuickPlaysSupport    bool
	IsQuickPlaySingleplayer bool
	IsQuickPlayMultiplayer  bool
	IsQuickPlayRealms       bool
}

func (f Features) value(name string) (bool, bool) {
	switch name {
	case "is_demo_user":
		return f.IsDemoUser, true
	case "has_custom_resolution":
		return f.HasCustomResolution, true
	case "has_quick_plays_support":
		return f.HasQuickPlaysSupport, true
	case "is_quick_play_singleplayer":
		return f.IsQuickPlaySingleplayer, true
	case "is_quick_play_multiplayer":
		return f.IsQuickPlayMultiplayer, true
	case "is_quick_play_realms":
		return f.IsQuickPlayRealms, true
	default:
		return false, false
	}
}

func RulesAllow(rules []Rule, features Features) bool {
	if len(rules) == 0 {
		return true
	}
	allowed := false
	for _, rule := range rules {
		if !ruleMatches(rule, features) {
			continue
		}
		allowed = rule.Action != "disallow"
	}
	return allowed
}

func ruleMatches(rule Rule, features Features) bool {
	if rule.OS != nil && !osMatches(*rule.OS) {
		return false
	}
	for name, expected := range rule.Features {
		actual, ok := features.value(name)
		if !ok || actual != expected {
			return false
		}
	}
	return true
}

func osMatches(rule OSRule) bool {
	if rule.Name != "" && !strings.EqualFold(osName(), rule.Name) {
		return false
	}
	if rule.Arch != "" {
		arch := runtime.GOARCH
		switch arch {
		case "amd64":
			arch = "x86_64"
		case "386":
			arch = "x86"
		case "arm64":
			arch = "arm64"
		}
		if !strings.EqualFold(arch, rule.Arch) {
			return false
		}
	}
	if rule.Version != "" {
		// OS version rules are rare and only meaningful on Windows. An
		// unmatched rule is safer than guessing.
		matched, err := regexp.MatchString(rule.Version, osVersion)
		if err != nil || !matched {
			return false
		}
	}
	return true
}

// osVersion is the Windows release used for OS version rules. runtime.GOOS
// does not expose the kernel version; Mojang's Windows rules accept any modern
// release, which is the behaviour the official launcher has on supported
// systems.
const osVersion = "10.0"

func (l Library) Allowed(features Features) bool {
	return RulesAllow(l.Rules, features)
}

func (a Argument) Allowed(features Features) bool {
	return RulesAllow(a.Rules, features)
}
