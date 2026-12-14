package core

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLogFormatterConvertsLog4jEvents(t *testing.T) {
	stamp := time.Date(2026, 12, 14, 12, 34, 56, 0, time.Local)
	var lines []string
	formatter := newLogFormatter(func(line string) { lines = append(lines, line) })
	formatter.Line("plain line")
	formatter.Line(`<log4j:Event logger="net.minecraft.Main" timestamp="` + strconv.FormatInt(stamp.UnixMilli(), 10) + `" level="INFO" thread="main">`)
	formatter.Line(`  <log4j:Message><![CDATA[hello` + "\n" + `world]]></log4j:Message>`)
	formatter.Line(`</log4j:Event>`)
	formatter.Line("tail")
	formatter.Flush()

	want := []string{
		"plain line",
		"[12:34:56] [main/INFO]: hello",
		"world",
		"tail",
	}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", lines, want)
	}
}

func TestLogFormatterKeepsPlainOutput(t *testing.T) {
	var lines []string
	formatter := newLogFormatter(func(line string) { lines = append(lines, line) })
	formatter.Line("[12:00:00] [main/INFO]: plain")
	formatter.Flush()
	if len(lines) != 1 || lines[0] != "[12:00:00] [main/INFO]: plain" {
		t.Fatalf("unexpected lines: %q", lines)
	}
}
