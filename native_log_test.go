package main

import (
	"testing"
)

// T09 NATIVE_LOG_CAPTURE tests.

func TestNativeLogWriteAndSnapshot(t *testing.T) {
	nativeLogMu.Lock()
	nativeLogCapture = nil
	nativeLogMu.Unlock()

	initNativeLogCapture(t.TempDir())

	WriteNativeLog("runtime", "info", "child_spawned", "pid=1234")
	WriteNativeLog("bridge", "error", "port_conflict", "port=8787 already in use")

	evs := NativeLogSnapshot()
	if len(evs) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(evs))
	}
	if evs[0].Component != "runtime" {
		t.Fatalf("component mismatch: %q", evs[0].Component)
	}
	if evs[1].Event != "port_conflict" {
		t.Fatalf("event mismatch: %q", evs[1].Event)
	}
}

func TestNativeLogRedactSecrets(t *testing.T) {
	if got := redactLogLine("Authorization: Bearer sk-1234567890"); got != "[REDACTED_SECRET]" {
		t.Fatalf("authorization header should be redacted, got %q", got)
	}
	if got := redactLogLine("api_key=sk-abc123"); got != "[REDACTED_SECRET]" {
		t.Fatalf("api_key should be redacted, got %q", got)
	}
	if got := redactLogLine("runtime started on port 8787"); got != "runtime started on port 8787" {
		t.Fatalf("benign line should be preserved, got %q", got)
	}
	if got := redactLogLine("password=hunter2 from env"); got != "[REDACTED_SECRET]" {
		t.Fatalf("password should be redacted, got %q", got)
	}
}

func TestNativeLogBoundedLength(t *testing.T) {
	long := ""
	for i := 0; i < 1000; i++ {
		long += "x"
	}
	got := redactLogLine(long)
	if len(got) > 512 {
		t.Fatalf("line should be bounded to 512, got %d", len(got))
	}
}
