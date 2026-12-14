package app

import (
	"fmt"
	"strings"
	"time"

	"acovia.net/amcl/internal/core"
)

// startupGuard watches game output for failures that leave the process alive
// behind a crash dialog, and can stop it early. The process exit code is still
// the final authority for normal exits.
type startupGuard struct {
	fatal  chan string
	onLine func(string)
}

func newStartupGuard(onLine func(string)) *startupGuard {
	return &startupGuard{fatal: make(chan string, 1), onLine: onLine}
}

func (g *startupGuard) Line(line string) {
	if g.onLine != nil {
		g.onLine(line)
	}
	if reason := startupFailure(line); reason != "" {
		select {
		case g.fatal <- reason:
		default:
		}
	}
}

func (g *startupGuard) Fatal() <-chan string {
	return g.fatal
}

func startupFailure(line string) string {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(lower, "incompatible mods found"), strings.Contains(lower, "mod resolution failed"):
		return "The game failed to start because of incompatible mods"
	case strings.Contains(line, "A fatal error has been detected by the Java Runtime Environment"):
		return "The game crashed during startup"
	case strings.Contains(line, "Could not find or load main class"):
		return "The game failed to start: main class was not found"
	default:
		return ""
	}
}

func waitForLaunch(process *core.RunningProcess, fatal <-chan string) (string, error) {
	select {
	case <-process.Done():
		return "", process.Wait()
	case reason := <-fatal:
		_ = process.Stop(2 * time.Second)
		<-process.Done()
		return reason, fmt.Errorf("%s", reason)
	}
}
