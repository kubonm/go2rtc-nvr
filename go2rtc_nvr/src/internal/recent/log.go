// Package recent remembers the last lines of the log, so that they can be read without
// access to the computer.
package recent

import (
	"slices"
	"strings"
	"sync"
)

const (
	most    = 400 // lines
	longest = 500 // bytes of a line
)

// Log is a writer for the log. The zero value is ready.
type Log struct {
	mu    sync.Mutex
	lines []string
}

func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for line := range strings.Lines(string(p)) {
		line = strings.TrimRight(line, "\r\n")
		l.lines = append(l.lines, strings.ToValidUTF8(strings.Clone(line[:min(len(line), longest)]), ""))
	}
	if n := len(l.lines) - most; n > 0 {
		l.lines = slices.Delete(l.lines, 0, n)
	}
	return len(p), nil
}

// Last returns up to n lines that contain a text, the oldest first.
func (l *Log) Last(n int, contains string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []string{}
	for i := len(l.lines) - 1; i >= 0 && len(out) < n; i-- {
		if strings.Contains(strings.ToLower(l.lines[i]), strings.ToLower(contains)) {
			out = append(out, l.lines[i])
		}
	}
	slices.Reverse(out)
	return out
}
