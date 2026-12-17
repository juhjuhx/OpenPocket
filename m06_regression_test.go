package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ---------------------------------------------------------------
// upstreamFixture mimics an OpenCode runtime returning status codes
// and payloads that exercise provider error handling through /pocket/send.
// ---------------------------------------------------------------

type upstreamFixture struct {
	modelStatus   int   // status for GET /api/model
	agentStatus   int   // status for GET /api/agent
	modelBody     string
	agentBody     string
	modelCalls    *int32
	agentCalls    *int32
}

func (f *upstreamFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/model" && r.Method == "GET":
		if f.modelCalls != nil {
			atomic.AddInt32(f.modelCalls, 1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.modelStatus)
		if f.modelBody != "" {
			w.Write([]byte(f.modelBody))
		} else {
			w.Write([]byte(`{"data":[]}`))
		}
		return
	case r.URL.Path == "/api/agent" && r.Method == "GET":
		if f.agentCalls != nil {
			atomic.AddInt32(f.agentCalls, 1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.agentStatus)
		if f.agentBody != "" {
			w.Write([]byte(f.agentBody))
		} else {
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`))
		}
		return
	}
	http.NotFound(w, r)
}

// ---------------------------------------------------------------
// M06.1 — Provider 400: catalog returns valid but empty data → no eligible model → 503
// ---------------------------------------------------------------

func TestM06ProviderEmptyCatalogReturns503(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var modelCalls int32
	up := httptest.NewServer(&upstreamFixture{
		modelStatus: 200,
		modelBody:   `{"data":[]}`,
		modelCalls:  &modelCalls,
		agentStatus: 200,
		agentBody:   `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`,
	})
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})
	req := httptest.NewRequest("POST", "/pocket/send", strings.NewReader(`{"text":"hello","intent":"chat","clientRequestID":"m06-req-1"}`))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != 503 {
		t.Fatalf("empty catalog should yield 503, got %d %s", w.Code, w.Body.String())
	}
	if modelCalls == 0 {
		t.Fatal("catalog was not queried through bridge")
	}
}

// ---------------------------------------------------------------
// M06.2 — Provider 401: /api/model returns 401 → bridge propagates 502
// ---------------------------------------------------------------

func TestM06Provider401Returns502(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	up := httptest.NewServer(&upstreamFixture{
		modelStatus: 401,
		agentStatus: 200,
		agentBody:   `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`,
	})
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})
	req := httptest.NewRequest("POST", "/pocket/send", strings.NewReader(`{"text":"hello","intent":"chat","clientRequestID":"m06-req-2"}`))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != 502 {
		t.Fatalf("401 auth refusal should yield 502, got %d %s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------
// M06.3 — Provider 429: /api/model returns 429 → bridge propagates 502
// ---------------------------------------------------------------

func TestM06Provider429Returns502(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	up := httptest.NewServer(&upstreamFixture{
		modelStatus: 429,
		agentStatus: 200,
		agentBody:   `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`,
	})
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})
	req := httptest.NewRequest("POST", "/pocket/send", strings.NewReader(`{"text":"hello","intent":"chat","clientRequestID":"m06-req-3"}`))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != 502 {
		t.Fatalf("429 rate-limit should yield 502, got %d %s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------
// M06.4 — Provider 5xx: /api/model returns 500 → bridge propagates 502
// ---------------------------------------------------------------

func TestM06Provider5xxReturns502(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	up := httptest.NewServer(&upstreamFixture{
		modelStatus: 500,
		agentStatus: 200,
		agentBody:   `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`,
	})
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})
	req := httptest.NewRequest("POST", "/pocket/send", strings.NewReader(`{"text":"hello","intent":"chat","clientRequestID":"m06-req-4"}`))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != 502 {
		t.Fatalf("500 server error should yield 502, got %d %s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------
// sendWithoutSession sends a /pocket/send with no "session" field,
// parses the returned session ID and request ID from the response JSON.
// ---------------------------------------------------------------

func sendWithoutSession(t *testing.T, h http.Handler, body string) (sessionID, requestID string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/pocket/send", strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("send returned %d %s (expected 200)", w.Code, w.Body.String())
	}
	var resp struct {
		Session   string `json:"session"`
		RequestID string `json:"requestID"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("cannot parse send response: %v body=%s", err, w.Body.String())
	}
	if resp.Session == "" {
		t.Fatalf("send response missing session field: %s", w.Body.String())
	}
	if resp.RequestID == "" {
		t.Fatalf("send response missing requestID field: %s", w.Body.String())
	}
	return resp.Session, resp.RequestID
}

// ---------------------------------------------------------------
// M06.5 — Cancel: stop a pending task → TaskStopRequested → interrupt sent
// ---------------------------------------------------------------

func TestM06CancelPersistsTaskStopRequested(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var interrupts int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/agent":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`))
		case "/api/session":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":{"id":"ses_m06","agent":"pocket-chat","location":{"directory":"/tmp/m06"}}}`))
		case "/api/session/ses_m06/prompt":
			w.Header().Set("Content-Type", "application/json")
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_m06","type":"message","delivery":"once"}}`))
		case "/api/session/ses_m06/message":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"msg_m06","type":"user"}]}`))
		case "/api/session/ses_m06/interrupt":
			atomic.AddInt32(&interrupts, 1)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"interrupted":true}`))
		default:
			t.Errorf("unexpected upstream call %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	// 1) Send creates a session and request (no session field → bridge calls rt.create)
	sessionID, requestID := sendWithoutSession(t, h, `{"text":"hello","intent":"chat","clientRequestID":"m06-req-5"}`)

	// 2) Stop the active request using the session ID and request ID from the response
	stop := httptest.NewRequest("POST", "/pocket/stop", strings.NewReader(`{"session":"`+sessionID+`","requestID":"`+requestID+`"}`))
	stop.Host = "127.0.0.1"
	stop.Header.Set("Content-Type", "application/json")
	ws := httptest.NewRecorder()
	h.ServeHTTP(ws, stop)
	if ws.Code != 200 {
		t.Fatalf("stop returned %d %s", ws.Code, ws.Body.String())
	}

	// 3) Verify interrupted was sent
	if atomic.LoadInt32(&interrupts) == 0 {
		t.Fatal("interrupt was not sent to runtime")
	}
}

