package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Gate B1 — reviewer reproductions and runtime contract corrections. RED first.

func b1Fixture(t *testing.T, journal string, pending *int32, wrongLocation *bool) http.Handler {
	var admID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
			dir := "/repo/.gate-a1/workspace"
			if wrongLocation != nil && *wrongLocation {
				dir = "/outside/workspace"
			}
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"` + dir + `"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_reply","type":"assistant","text":"partial"},{"id":"` + admID + `","type":"user"}]}`))
		case "/api/session/ses_test/prompt":
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case "/api/session/ses_test/permission":
			if pending != nil && *pending == 1 {
				w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case "/api/session/ses_test/permission/perm-1/reply":
			if pending != nil {
				*pending = 0
			}
			w.Write([]byte(`{}`))
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	return testHandler(t, a3Runtime(up, journal))
}

func b1Get(h http.Handler, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://localhost"+path, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func b1Reply(h http.Handler, session string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://localhost/pocket/permission/reply", strings.NewReader(`{"session":"`+session+`","requestID":"perm-1","decision":"approve"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestB1ApprovedPermissionResolvesToRunning(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	pending := int32(1)
	var admID string
	// Build the handler explicitly so the fixture pointer is shared.
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_reply","type":"assistant","text":"partial"},{"id":"` + admID + `","type":"user"}]}`))
		case "/api/session/ses_test/prompt":
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case "/api/session/ses_test/permission":
			if pending == 1 {
				w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case "/api/session/ses_test/permission/perm-1/reply":
			pending = 0
			w.Write([]byte(`{}`))
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-b1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	first := b1Get(h, "/pocket/messages?session=ses_test")
	if !strings.Contains(first.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("not awaiting: %s", first.Body.String())
	}
	if w := b1Reply(h, "ses_test"); w.Code != 200 {
		t.Fatalf("reply %d %s", w.Code, w.Body.String())
	}
	second := b1Get(h, "/pocket/messages?session=ses_test")
	if strings.Contains(second.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("stale awaiting after approval: %s", second.Body.String())
	}
	if !strings.Contains(second.Body.String(), `"state":"running"`) {
		t.Fatalf("expected running after approval: %s", second.Body.String())
	}
}

func TestB1PermissionEndpointsVerifyRuntimeLocation(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	seedOwnedSession(t, journal, "ses_test", "/repo/.gate-a1/workspace")
	wrong := true
	h := b1Fixture(t, journal, nil, &wrong)
	if code := b1Get(h, "/pocket/permissions?session=ses_test").Code; code != 502 && code != 404 {
		t.Fatalf("foreign runtime location list = %d", code)
	}
	if code := b1Reply(h, "ses_test").Code; code != 502 && code != 404 {
		t.Fatalf("foreign runtime location reply = %d", code)
	}
}

func TestB1ConcurrentMessagesAndReplyNoRace(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	pending := int32(1)
	var admID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"` + admID + `","type":"user"}]}`))
		case "/api/session/ses_test/prompt":
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case "/api/session/ses_test/permission":
			if atomic.LoadInt32(&pending) == 1 {
				w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case "/api/session/ses_test/permission/perm-1/reply":
			atomic.StoreInt32(&pending, 0)
			w.Write([]byte(`{}`))
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-b1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); b1Get(h, "/pocket/messages?session=ses_test") }()
		go func() { defer wg.Done(); b1Reply(h, "ses_test") }()
	}
	wg.Wait()
}
