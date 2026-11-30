package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Gate A3 durable journal: one versioned JSON snapshot, atomically replaced.
// No SQLite and no third-party dependency.

const journalSchemaVersion = 1

const (
	TaskPrepared           = "prepared"
	TaskSubmitting         = "submitting"
	TaskAdmitted           = "admitted"
	TaskRunning            = "running"
	TaskAwaitingPermission = "awaiting_permission"
	TaskStopRequested      = "stop_requested"
	TaskSucceeded          = "succeeded"
	TaskFailed             = "failed"
	TaskInterrupted        = "interrupted"
	TaskUnknown            = "unknown"
)

type Journal struct {
	SchemaVersion int              `json:"schemaVersion"`
	Tasks         map[string]*Task `json:"tasks"`
	UpdatedAt     string           `json:"updatedAt"`
}

type Task struct {
	TaskID           string `json:"taskID"`
	ClientRequestID  string `json:"clientRequestID"`
	RuntimeSessionID string `json:"runtimeSessionID,omitempty"`
	AdmissionID      string `json:"admissionID,omitempty"`
	ProviderID       string `json:"providerID,omitempty"`
	ModelID          string `json:"modelID,omitempty"`
	Workspace        string `json:"workspace,omitempty"`
	Delivery         string `json:"delivery,omitempty"`
	State            string `json:"state"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	Checkpoint       string `json:"checkpoint,omitempty"`
	Outcome          string `json:"outcome,omitempty"`
	Error            string `json:"error,omitempty"`
	PayloadHash      string `json:"payloadHash,omitempty"`
}

type JournalStore struct {
	mu      sync.Mutex
	path    string
	data    Journal
	loadErr error
}

// Broken returns the load error when a journal could not be read. Such a store
// must never be used to claim that work was safely submitted.
func (s *JournalStore) Broken() error {
	if s == nil {
		return errors.New("journal not configured")
	}
	return s.loadErr
}

func cloneJournal(j Journal) Journal {
	b, e := json.Marshal(j)
	if e != nil {
		return Journal{SchemaVersion: journalSchemaVersion, Tasks: map[string]*Task{}}
	}
	var out Journal
	if json.Unmarshal(b, &out) != nil || out.Tasks == nil {
		out.Tasks = map[string]*Task{}
	}
	return out
}

func saveJournal(path string, j Journal) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".journal-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			os.Remove(tmp)
		}
	}()
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	ok = true
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// openJournal never silently resets a corrupt journal: the caller must report
// the error and refuse to claim that work was safely submitted.
func openJournal(path string) (*JournalStore, error) {
	if path == "" {
		return nil, errors.New("journal path is required")
	}
	s := &JournalStore{path: path, data: Journal{SchemaVersion: journalSchemaVersion, Tasks: map[string]*Task{}}}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		s.loadErr = err
		return s, err
	}
	var loaded Journal
	if err = json.Unmarshal(b, &loaded); err != nil {
		s.loadErr = errors.New("corrupt journal: " + err.Error())
		return s, s.loadErr
	}
	if loaded.SchemaVersion != journalSchemaVersion {
		s.loadErr = errors.New("unsupported journal schemaVersion")
		return s, s.loadErr
	}
	if loaded.Tasks == nil {
		loaded.Tasks = map[string]*Task{}
	}
	s.data = loaded
	return s, nil
}

// update serializes all mutations. A failed save restores the previous
// in-memory state so memory never claims what disk does not contain.
func (s *JournalStore) update(fn func(*Journal) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		return s.loadErr
	}
	backup := cloneJournal(s.data)
	if err := fn(&s.data); err != nil {
		s.data = backup
		return err
	}
	s.data.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := saveJournal(s.path, s.data); err != nil {
		s.data = backup
		return err
	}
	return nil
}

func (s *JournalStore) snapshot() Journal {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneJournal(s.data)
}
