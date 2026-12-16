package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Gate A3 — durable bridge integration. RED first.

func testPromptID(r *http.Request) string {
	b, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(b))
	var in map[string]any
	json.Unmarshal(b, &in)
	id, _ := in["id"].(string)
	return id
}

func writeTestAdmission(w http.ResponseWriter, r *http.Request, fallback string) {
	id := testPromptID(r)
	if id == "" {
		id = fallback
	}
	parts := strings.Split(r.URL.Path, "/")
	sid := parts[3]
	json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
		"id": id, "sessionID": sid, "type": "user", "delivery": "steer"}})
}

func testHandler(t *testing.T, rt *Runtime) http.Handler {
	if rt.Journal == "" {
		rt.Journal = filepath.Join(t.TempDir(), "journal.json")
	}
	return newHandler(rt)
}

type a3Fixture struct {
	prompts int32
	creates int32
	stops   int32
	session string
	admID   string
	loc     string
	msgs    string
}

func a3Upstream(f *a3Fixture) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			if loc, ok := in["location"].(map[string]any); ok {
				if d, ok := loc["directory"].(string); ok {
					f.loc = d
				}
			}
			atomic.AddInt32(&f.creates, 1)
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "location": map[string]string{"directory": f.loc}}})
		case "/api/session/ses_test":
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "location": map[string]string{"directory": f.loc}}})
		case "/api/session/ses_test/message":
			w.Write([]byte(strings.ReplaceAll(f.msgs, "msg_adm", f.admID)))
		case "/api/session/ses_test/prompt":
			atomic.AddInt32(&f.prompts, 1)
			if id := testPromptID(r); id != "" {
				f.admID = id
			}
			writeTestAdmission(w, r, f.admID)
		case "/api/session/ses_test/interrupt":
			atomic.AddInt32(&f.stops, 1)
			w.Write([]byte(`{"interrupted":true}`))
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
}

func a3Runtime(s *httptest.Server, journal string) *Runtime {
	return &Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace", Repo: "/repo", Journal: journal}
}

func a3Send(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSubmitIsIdempotentByClientRequestID(t *testing.T) {
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, ""))
	first := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if first.Code != 200 {
		t.Fatalf("first send %d %s", first.Code, first.Body.String())
	}
	second := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if second.Code != 200 || !strings.Contains(second.Body.String(), `"reused":true`) {
		t.Fatalf("second send %d %s", second.Code, second.Body.String())
	}
	if atomic.LoadInt32(&f.prompts) != 1 {
		t.Fatalf("prompt called %d times", atomic.LoadInt32(&f.prompts))
	}
}

func TestClientRequestIDReuseWithDifferentPayloadRejected(t *testing.T) {
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, ""))
	if w := a3Send(t, h, `{"text":"one","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("first %d", w.Code)
	}
	w := a3Send(t, h, `{"text":"two","clientRequestID":"req-1"}`)
	if w.Code != 409 {
		t.Fatalf("different payload accepted: %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&f.prompts) != 1 {
		t.Fatalf("prompt called %d times", atomic.LoadInt32(&f.prompts))
	}
}

func TestTaskIntentPersistedBeforeCreate(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	// Inspect the journal from inside the create handler via a wrapping server.
	seen := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/session" {
			b, _ := os.ReadFile(journal)
			seen = strings.Contains(string(b), `"state": "prepared"`) && strings.Contains(string(b), "req-1")
		}
		s.Config.Handler.ServeHTTP(w, r)
	}))
	defer srv.Close()
	h := testHandler(t, a3Runtime(srv, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d %s", w.Code, w.Body.String())
	}
	if !seen {
		t.Fatal("task intent was not on disk before create")
	}
}

func TestRestartReloadsTaskAndMessages(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	h2 := testHandler(t, a3Runtime(s, journal))
	r := httptest.NewRequest("GET", "http://localhost/pocket/tasks", nil)
	w := httptest.NewRecorder()
	h2.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"admissionID"`) {
		t.Fatalf("tasks after restart %d %s", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
	w = httptest.NewRecorder()
	h2.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("restored session not resolvable: %d %s", w.Code, w.Body.String())
	}
}

func TestPersistenceFailureDoesNotClaimAdmitted(t *testing.T) {
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	dir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(dir, []byte("block"), 0o600); err != nil {
		t.Fatal(err)
	}
	rt := a3Runtime(s, filepath.Join(dir, "journal.json"))
	h := newHandler(rt) // no testHandler: deliberately broken path
	w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if w.Code != 503 {
		t.Fatalf("claimed submitted despite persistence failure: %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&f.prompts) != 0 {
		t.Fatalf("prompt called %d times after persistence failure", atomic.LoadInt32(&f.prompts))
	}
}

func TestCorruptJournalIsExplicit(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	if err := os.WriteFile(journal, []byte(`{"schemaVersion":1,"tasks":`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := newHandler(a3Runtime(s, journal))
	r := httptest.NewRequest("GET", "http://localhost/pocket/status", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"journal":"unavailable"`) {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
	w = a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "journal") {
		t.Fatalf("corrupt journal send %d %s", w.Code, w.Body.String())
	}
}

func TestReconcileUsesAdmissionCorrelatedIdle(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"cursor":{"next":"","previous":""},"data":[{"id":"msg_new_idle","type":"idle","outcome":"failed"},{"id":"msg_assistant","type":"assistant","content":[{"type":"text","text":"answer"}]},{"id":"msg_adm","type":"user"},{"id":"msg_old_idle","type":"idle","outcome":"succeeded"}]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"outcome":"failed"`) {
		t.Fatalf("messages %d %s", w.Code, w.Body.String())
	}
	j, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	task := j.snapshot().Tasks["req-1"]
	if task == nil || task.State != TaskFailed || task.Outcome != "failed" {
		t.Fatalf("task not reconciled: %+v", task)
	}
}

func TestStopPersistsStopRequestedBeforeInterrupt(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	r := httptest.NewRequest("POST", "http://localhost/pocket/stop", strings.NewReader(`{"session":"ses_test"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("stop %d %s", w.Code, w.Body.String())
	}
	j, _ := openJournal(journal)
	task := j.snapshot().Tasks["req-1"]
	if task == nil || task.State != TaskStopRequested {
		t.Fatalf("stop intent not persisted: %+v", task)
	}
	if atomic.LoadInt32(&f.stops) != 1 {
		t.Fatalf("interrupt called %d times", atomic.LoadInt32(&f.stops))
	}
}
