package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Gate A3 acceptance matrix — fixture layer. Real runtime probes are recorded
// separately in GATE-A3.md; these fixtures are explicitly not live provider tests.

func TestPromptFailureAfterCreateStaysUnknownWithoutResend(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_test/prompt":
			atomic.AddInt32(&f.prompts, 1)
			w.WriteHeader(502) // runtime may have accepted; bridge never saw the ack
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`)
	if w.Code != 502 || !strings.Contains(w.Body.String(), `"state":"unknown"`) {
		t.Fatalf("unknown result claimed otherwise: %d %s", w.Code, w.Body.String())
	}
	if w2 := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w2.Code != 200 {
		t.Fatalf("retry did not return stored state: %d %s", w2.Code, w2.Body.String())
	}
	if atomic.LoadInt32(&f.prompts) != 1 {
		t.Fatalf("automatic resend happened: %d prompts", atomic.LoadInt32(&f.prompts))
	}
	j, _ := openJournal(journal)
	if task := j.snapshot().Tasks["req-1"]; task == nil || task.State != TaskUnknown || task.RuntimeSessionID != "ses_test" {
		t.Fatalf("crash window not durable: %+v", task)
	}
}

func TestPaginationBeyond100KeepsAdmissionIdentity(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	page1 := []map[string]any{{"id": "msg_new_idle", "type": "idle", "outcome": "succeeded"}}
	for i := 99; i >= 1; i-- {
		page1 = append(page1, map[string]any{"id": fmt.Sprintf("msg_a%d", i), "type": "assistant", "text": "x"})
	}
	page1json, _ := json.Marshal(map[string]any{"cursor": map[string]string{"next": "tok-old", "previous": ""}, "data": page1})
	var admissionID string
	var mu sync.Mutex
	queries := []string{}
	var reads int32
	f := &a3Fixture{admID: "msg_adm", msgs: string(page1json)}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			mu.Lock()
			queries = append(queries, r.URL.RawQuery)
			mu.Unlock()
			if atomic.AddInt32(&reads, 1) == 1 {
				w.Write([]byte(`{"data":[]}`)) // timeline before submit
			} else if r.URL.Query().Get("cursor") == "tok-old" {
				page2 := `{"cursor":{"next":"","previous":"tok-new"},"data":[{"id":"msg_a0","type":"assistant","text":"first"},{"id":"` + admissionID + `","type":"user"},{"id":"msg_old_idle","type":"idle","outcome":"succeeded"}]}`
				w.Write([]byte(page2))
			} else {
				w.Write([]byte(f.msgs))
			}
		case "/api/session/ses_test/prompt":
			admissionID = testPromptID(r)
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
	r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("messages %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Outcome  string    `json:"outcome"`
		Messages []Message `json:"messages"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
		t.Fatal(e)
	}
	if len(out.Messages) != 103 || out.Outcome != "succeeded" {
		t.Fatalf("timeline=%d outcome=%q", len(out.Messages), out.Outcome)
	}
	mu.Lock()
	defer mu.Unlock()
	followed := false
	for _, q := range queries {
		if strings.Contains(q, "cursor=tok-old") {
			followed = true
		}
	}
	if !followed {
		t.Fatalf("cursor not followed: %v", queries)
	}
}

func TestStopTerminalConfirmation(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	f := &a3Fixture{admID: "msg_adm", msgs: `{"cursor":{"next":"","previous":""},"data":[{"id":"msg_idle","type":"idle","outcome":"interrupted"},{"id":"msg_adm","type":"user"}]}`}
	up := a3Upstream(f)
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	r := httptest.NewRequest("POST", "http://localhost/pocket/stop", strings.NewReader(`{"session":"ses_test"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "stop requested") {
		t.Fatalf("stop %d %s", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `"outcome":"interrupted"`) {
		t.Fatalf("terminal stop not confirmed: %s", w.Body.String())
	}
	j, _ := openJournal(journal)
	if task := j.snapshot().Tasks["req-1"]; task == nil || task.State != TaskInterrupted {
		t.Fatalf("stop terminal state not persisted: %+v", task)
	}
}

func TestParallelTasksPersistIndependently(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var creates int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			id := fmt.Sprintf("ses_p%d", atomic.AddInt32(&creates, 1))
			w.Write([]byte(`{"data":{"id":"` + id + `","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_p1/message", "/api/session/ses_p2/message", "/api/session/ses_p3/message", "/api/session/ses_p4/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			if strings.HasSuffix(r.URL.Path, "/prompt") {
				writeTestAdmission(w, r, "msg_adm")
				return
			}
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	var wg sync.WaitGroup
	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			w := a3Send(t, h, fmt.Sprintf(`{"text":"task-%d","clientRequestID":"req-%d"}`, n, n))
			if w.Code != 200 {
				t.Errorf("send %d: %d %s", n, w.Code, w.Body.String())
			}
		}(i)
	}
	wg.Wait()
	j, _ := openJournal(journal)
	if n := len(j.snapshot().Tasks); n != 4 {
		t.Fatalf("tasks=%d want 4", n)
	}
	if atomic.LoadInt32(&creates) != 4 {
		t.Fatalf("creates=%d", atomic.LoadInt32(&creates))
	}
}
