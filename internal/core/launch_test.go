package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRunningProcessWaitIsRepeatable(t *testing.T) {
	want := errors.New("game exited")
	running := &RunningProcess{finished: make(chan struct{}), err: want}
	close(running.finished)
	select {
	case <-running.Done():
	default:
		t.Fatal("Done channel was not closed")
	}
	for attempt := 0; attempt < 2; attempt++ {
		if got := running.Wait(); !errors.Is(got, want) {
			t.Fatalf("Wait() = %v, want %v", got, want)
		}
	}
}

func TestSubstitute(t *testing.T) {
	values := map[string]string{"name": "Steve", "empty": ""}
	if got := substitute("--username ${name}", values); got != "--username Steve" {
		t.Fatalf("substitute() = %q", got)
	}
	if got := substitute("${unknown}", values); got != "" {
		t.Fatalf("unknown placeholder = %q", got)
	}
	if got := substitute("#${name}#", values); got != "#Steve#" {
		t.Fatalf("substitute() = %q", got)
	}
}

func TestSplitCommandLine(t *testing.T) {
	got, err := SplitCommandLine(`--username "Test User" --demo --path 'a b'`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--username", "Test User", "--demo", "--path", "a b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitCommandLine() = %#v, want %#v", got, want)
	}
	if _, err := SplitCommandLine(`--path "unterminated`); err == nil {
		t.Fatal("unterminated quote was accepted")
	}
}

func TestSplitServer(t *testing.T) {
	tests := []struct {
		value string
		host  string
		port  string
	}{
		{"example.net", "example.net", ""},
		{"example.net:25565", "example.net", "25565"},
		{"[2001:db8::1]", "2001:db8::1", ""},
		{"[2001:db8::1]:25566", "2001:db8::1", "25566"},
	}
	for _, test := range tests {
		host, port := splitServer(test.value)
		if host != test.host || port != test.port {
			t.Fatalf("splitServer(%q) = %q, %q", test.value, host, port)
		}
	}
}

func TestJavaVersionParsing(t *testing.T) {
	tests := map[string]int{
		"1.8.0_412": 8,
		"17.0.10":   17,
		"21":        21,
		"23-ea":     23,
	}
	for version, want := range tests {
		if got := parseJavaMajor(version); got != want {
			t.Fatalf("parseJavaMajor(%q) = %d, want %d", version, got, want)
		}
	}
}

func TestGuessJavaMajor(t *testing.T) {
	tests := map[string]int{
		"1.12.2": 8,
		"1.16.5": 8,
		"1.17.1": 16,
		"1.18.2": 17,
		"1.20.1": 17,
		"1.20.5": 21,
		"1.21.4": 21,
	}
	for version, want := range tests {
		if got := GuessJavaMajor(version); got != want {
			t.Fatalf("GuessJavaMajor(%q) = %d, want %d", version, got, want)
		}
	}
}

func TestAppendMemoryArgs(t *testing.T) {
	args := appendMemoryArgs([]string{"-Dfoo=bar"}, 512, 4096)
	if !reflect.DeepEqual(args, []string{"-Dfoo=bar", "-Xms512M", "-Xmx4096M"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
	args = appendMemoryArgs([]string{"-Xmx2048M"}, 0, 4096)
	if !reflect.DeepEqual(args, []string{"-Xmx2048M"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestStartProcessWritesConsoleLog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses /bin/sh")
	}
	dir := t.TempDir()
	var mu sync.Mutex
	var lines []string
	running, err := StartProcess(context.Background(), &LaunchSpec{
		Java: JavaInstallation{Path: "/bin/sh"},
		Args: []string{"-c", "printf 'first\\n'; sleep 0.2; printf 'second\\n'"},
		Dir:  dir,
	}, func(line string) {
		mu.Lock()
		lines = append(lines, line)
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := running.Wait(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "logs", "amcl-console.log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("console log: %v", err)
	}
	if text := string(data); !strings.Contains(text, "first") || !strings.Contains(text, "second") {
		t.Fatalf("console log = %q", text)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		joined := strings.Join(lines, "\n")
		mu.Unlock()
		if strings.Contains(joined, "first") && strings.Contains(joined, "second") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	joined := strings.Join(lines, "\n")
	mu.Unlock()
	t.Fatalf("tailer lines = %q", joined)
}
