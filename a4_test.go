package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// OpenPocket A4 — reviewer reproductions. RED first.

func seedOwnedSession(t *testing.T, journal, session, workspace string) {
	s, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.update(func(j *Journal) error {
		now := "2026-01-01T00:00:00Z"
		j.Tasks["task-owned"] = &Task{TaskID: "task-owned", ClientRequestID: "req-owned", RuntimeSessionID: session, SessionID: session, Workspace: workspace, ActiveRequestID: "req-owned", Turns: 1, State: TaskAwaitingPermission, CreatedAt: now, UpdatedAt: now}
		j.Requests["req-owned"] = &Request{RequestID: "req-owned", TaskID: "task-owned", SessionID: session, Turn: 1, State: TaskAwaitingPermission, CreatedAt: now, UpdatedAt: now}
		j.Active[session] = "req-owned"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPermissionEndpointsRequireRegisteredSession(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	seedOwnedSession(t, journal, "ses_owned", "/repo/.gate-a1/workspace")
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/session/ses_owned":
			w.Write([]byte(`{"data":{"id":"ses_owned","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case strings.HasSuffix(r.URL.Path, "/permission") && r.Method == "GET":
			w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
		case strings.HasSuffix(r.URL.Path, "/reply"):
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	get := func(session string) int {
		r := httptest.NewRequest("GET", "http://localhost/pocket/permissions?session="+session, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	post := func(session string) int {
		r := httptest.NewRequest("POST", "http://localhost/pocket/permission/reply", strings.NewReader(`{"session":"`+session+`","requestID":"perm-1","decision":"approve"}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code := get("ses_foreign"); code != 404 {
		t.Fatalf("foreign session permission list = %d", code)
	}
	if code := post("ses_foreign"); code != 404 {
		t.Fatalf("foreign session permission reply = %d", code)
	}
	if code := get("ses_owned"); code != 200 {
		t.Fatalf("owned session permission list = %d", code)
	}
	// Workspace mismatch must also be rejected.
	j, _ := openJournal(journal)
	if err := j.update(func(jr *Journal) error {
		jr.Tasks["task-owned"].Workspace = "/outside/workspace"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	h2 := testHandler(t, a3Runtime(up, journal))
	r := httptest.NewRequest("GET", "http://localhost/pocket/permissions?session=ses_owned", nil)
	w := httptest.NewRecorder()
	h2.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("workspace mismatch permission list = %d", w.Code)
	}
}

func TestRequestIDAtomicityUnderConcurrency(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var prompts int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			n := atomic.AddInt32(&prompts, 1)
			w.Write([]byte(fmt.Sprintf(`{"data":{"id":"ses_p%d","location":{"directory":"/repo/.gate-a1/workspace"}}}`, n)))
		case "/api/session/ses_p1/message", "/api/session/ses_p2/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			if strings.HasSuffix(r.URL.Path, "/prompt") {
				writeTestAdmission(w, r, "msg_atomic")
				return
			}
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	var wg sync.WaitGroup
	codes := make([]int, 24)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			w := a3Send(t, h, `{"text":"same","clientRequestID":"req-atomic"}`)
			codes[i] = w.Code
		}(i)
	}
	wg.Wait()
	for i, c := range codes {
		if c != 200 {
			t.Fatalf("code %d = %d", i, c)
		}
	}
	if atomic.LoadInt32(&prompts) != 1 {
		t.Fatalf("prompts=%d want 1", atomic.LoadInt32(&prompts))
	}
	j, _ := openJournal(journal)
	if n := len(j.snapshot().Requests); n != 1 {
		t.Fatalf("requests=%d want 1", n)
	}
	if w := a3Send(t, h, `{"text":"different","clientRequestID":"req-atomic"}`); w.Code != 409 {
		t.Fatalf("payload conflict = %d", w.Code)
	}
}

func TestRejectedSendLeavesNoPreparedRequest(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/model" {
			w.WriteHeader(502)
			return
		}
		http.NotFound(w, r)
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-fail"}`); w.Code != 502 {
		t.Fatalf("send %d", w.Code)
	}
	j, _ := openJournal(journal)
	req := j.snapshot().Requests["req-fail"]
	if req == nil || req.State != TaskFailed || !req.Terminal {
		t.Fatalf("rejected send left request unresolved: %+v", req)
	}
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-fail"}`); w.Code != 200 {
		t.Fatalf("replay after failure %d", w.Code)
	}
}