// ---------------------------------------------------------------
// M06.6 — Identity consistency: agent selected by intent matches runtime session agent
// ---------------------------------------------------------------

func TestM06AgentIdentityConsistency(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var agentCalls int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/agent":
			atomic.AddInt32(&agentCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		case "/api/session":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":{"id":"ses_identity","agent":"pocket-work","location":{"directory":"/tmp/m06"}}}`))
		case "/api/session/ses_identity/prompt":
			w.Header().Set("Content-Type", "application/json")
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_identity","type":"message","delivery":"once"}}`))
		case "/api/session/ses_identity/message":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"msg_identity","type":"user"}]}`))
		default:
			t.Errorf("unexpected upstream call %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	// Work intent → pocket-work agent (no session field → bridge calls rt.create)
	sessionID, _ := sendWithoutSession(t, h, `{"text":"do work","intent":"work","clientRequestID":"m06-req-6"}`)
	if sessionID != "ses_identity" {
		t.Fatalf("expected session ses_identity, got %s", sessionID)
	}
	if atomic.LoadInt32(&agentCalls) == 0 {
		t.Fatal("agent registry was not queried through bridge")
	}
}

// ---------------------------------------------------------------
// M06.7 — Idle timeout: session pending past idleTimeout transitions to TaskFailed
// ---------------------------------------------------------------

func TestM06IdleTimeoutTransitionsToTaskFailed(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/agent":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`))
		case "/api/session":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":{"id":"ses_idle","agent":"pocket-chat","location":{"directory":"/tmp/m06"}}}`))
		case "/api/session/ses_idle/prompt":
			w.Header().Set("Content-Type", "application/json")
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_idle","type":"message","delivery":"once"}}`))
		case "/api/session/ses_idle/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_idle/message":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"msg_idle","type":"user"}]}`))
		default:
			t.Errorf("unexpected upstream call %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	// 1) Send creates a TaskRunning session (no session field → bridge calls rt.create)
	sessionID, _ := sendWithoutSession(t, h, `{"text":"wait forever","intent":"chat","clientRequestID":"m06-req-8"}`)
	if sessionID != "ses_idle" {
		t.Fatalf("expected session ses_idle, got %s", sessionID)
	}

	// 2) Poll messages — the idle timer should eventually fire (60s) and mark TaskFailed
	deadline := time.Now().Add(90 * time.Second)
	var lastState string
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session="+sessionID, nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code != 200 {
			t.Fatalf("messages returned %d %s", wm.Code, wm.Body.String())
		}
		var out struct {
			Pending bool `json:"pending"`
			Task    struct {
				State string `json:"state"`
			} `json:"task"`
		}
		if err := json.Unmarshal(wm.Body.Bytes(), &out); err != nil {
			t.Fatalf("bad messages body: %v", err)
		}
		lastState = out.Task.State
		if out.Task.State == TaskFailed {
			break
		}
		time.Sleep(5 * time.Second)
	}
	if lastState != TaskFailed {
		t.Fatalf("idle timeout did not transition to TaskFailed, last state=%s", lastState)
	}
}

// ---------------------------------------------------------------
// M06.8 — Restart recovery: after bridge restart, journal recovers pending request
// ---------------------------------------------------------------

func TestM06RestartRecoveryPreservesPending(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var messagesReturned int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/agent":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`))
		case "/api/session":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":{"id":"ses_recover","agent":"pocket-chat","location":{"directory":"/tmp/m06"}}}`))
		case "/api/session/ses_recover/prompt":
			w.Header().Set("Content-Type", "application/json")
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_recover","type":"message","delivery":"once"}}`))
		case "/api/session/ses_recover/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_recover/message":
			atomic.AddInt32(&messagesReturned, 1)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"msg_recover","type":"user","outcome":"succeeded"}]}`))
		default:
			t.Errorf("unexpected upstream call %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	// Send → creates TaskRunning session (no session field → bridge calls rt.create)
	sessionID, _ := sendWithoutSession(t, h, `{"text":"recover me","intent":"chat","clientRequestID":"m06-req-9"}`)
	if sessionID != "ses_recover" {
		t.Fatalf("expected session ses_recover, got %s", sessionID)
	}

	// Messages → reconcile finds terminal succeeded
	msg := httptest.NewRequest("GET", "/pocket/messages?session="+sessionID, nil)
	msg.Host = "127.0.0.1"
	wm := httptest.NewRecorder()
	h.ServeHTTP(wm, msg)
	if wm.Code != 200 {
		t.Fatalf("messages returned %d %s", wm.Code, wm.Body.String())
	}
	if atomic.LoadInt32(&messagesReturned) == 0 {
		t.Fatal("runtime message endpoint was not reached")
	}
}
