package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// OpenPocket A3 Final Closure — independent restart and permission regressions. RED first.

func pollTerminal(h http.Handler, session string, want string) string {
	for i := 0; i < 30; i++ {
		r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session="+session, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), `"outcome":"`+want+`"`) {
			return w.Body.String()
		}
		time.Sleep(10 * time.Millisecond)
	}
	return ""
}

func TestFinalRestartAfterSucceededAllowsNextTurn(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var prompts int32
	var admID string
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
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
			writeTestAdmission(w, r, "msg_final")
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}
	up := httptest.NewServer(http.HandlerFunc(handler))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"turn-1","clientRequestID":"req-1","taskID":"task-final"}`); w.Code != 200 {
		t.Fatalf("turn1 %d %s", w.Code, w.Body.String())
	}
	if pollTerminal(h, "ses_test", "succeeded") == "" {
		t.Fatal("turn1 did not reach succeeded")
	}
	// Real Bridge restart with the same journal.
	h2 := testHandler(t, a3Runtime(up, journal))
	w := a3Send(t, h2, `{"text":"turn-2","clientRequestID":"req-2","taskID":"task-final","session":"ses_test","turn":2}`)
	if w.Code != 200 {
		t.Fatalf("turn2 after restart %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&prompts) != 2 {
		t.Fatalf("prompts=%d want 2", atomic.LoadInt32(&prompts))
	}
	j, _ := openJournal(journal)
	for id, req := range j.snapshot().Requests {
		if req.State == TaskPrepared && req.SessionID == "" {
			t.Fatalf("dangling prepared request %s", id)
		}
	}
}

func TestFinalResumeAfter502ThenNextTurn(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var prompts int32
	var admID string
	failFirst := int32(1)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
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
			if atomic.SwapInt32(&failFirst, 0) == 1 {
				w.WriteHeader(502)
				return
			}
			writeTestAdmission(w, r, "msg_final")
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	send := a3Send(t, h, `{"text":"turn-1","clientRequestID":"req-1","taskID":"task-resume"}`)
	if send.Code != 502 {
		t.Fatalf("send %d %s", send.Code, send.Body.String())
	}
	h2 := testHandler(t, a3Runtime(up, journal))
	r := httptest.NewRequest("POST", "http://localhost/pocket/resume", strings.NewReader(`{"session":"ses_test","requestID":"req-1"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h2.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "succeeded") {
		t.Fatalf("resume %d %s", w.Code, w.Body.String())
	}
	w = a3Send(t, h2, `{"text":"turn-2","clientRequestID":"req-2","taskID":"task-resume","session":"ses_test","turn":2}`)
	if w.Code != 200 {
		t.Fatalf("turn2 after resume %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&prompts) != 2 {
		t.Fatalf("prompts=%d want 2", atomic.LoadInt32(&prompts))
	}
}

func TestFinalPendingPermissionEntersAwaitingAndResolves(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var admID string
	pending := int32(1)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case r.URL.Path == "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test/message":
			if admID == "" {
				w.Write([]byte(`{"data":[]}`))
				return
			}
			data := `[{"id":"msg_idle","type":"idle","outcome":""},{"id":"msg_reply","type":"assistant","text":"partial"},{"id":"` + admID + `","type":"user"}]`
			if atomic.LoadInt32(&pending) == 0 {
				data = `[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"msg_reply","type":"assistant","text":"done"},{"id":"` + admID + `","type":"user"}]`
			}
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":` + data + `}`))
		case r.URL.Path == "/api/session/ses_test/permission" && r.Method == "GET":
			if atomic.LoadInt32(&pending) == 1 {
				w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case r.URL.Path == "/api/session/ses_test/permission/perm-1/reply":
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			if in["decision"] != "once" {
				t.Errorf("decision=%v", in["decision"])
			}
			atomic.StoreInt32(&pending, 0)
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/session/ses_test/prompt":
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_final")
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-perm"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("messages %d %s", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("GET", "http://localhost/pocket/tasks", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `"awaitingPermission":true`) {
		t.Fatalf("tasks %s", w.Body.String())
	}
	// Duplicate submit must still be blocked while awaiting permission.
	if w = a3Send(t, h, `{"text":"again","clientRequestID":"req-2","taskID":"task-perm","session":"ses_test","turn":2}`); w.Code != 409 {
		t.Fatalf("duplicate submit accepted: %d", w.Code)
	}
	r = httptest.NewRequest("POST", "http://localhost/pocket/permission/reply", strings.NewReader(`{"session":"ses_test","requestID":"perm-1","decision":"approve"}`))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("reply %d %s", w.Code, w.Body.String())
	}
	if pollTerminal(h, "ses_test", "succeeded") == "" {
		t.Fatal("state did not resolve after approval")
	}
	j, _ := openJournal(journal)
	if req := j.snapshot().Requests["req-1"]; req == nil || req.State != TaskSucceeded {
		t.Fatalf("final state %+v", req)
	}
}
