package core

import (
	"encoding/xml"
	"strconv"
	"strings"
	"time"
)

// log4jEvent is the XML shape some Java launchers write to stdout. Showing
// the raw tags is noisy, so the log formatter turns them back into plain lines.
type log4jEvent struct {
	Logger    string `xml:"logger,attr"`
	Timestamp string `xml:"timestamp,attr"`
	Level     string `xml:"level,attr"`
	Thread    string `xml:"thread,attr"`
	Message   string `xml:"Message"`
	Throwable string `xml:"Throwable"`
}

type logFormatter struct {
	emit    func(string)
	pending strings.Builder
	inside  bool
}

func newLogFormatter(emit func(string)) *logFormatter {
	return &logFormatter{emit: emit}
}

func log4jStart(line string) int {
	if index := strings.Index(line, "<log4j:Event"); index >= 0 {
		return index
	}
	return strings.Index(line, "<Event ")
}

func log4jEnd(line string) int {
	index := strings.Index(line, "</log4j:Event>")
	if index >= 0 {
		return index + len("</log4j:Event>")
	}
	index = strings.Index(line, "</Event>")
	if index >= 0 {
		return index + len("</Event>")
	}
	return -1
}

func (f *logFormatter) Line(line string) {
	if f.emit == nil {
		return
	}
	for {
		if !f.inside {
			start := log4jStart(line)
			if start < 0 {
				f.emit(line)
				return
			}
			if start > 0 {
				f.emit(strings.TrimRight(line[:start], " \t"))
			}
			f.inside = true
			f.pending.Reset()
			line = line[start:]
		}
		end := log4jEnd(line)
		if end < 0 {
			f.pending.WriteString(line)
			f.pending.WriteByte('\n')
			return
		}
		f.pending.WriteString(line[:end])
		f.flush()
		line = line[end:]
		if strings.TrimSpace(line) == "" {
			return
		}
	}
}

func (f *logFormatter) Flush() {
	if f.inside {
		f.flush()
	}
}

func (f *logFormatter) flush() {
	text := f.pending.String()
	f.pending.Reset()
	f.inside = false
	for _, line := range formatLog4j(text) {
		f.emit(line)
	}
}

func formatLog4j(text string) []string {
	var event log4jEvent
	if err := xml.Unmarshal([]byte(text), &event); err != nil {
		return strings.Split(strings.TrimRight(text, "\n"), "\n")
	}
	stamp := time.Now()
	if millis, err := strconv.ParseInt(event.Timestamp, 10, 64); err == nil && millis > 0 {
		stamp = time.UnixMilli(millis)
	}
	prefix := "[" + stamp.Format("15:04:05") + "]"
	if event.Thread != "" || event.Level != "" {
		prefix += " [" + event.Thread + "/" + strings.ToUpper(event.Level) + "]"
	}
	message := strings.TrimRight(event.Message, "\n")
	lines := strings.Split(message, "\n")
	result := make([]string, 0, len(lines)+2)
	for index, line := range lines {
		if index == 0 {
			result = append(result, prefix+": "+line)
		} else {
			result = append(result, line)
		}
	}
	if event.Throwable != "" {
		result = append(result, strings.Split(strings.TrimRight(event.Throwable, "\n"), "\n")...)
	}
	return result
}
