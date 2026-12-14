// Package record prints the small, consistent log lines used by the CLI.
package record

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	red = 31 + iota
	green
	yellow
	blue
	cyan
)

var (
	Terminal        bool
	EnableColor     bool
	EnableTimestamp bool
)

func wrapColor(color int, value ...any) string {
	if !EnableColor {
		return fmt.Sprint(value...)
	}
	return fmt.Sprintf("\033[1;%vm", color) + fmt.Sprint(value...) + "\033[1;0m"
}

func wrapHeader(color int, prefix string) string {
	if EnableTimestamp {
		return wrapColor(blue, time.Now().Format(time.DateTime)) + " " + wrapColor(color, prefix)
	}
	return wrapColor(color, prefix)
}

func newBuilder(value ...any) *strings.Builder {
	var builder strings.Builder
	for index, arg := range value {
		builder.WriteString(fmt.Sprint(arg))
		if index != len(value)-1 {
			builder.WriteRune(' ')
		}
	}
	return &builder
}

func build(value ...any) string {
	return newBuilder(value...).String()
}

func buildln(value ...any) string {
	p := newBuilder(value...)
	p.WriteRune('\n')
	return p.String()
}

func formatString(str string) string {
	if !Terminal {
		return str
	}
	var builder strings.Builder
	for index, char := range str {
		switch char {
		case '\n':
			builder.WriteString("\r\n")
		case '\r':
			if index < len(str)-1 && str[index+1] == '\n' {
				continue
			}
			builder.WriteRune('\r')
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

func wrapLogln(color int, prefix string, value ...any) string {
	return fmt.Sprintf("[%v]: %v", wrapHeader(color, prefix), buildln(value...))
}

func Print(value ...any) {
	fmt.Fprint(os.Stdout, formatString(build(value...)))
}

func Println(value ...any) {
	fmt.Fprint(os.Stdout, formatString(buildln(value...)))
}

func Printf(format string, value ...any) {
	fmt.Fprint(os.Stdout, formatString(fmt.Sprintf(format, value...)))
}

func Info(value ...any) {
	fmt.Fprint(os.Stdout, formatString(wrapLogln(green, "INFO", value...)))
}

func OK(value ...any) {
	fmt.Fprint(os.Stdout, formatString(wrapLogln(cyan, "OK", value...)))
}

func Warn(value ...any) {
	fmt.Fprint(os.Stdout, formatString(wrapLogln(yellow, "WARN", value...)))
}

func Error(value ...any) {
	fmt.Fprint(os.Stderr, formatString(wrapLogln(red, "ERROR", value...)))
}
