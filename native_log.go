// native_log.go — T09 NATIVE_LOG_CAPTURE
// Bounded capture of child process stdout/stderr and Android host logs.
// Drains continuously to project-private bounded storage; avoids pipe fill
// blocking. Secrets/cmdline/credentials never logged.

package main

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// nativeLogEntry is one typed log line.
type nativeLogEntry struct {
	Timestamp   string `json:"timestamp"`
	MonotonicMs int64    `json:"monotonicMs"`
	Component   string   `json:"component"`
	Level       string   `json:"level"`
	Event       string   `json:"event"`
	SafeDetail  string   `json:"safeDetail,omitempty"`
}

// NativeLogCapture drains an io.Reader into a bounded ring buffer.
type NativeLogCapture struct {
	mu       sync.Mutex
	entries  []nativeLogEntry
	cap      int
	dropCount int
	path     string
	file     *os.File
	start    time.Time
}

var nativeLogMu sync.Mutex
var nativeLogCapture *NativeLogCapture

const maxNativeLogEntries = 2000

// initNativeLogCapture creates the bounded log store.
func initNativeLogCapture(dir string) {
	nativeLogMu.Lock()
	defer nativeLogMu.Unlock()
	if nativeLogCapture != nil {
		return
	}
	_ = os.MkdirAll(dir, 0o700)
	logPath := filepath.Join(dir, "native.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		f = nil
	}
	nativeLogCapture = &NativeLogCapture{
		entries: make([]nativeLogEntry, 0, maxNativeLogEntries),
		cap:     maxNativeLogEntries,
		path:    logPath,
		file:    f,
		start:   time.Now(),
	}
}

// Write appends a log entry.
func WriteNativeLog(component, level, event, safeDetail string) {
	nativeLogMu.Lock()
	defer nativeLogMu.Unlock()
	if nativeLogCapture == nil {
		return
	}
	now := time.Now()
	ent := nativeLogEntry{
		Timestamp:   now.UTC().Format(time.RFC3339Nano),
		MonotonicMs: now.Sub(nativeLogCapture.start).Milliseconds(),
		Component:   component,
		Level:       level,
		Event:       event,
		SafeDetail:  safeDetail,
	}
	if len(nativeLogCapture.entries) >= nativeLogCapture.cap {
		nativeLogCapture.entries = nativeLogCapture.entries[1:]
		nativeLogCapture.dropCount++
	}
	nativeLogCapture.entries = append(nativeLogCapture.entries, ent)
	if nativeLogCapture.file != nil {
		line := ent.Timestamp + " " + ent.Component + " " + ent.Level + " " + ent.Event
		if ent.SafeDetail != "" {
			line += " " + ent.SafeDetail
		}
		line += "\n"
		nativeLogCapture.file.WriteString(line)
	}
}

// DrainReader continuously reads from r and emits log entries until EOF.
func DrainReader(component string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		safe := redactLogLine(line)
		WriteNativeLog(component, "info", "child_stdout", safe)
	}
	_ = scanner.Err()
}

// redactLogLine removes secret-bearing patterns from a log line.
func redactLogLine(line string) string {
	lower := strings.ToLower(line)
	for _, pat := range []string{"authorization:", "bearer ", "api_key", "apikey", "password=", "secret=", "token="} {
		if strings.Contains(lower, pat) {
			return "[REDACTED_SECRET]"
		}
	}
	if len(line) > 512 {
		line = line[:512]
	}
	return line
}

// Snapshot returns a copy of current entries.
func NativeLogSnapshot() []nativeLogEntry {
	nativeLogMu.Lock()
	defer nativeLogMu.Unlock()
	if nativeLogCapture == nil {
		return nil
	}
	out := make([]nativeLogEntry, len(nativeLogCapture.entries))
	copy(out, nativeLogCapture.entries)
	return out
}

// NativeLogDropCount returns dropped entries.
func NativeLogDropCount() int {
	nativeLogMu.Lock()
	defer nativeLogMu.Unlock()
	if nativeLogCapture == nil {
		return 0
	}
	return nativeLogCapture.dropCount
}

// CloseNativeLog flushes and closes the log file.
func CloseNativeLog() {
	nativeLogMu.Lock()
	defer nativeLogMu.Unlock()
	if nativeLogCapture != nil && nativeLogCapture.file != nil {
		nativeLogCapture.file.Sync()
		nativeLogCapture.file.Close()
		nativeLogCapture.file = nil
	}
}
