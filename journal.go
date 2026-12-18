package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Gate A3 durable journal: one versioned JSON snapshot, atomically replaced.
// v2 separates long-lived Task, per-submission Request and explicit active turn.
// No SQLite and no third-party dependency.

const journalSchemaVersion = 2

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
	SchemaVersion int                 `json:"schemaVersion"`
	Tasks         map[string]*Task    `json:"tasks"`    // taskID -> long-lived task
	Requests      map[string]*Request `json:"requests"` // requestID -> one logical submission
	Active        map[string]string   `json:"active"`   // sessionID -> active requestID
	UpdatedAt     string              `json:"updatedAt"`
	MigratedFrom  int                 `json:"migratedFrom,omitempty"`
}

type Task struct {
	TaskID           string `json:"taskID"`
	ClientRequestID  string `json:"clientRequestID,omitempty"`
	RuntimeSessionID string `json:"runtimeSessionID,omitempty"`
	SessionID        string `json:"sessionID,omitempty"`
	ActiveRequestID  string `json:"activeRequestID,omitempty"`
	Turns            int    `json:"turns,omitempty"`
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

// Request is one logical submission inside a Task. Retrying the same request
// reuses this record; a new turn always gets a new requestID.
type Request struct {
	RequestID           string `json:"requestID"`
	TaskID              string `json:"taskID"`
	SessionID           string `json:"sessionID,omitempty"`
	Turn                int    `json:"turn"`
	State               string `json:"state"`
	Outcome             string `json:"outcome,omitempty"`
	PayloadHash         string `json:"payloadHash,omitempty"`
	ExpectedAdmissionID string `json:"expectedAdmissionID,omitempty"`
	AdmissionID         string `json:"admissionID,omitempty"`
	Delivery            string `json:"delivery,omitempty"`
	ProviderID          string `json:"providerID,omitempty"`
	ModelID             string `json:"modelID,omitempty"`
	AgentID             string `json:"agentID,omitempty"`
	Checkpoint          string `json:"checkpoint,omitempty"`
	Error               string `json:"error,omitempty"`
	Terminal            bool   `json:"terminal,omitempty"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

func isTerminalState(s string) bool {
	return s == TaskSucceeded || s == TaskFailed || s == TaskInterrupted
}

// validTransition forbids a confirmed terminal result from regressing into an
// in-flight or unknown state. Unknown and stop_requested may still resolve to
// a real terminal outcome.
func validTransition(from, to string) bool {
	if from == to {
		return true
	}
	if isTerminalState(from) {
		return false
	}
	switch from {
	case "", TaskPrepared, TaskSubmitting, TaskAdmitted, TaskRunning, TaskAwaitingPermission, TaskStopRequested, TaskUnknown:
		return to == TaskPrepared || to == TaskSubmitting || to == TaskAdmitted || to == TaskRunning ||
			to == TaskAwaitingPermission || to == TaskStopRequested || to == TaskUnknown ||
			to == TaskSucceeded || to == TaskFailed || to == TaskInterrupted
	default:
		return false
	}
}

// activeRequestForSession is the single explicit source for "which turn is
// active". It never picks a task by iterating a map.
func activeRequestForSession(j Journal, session string) string {
	return j.Active[session]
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
		return emptyJournal()
	}
	var out Journal
	if json.Unmarshal(b, &out) != nil {
		return emptyJournal()
	}
	if out.Tasks == nil {
		out.Tasks = map[string]*Task{}
	}
	if out.Requests == nil {
		out.Requests = map[string]*Request{}
	}
	if out.Active == nil {
		out.Active = map[string]string{}
	}
	return out
}

func emptyJournal() Journal {
	return Journal{SchemaVersion: journalSchemaVersion, Tasks: map[string]*Task{}, Requests: map[string]*Request{}, Active: map[string]string{}}
}

// journalDirSync is injectable so a directory-sync failure after a successful
// rename can be tested without touching real filesystems.
var journalDirSync = func(d *os.File) error { return d.Sync() }

// saveJournal returns renamed=true once the replacement is on disk. A later
// directory sync error must NOT roll memory back, because disk already has the
// new content; the caller must still report that durability is unconfirmed.
func saveJournal(path string, j Journal) (renamed bool, err error) {
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return false, err
	}
	f, err := os.CreateTemp(dir, ".journal-*")
	if err != nil {
		return false, err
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
		return false, err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return false, err
	}
	if err = f.Chmod(0o600); err != nil {
		f.Close()
		return false, err
	}
	if err = f.Close(); err != nil {
		return false, err
	}
	if err = os.Rename(tmp, path); err != nil {
		return false, err
	}
	ok = true
	d, err := os.Open(dir)
	if err != nil {
		return true, err
	}
	defer d.Close()
	return true, journalDirSync(d)
}

// migrateV1 converts legacy one-record-per-task journals without losing data.
// Deterministic rule for a shared session: latest UpdatedAt wins, ties break
// by requestID ascending.
func migrateV1(raw []byte) (Journal, error) {
	var old struct {
		UpdatedAt string           `json:"updatedAt"`
		Tasks     map[string]*Task `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &old); err != nil {
		return Journal{}, err
	}
	out := emptyJournal()
	out.MigratedFrom = 1
	out.UpdatedAt = old.UpdatedAt
	latest := map[string]string{}
	latestTime := map[string]string{}
	for id, t := range old.Tasks {
		if t == nil {
			continue
		}
		taskID := t.TaskID
		if taskID == "" {
			taskID = id
		}
		reqID := t.ClientRequestID
		if reqID == "" {
			reqID = id
		}
		session := t.RuntimeSessionID
		if session == "" {
			session = t.SessionID
		}
		cp := *t
		cp.TaskID = taskID
		cp.ClientRequestID = reqID
		cp.RuntimeSessionID = session
		cp.SessionID = session
		cp.ActiveRequestID = reqID
		cp.Turns = 1
		out.Tasks[taskID] = &cp
		r := &Request{RequestID: reqID, TaskID: taskID, SessionID: session, Turn: 1,
			State: t.State, Outcome: t.Outcome, PayloadHash: t.PayloadHash,
			AdmissionID: t.AdmissionID, Delivery: t.Delivery, ProviderID: t.ProviderID,
			ModelID: t.ModelID, Checkpoint: t.Checkpoint, Error: t.Error,
			Terminal: isTerminalState(t.State), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}
		if r.CreatedAt == "" {
			r.CreatedAt = old.UpdatedAt
		}
		if r.UpdatedAt == "" {
			r.UpdatedAt = old.UpdatedAt
		}
		out.Requests[reqID] = r
		if session != "" {
			prev, has := latestTime[session]
			if !has || r.UpdatedAt > prev || (r.UpdatedAt == prev && reqID < latest[session]) {
				latestTime[session] = r.UpdatedAt
				latest[session] = reqID
			}
		}
	}
	for session, reqID := range latest {
		out.Active[session] = reqID
	}
	return out, nil
}

