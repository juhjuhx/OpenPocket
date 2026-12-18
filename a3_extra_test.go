package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestResumeVerifiesRuntimeLocation(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	var wrong int32 = 1
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test":
			dir := "/repo/.gate-a1/workspace"
			if atomic.LoadInt32(&wrong) == 1 {
				dir = "/outside/workspace"
			}
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"` + dir + `"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(f.msgs))
		case "/api/session/ses_test/prompt":
			writeTestAdmission(w, r, "msg_adm")
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	call := func(w *httptest.ResponseRecorder) {
		r := httptest.NewRequest("POST", "http://localhost/pocket/resume", strings.NewReader(`{"session":"ses_test"}`))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
	}
	w := httptest.NewRecorder()
	call(w)
	if w.Code != 502 || !strings.Contains(w.Body.String(), "location") {
		t.Fatalf("wrong location accepted: %d %s", w.Code, w.Body.String())
	}
	atomic.StoreInt32(&wrong, 0)
	w = httptest.NewRecorder()
	call(w)
	if w.Code != 200 {
		t.Fatalf("correct location rejected: %d %s", w.Code, w.Body.String())
	}
}

func TestTasksEndpointExposesAwaitingPermission(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	s, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.update(func(j *Journal) error {
		j.Tasks["req-perm"] = &Task{TaskID: "req-perm", ClientRequestID: "req-perm", State: TaskAwaitingPermission}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	up := httptest.NewServer(http.NotFoundHandler())
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	r := httptest.NewRequest("GET", "http://localhost/pocket/tasks", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"awaitingPermission":true`) {
		t.Fatalf("tasks %d %s", w.Code, w.Body.String())
	}
}

func TestClientRequestIDGeneratedWhenAbsent(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	up := a3Upstream(f)
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	w := a3Send(t, h, `{"text":"hi"}`)
	if w.Code != 200 {
		t.Fatalf("send %d %s", w.Code, w.Body.String())
	}
	var out struct {
		TaskID string `json:"taskID"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil || !strings.HasPrefix(out.TaskID, "task-") {
		t.Fatalf("task id %q %v", out.TaskID, e)
	}
	j, _ := openJournal(journal)
	if len(j.snapshot().Tasks) != 1 || atomic.LoadInt32(&f.prompts) != 1 {
		t.Fatalf("tasks=%d prompts=%d", len(j.snapshot().Tasks), atomic.LoadInt32(&f.prompts))
	}
}
