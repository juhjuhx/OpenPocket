package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Gate A3 — durable journal store. RED first.

func TestJournalAtomicReplaceAndReload(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "journal.json")
	s, err := openJournal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.update(func(j *Journal) error {
		j.Tasks["task-1"] = &Task{TaskID: "task-1", ClientRequestID: "req-1", State: "prepared", PayloadHash: "hash-1"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"schemaVersion"`) || !strings.Contains(string(raw), "task-1") {
		t.Fatalf("journal not versioned/persisted: %s", raw)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".journal-*"))
	if len(matches) != 0 {
		t.Fatalf("temp files left behind: %v", matches)
	}
	s2, err := openJournal(p)
	if err != nil {
		t.Fatal(err)
	}
	snap := s2.snapshot()
	task := snap.Tasks["task-1"]
	if task == nil || task.ClientRequestID != "req-1" || task.State != "prepared" {
		t.Fatalf("task not reloaded: %+v", task)
	}
}

func TestJournalCorruptIsExplicitNotReset(t *testing.T) {
	p := filepath.Join(t.TempDir(), "journal.json")
	if err := os.WriteFile(p, []byte(`{"schemaVersion":1,"tasks":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openJournal(p); err == nil {
		t.Fatal("corrupt journal silently accepted")
	}
	raw, _ := os.ReadFile(p)
	if string(raw) != `{"schemaVersion":1,"tasks":` {
		t.Fatalf("corrupt journal was overwritten: %s", raw)
	}
}

func TestJournalMutateRollsBackOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "journal.json")
	s, err := openJournal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.update(func(j *Journal) error {
		j.Tasks["kept"] = &Task{TaskID: "kept", State: "admitted", PayloadHash: "h"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// Make replacement fail while the file stays intact.
	if err = os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	err = s.update(func(j *Journal) error {
		j.Tasks["bad"] = &Task{TaskID: "bad", State: "prepared", PayloadHash: "h"}
		return nil
	})
	if err == nil {
		t.Fatal("save failure not reported")
	}
	snap := s.snapshot()
	if snap.Tasks["bad"] != nil || snap.Tasks["kept"] == nil {
		t.Fatalf("in-memory state diverged after failed save: %+v", snap.Tasks)
	}
}