// openJournal never silently resets a corrupt journal: the caller must report
// the error and refuse to claim that work was safely submitted. A v1 journal
// is migrated explicitly and persisted before use.
func openJournal(path string) (*JournalStore, error) {
	if path == "" {
		return nil, errors.New("journal path is required")
	}
	s := &JournalStore{path: path, data: emptyJournal()}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		s.loadErr = err
		return s, err
	}
	var probe struct {
		SchemaVersion int `json:"schemaVersion"`
	}
	if err = json.Unmarshal(b, &probe); err != nil {
		s.loadErr = errors.New("corrupt journal: " + err.Error())
		return s, s.loadErr
	}
	if probe.SchemaVersion == 1 {
		migrated, e := migrateV1(b)
		if e != nil {
			s.loadErr = errors.New("corrupt v1 journal: " + e.Error())
			return s, s.loadErr
		}
		if _, e = saveJournal(path, migrated); e != nil {
			s.loadErr = errors.New("journal migration failed: " + e.Error())
			return s, s.loadErr
		}
		s.data = migrated
		return s, nil
	}
	if probe.SchemaVersion != journalSchemaVersion {
		s.loadErr = errors.New("unsupported journal schemaVersion")
		return s, s.loadErr
	}
	var loaded Journal
	if err = json.Unmarshal(b, &loaded); err != nil {
		s.loadErr = errors.New("corrupt journal: " + err.Error())
		return s, s.loadErr
	}
	s.data = cloneJournal(loaded)
	return s, nil
}

// update serializes all mutations. A failed save rolls memory back ONLY when
// the rename never happened; after a rename, disk and memory must stay matched
// while the error is still reported to the caller.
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
	renamed, err := saveJournal(s.path, s.data)
	if err != nil {
		if !renamed {
			s.data = backup
		}
		return err
	}
	return nil
}

func (s *JournalStore) snapshot() Journal {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneJournal(s.data)
}

// sortedRequests gives a deterministic view for endpoints and tests; it never
// decides which turn is active.
func sortedRequests(j Journal) []*Request {
	out := make([]*Request, 0, len(j.Requests))
	for _, r := range j.Requests {
		out = append(out, r)
	}
	sort.Slice(out, func(i, k int) bool { return out[i].CreatedAt < out[k].CreatedAt })
	return out
}
