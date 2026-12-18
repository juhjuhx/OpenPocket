package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Gate A3 Closure — Reviewer REQUEST_CHANGES reproductions. RED first.

func closureRuntime(s *httptest.Server, journal string) *Runtime {
	return a3Runtime(s, journal)
}

func TestMultiTurnTaskUsesDistinctRequestIDs(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var prompts int32
	var admID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			if admID == "" {
				w.Write([]byte(`{"data":[]}`))
				return
			}
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"msg_reply","type":"assistant","text":"ok"},{"id":"` + admID + `","type":"user"}]}`))
		case "/api/session/ses_test/prompt":
			atomic.AddInt32(&prompts, 1)
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, closureRuntime(up, journal))
	taskID := "task-long"
	for i := 1; i <= 3; i++ {
		body := fmt.Sprintf(`{"text":"turn-%d","intent":"chat","clientRequestID":"req-%d","taskID":"%s","session":"%s","turn":%d}`, i, i, taskID, "ses_test", i)
		if i == 1 {
			body = fmt.Sprintf(`{"text":"turn-%d","intent":"chat","clientRequestID":"req-%d","taskID":"%s"}`, i, i, taskID)
		}
		w := a3Send(t, h, body)
		if w.Code != 200 {
			t.Fatalf("turn %d: %d %s", i, w.Code, w.Body.String())
		}
		var last string
		for p := 0; p < 10; p++ {
			req := httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
			resp := httptest.NewRecorder()
			h.ServeHTTP(resp, req)
			last = resp.Body.String()
			if strings.Contains(last, `"outcome":"succeeded"`) {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !strings.Contains(last, `"outcome":"succeeded"`) {
			t.Fatalf("turn %d poll: %s", i, last)
		}
	}
	if atomic.LoadInt32(&prompts) != 3 {
		t.Fatalf("prompts=%d want 3", atomic.LoadInt32(&prompts))
	}
	j, _ := openJournal(journal)
	snap := j.snapshot()
	if len(snap.Requests) != 3 {
		t.Fatalf("requests=%d want 3; tasks=%d", len(snap.Requests), len(snap.Tasks))
	}
	for i := 1; i <= 3; i++ {
		r := snap.Requests[fmt.Sprintf("req-%d", i)]
		if r == nil || r.TaskID != taskID || r.Turn != i {
			t.Fatalf("request %d missing/wrong: %+v", i, r)
		}
	}
	if snap.Tasks[taskID] == nil || snap.Tasks[taskID].ActiveRequestID != "req-3" {
		t.Fatalf("active turn not explicit: %+v", snap.Tasks[taskID])
	}
	if w := a3Send(t, h, `{"text":"turn-3","intent":"chat","clientRequestID":"req-3","taskID":"task-long","session":"ses_test","turn":3}`); w.Code != 200 {
		t.Fatalf("retry %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&prompts) != 3 {
		t.Fatalf("retry caused a new prompt: %d", atomic.LoadInt32(&prompts))
	}
	if w := a3Send(t, h, `{"text":"DIFFERENT","clientRequestID":"req-3","taskID":"task-long","session":"ses_test","turn":3}`); w.Code != 409 {
		t.Fatalf("different payload accepted: %d", w.Code)
	}
}

func TestActiveTurnIsExplicitNotMapOrder(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	s, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.update(func(j *Journal) error {
		j.Tasks["task-a"] = &Task{TaskID: "task-a", ClientRequestID: "req-one", RuntimeSessionID: "ses_shared", State: TaskSucceeded, UpdatedAt: "2026-01-01T00:00:00Z"}
		j.Tasks["task-b"] = &Task{TaskID: "task-b", ClientRequestID: "req-two", RuntimeSessionID: "ses_shared", State: TaskSucceeded, UpdatedAt: "2026-01-02T00:00:00Z"}
		j.Active["ses_shared"] = "req-one"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	snap := s.snapshot()
	if got := activeRequestForSession(snap, "ses_shared"); got != "req-one" {
		t.Fatalf("active request not explicit: %q", got)
	}
}

func TestV1JournalMigratesWithoutLoss(t *testing.T) {
	p := filepath.Join(t.TempDir(), "journal.json")
	v1 := `{"schemaVersion":1,"updatedAt":"2026-01-01T00:00:00Z","tasks":{"req-old":{"taskID":"req-old","clientRequestID":"req-old","runtimeSessionID":"ses_old","admissionID":"msg_old","state":"succeeded","payloadHash":"h","updatedAt":"2026-01-01T00:00:00Z"}}}`
	if err := os.WriteFile(p, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := openJournal(p)
	if err != nil {
		t.Fatal(err)
	}
	snap := s.snapshot()
	if snap.SchemaVersion != 2 {
		t.Fatalf("schema=%d want 2", snap.SchemaVersion)
	}
	old := snap.Requests["req-old"]
	if old == nil || old.AdmissionID != "msg_old" || old.SessionID != "ses_old" || old.PayloadHash != "h" {
		t.Fatalf("v1 task lost during migration: %+v", old)
	}
	if activeRequestForSession(snap, "ses_old") != "req-old" {
		t.Fatal("migration did not build active mapping")
	}
}

func TestAdmissionRecoveryAfterPrompt502(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var prompts int32
	var expectedID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"msg_reply","type":"assistant","text":"done"},{"id":"` + expectedID + `","type":"user"}]}`))
		case "/api/session/ses_test/prompt":
			atomic.AddInt32(&prompts, 1)
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			expectedID, _ = in["id"].(string)
			w.WriteHeader(502) // runtime accepted; bridge never saw the ack
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, closureRuntime(up, journal))
	w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if w.Code != 502 || !strings.Contains(w.Body.String(), "unknown") {
		t.Fatalf("send %d %s", w.Code, w.Body.String())
	}
	j, _ := openJournal(journal)
	if r := j.snapshot().Requests["req-1"]; r == nil || r.ExpectedAdmissionID == "" {
		t.Fatalf("expected admission not persisted: %+v", r)
	}
	h2 := testHandler(t, closureRuntime(up, journal))
	r := httptest.NewRequest("POST", "http://localhost/pocket/resume", strings.NewReader(`{"session":"ses_test","requestID":"req-1"}`))
	r.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	h2.ServeHTTP(w2, r)
	if w2.Code != 200 || !strings.Contains(w2.Body.String(), "succeeded") {
		t.Fatalf("resume %d %s", w2.Code, w2.Body.String())
	}
	if atomic.LoadInt32(&prompts) != 1 {
		t.Fatalf("automatic resend: prompts=%d", atomic.LoadInt32(&prompts))
	}
}

