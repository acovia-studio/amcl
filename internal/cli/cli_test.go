package cli

import (
	"reflect"
	"testing"
)

func TestSplitCommandLine(t *testing.T) {
	got, err := splitCommandLine(`new "My World" --version 1.21.4 --loader fabric`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"new", "My World", "--version", "1.21.4", "--loader", "fabric"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCommandLine() = %#v, want %#v", got, want)
	}
	if _, err := splitCommandLine(`new "unterminated`); err == nil {
		t.Fatal("unterminated quote was accepted")
	}
}

func TestParseOptions(t *testing.T) {
	options, err := parseOptions(
		[]string{"My World", "--version=1.21.4", "--memory", "4096", "--fullscreen"},
		map[string]bool{"--version": true, "--memory": true},
		map[string]bool{"--fullscreen": true},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(options.args) != 1 || options.args[0] != "My World" {
		t.Fatalf("unexpected args: %#v", options.args)
	}
	if options.value("--version", "") != "1.21.4" {
		t.Fatalf("version was not parsed")
	}
	if options.value("--memory", "") != "4096" {
		t.Fatalf("memory was not parsed")
	}
	if !options.enabled("--fullscreen") {
		t.Fatal("fullscreen was not parsed")
	}

	if _, err := parseOptions([]string{"--unknown"}, nil, nil); err == nil {
		t.Fatal("unknown option was accepted")
	}
	if _, err := parseOptions([]string{"--memory"}, map[string]bool{"--memory": true}, nil); err == nil {
		t.Fatal("missing value was accepted")
	}
}

func TestCommonPrefix(t *testing.T) {
	if got := commonPrefix([]string{"install", "instance"}); got != "insta" {
		t.Fatalf("commonPrefix() = %q", got)
	}
}

func TestParseOptionsSeparator(t *testing.T) {
	options, err := parseOptions([]string{"world", "--", "--not-an-option"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"world", "--not-an-option"}; !reflect.DeepEqual(options.args, want) {
		t.Fatalf("args = %#v, want %#v", options.args, want)
	}
}

func TestParseOptionsSwitchValue(t *testing.T) {
	boolFlags := map[string]bool{"--fullscreen": true}
	options, err := parseOptions([]string{"--fullscreen=false"}, nil, boolFlags)
	if err != nil {
		t.Fatal(err)
	}
	if options.enabled("--fullscreen") || !options.has("--fullscreen") {
		t.Fatal("false was not kept")
	}
	options, err = parseOptions([]string{"--fullscreen"}, nil, boolFlags)
	if err != nil {
		t.Fatal(err)
	}
	if !options.enabled("--fullscreen") {
		t.Fatal("bare switch was not enabled")
	}
}

func TestParseOptionsDistinguishesEmptyValue(t *testing.T) {
	options, err := parseOptions([]string{"--server="}, map[string]bool{"--server": true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !options.has("--server") {
		t.Fatal("empty value was treated as absent")
	}
	if options.value("--server", "fallback") != "" {
		t.Fatal("empty value was not kept")
	}
	if options.has("--name") {
		t.Fatal("unset option was reported as set")
	}
}
