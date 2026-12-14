package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"acovia.net/amcl/internal/core"
	"golang.org/x/term"
)

type progressPrinter struct {
	interactive bool
	lastStage   string
	lastMessage string
	lastUpdate  time.Time
	wrote       bool
	finished    bool
}

func newProgressPrinter() *progressPrinter {
	return &progressPrinter{
		interactive: term.IsTerminal(int(os.Stdout.Fd())),
	}
}

func (p *progressPrinter) report(progress core.Progress) {
	stage := progress.Stage
	message := progress.Message

	if !p.interactive {
		if stage != p.lastStage {
			p.lastStage = stage
			if message != "" {
				fmt.Fprintf(os.Stdout, "  %s: %s\n", stage, message)
			} else {
				fmt.Fprintf(os.Stdout, "  %s\n", stage)
			}
			return
		}
		if message != "" && message != p.lastMessage {
			p.lastMessage = message
			fmt.Fprintf(os.Stdout, "  %s: %s\n", stage, message)
			return
		}
		if time.Since(p.lastUpdate) > 5*time.Second && progress.Percent > 0 {
			p.lastUpdate = time.Now()
			fmt.Fprintf(os.Stdout, "  %s: %.1f%% (%d/%d files)\n", stage, progress.Percent, progress.FilesDone, progress.FilesTotal)
		}
		return
	}

	if time.Since(p.lastUpdate) < 80*time.Millisecond && progress.Percent < 100 {
		return
	}
	p.lastUpdate = time.Now()
	p.lastStage = stage

	var line strings.Builder
	line.WriteString(stage)
	if message != "" {
		line.WriteString(": ")
		line.WriteString(message)
	}
	if progress.Total > 0 {
		fmt.Fprintf(&line, "  %.1f%%", progress.Percent)
	} else if progress.FilesTotal > 0 {
		fmt.Fprintf(&line, "  %d/%d", progress.FilesDone, progress.FilesTotal)
	}
	if progress.Total > 0 && progress.Done > 0 {
		fmt.Fprintf(&line, "  %s/%s", humanBytes(progress.Done), humanBytes(progress.Total))
	}
	if progress.BytesPerSec > 0 {
		fmt.Fprintf(&line, "  %s/s", humanBytes(int64(progress.BytesPerSec)))
	}
	text := trimLine(line.String(), 110)
	fmt.Fprintf(os.Stdout, "\r\033[K%s", text)
	p.wrote = true
}

func (p *progressPrinter) done() {
	if p.finished {
		return
	}
	p.finished = true
	if !p.interactive {
		return
	}
	if p.wrote {
		fmt.Fprint(os.Stdout, "\r\033[K")
		p.wrote = false
	}
	fmt.Fprint(os.Stdout, newline())
}

func humanBytes(value int64) string {
	if value <= 0 {
		return "0 B"
	}
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	size := float64(value)
	index := 0
	for size >= 1024 && index < len(units)-1 {
		size /= 1024
		index++
	}
	if index == 0 {
		return fmt.Sprintf("%d %s", value, units[index])
	}
	return fmt.Sprintf("%.1f %s", size, units[index])
}

func trimLine(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit-3] + "..."
}

func newline() string {
	if term.IsTerminal(int(os.Stdout.Fd())) {
		return "\r\n"
	}
	return "\n"
}