func TestTerminalStateDoesNotRegressOnShortPage(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var page int32
	var admissionID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			if atomic.AddInt32(&page, 1) <= 3 {
				w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"` + admissionID + `","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_short","type":"assistant","text":"partial"}]}`))
			}
		case "/api/session/ses_test/prompt":
			admissionID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm1")
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, closureRuntime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if !strings.Contains(w.Body.String(), `"outcome":"succeeded"`) {
			t.Fatalf("poll %d regressed: %s", i, w.Body.String())
		}
	}
	j, _ := openJournal(journal)
	if r := j.snapshot().Requests["req-1"]; r == nil || r.State != TaskSucceeded {
		t.Fatalf("terminal state regressed: %+v", r)
	}
}

func TestUnknownActiveRequestBlocksNewSubmission(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	s, _ := openJournal(journal)
	if err := s.update(func(j *Journal) error {
		j.Tasks["task-x"] = &Task{TaskID: "task-x", ClientRequestID: "req-unknown", RuntimeSessionID: "ses_test", State: TaskUnknown}
		j.Requests["req-unknown"] = &Request{RequestID: "req-unknown", TaskID: "task-x", SessionID: "ses_test", State: TaskUnknown}
		j.Active["ses_test"] = "req-unknown"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	up := a3Upstream(f)
	defer up.Close()
	h := testHandler(t, closureRuntime(up, journal))
	w := a3Send(t, h, `{"text":"new","clientRequestID":"req-new","taskID":"task-x","session":"ses_test"}`)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "unknown") {
		t.Fatalf("unknown active allowed new submit: %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&f.prompts) != 0 {
		t.Fatalf("prompt called %d times", atomic.LoadInt32(&f.prompts))
	}
}

func TestSaveJournalRenameSyncFailureKeepsMemoryConsistent(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	s, _ := openJournal(journal)
	oldSync := journalDirSync
	journalDirSync = func(f *os.File) error { return fmt.Errorf("injected dir sync failure") }
	t.Cleanup(func() { journalDirSync = oldSync })
	err := s.update(func(j *Journal) error {
		j.Tasks["req-1"] = &Task{TaskID: "req-1", ClientRequestID: "req-1", State: TaskAdmitted}
		return nil
	})
	if err == nil {
		t.Fatal("dir sync failure was silently accepted")
	}
	if s.snapshot().Tasks["req-1"] == nil {
		t.Fatal("memory rolled back although rename already committed the file")
	}
	b, _ := os.ReadFile(journal)
	if !strings.Contains(string(b), "req-1") {
		t.Fatal("disk does not match memory after rename")
	}
}
