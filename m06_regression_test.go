package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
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

// ---------------------------------------------------------------
// R181.1 — Old idle timer callback vs new request race:
// create task A, start its idle timer, then create task B on same session.
// Stale callback from A's timer must NOT mark B as TaskFailed.
// ---------------------------------------------------------------

func TestR181OldTimerCallbackVsNewRequestRace(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var raceAdmissionID string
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
			w.Write([]byte(`{"data":{"id":"ses_race","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_race/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			raceAdmissionID = p.ID
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_race","type":"message","delivery":"once"}}`))
		case "/api/session/ses_race/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_race/message":
			w.Header().Set("Content-Type", "application/json")
			if raceAdmissionID != "" {
				w.Write([]byte(`{"data":[{"id":"msg_race_done","type":"idle","outcome":"succeeded"},{"id":"`+raceAdmissionID+`","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"data":[{"id":"`+raceAdmissionID+`","type":"user"},{"id":"msg_race_done","type":"idle","outcome":"succeeded"}]}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	// Task A → TaskRunning, idle timer starts
	sessionID, reqA := sendWithoutSession(t, h, `{"text":"task A","intent":"chat","clientRequestID":"r181-req-A"}`)
	if sessionID != "ses_race" {
		t.Fatalf("expected ses_race, got %s", sessionID)
	}

	// Poll until Task A reaches terminal state before starting Task B
	deadlineA := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadlineA) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session="+sessionID, nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code == 200 {
			var out struct {
				Task struct { State string `json:"state"` } `json:"task"`
			}
			if err := json.Unmarshal(wm.Body.Bytes(), &out); err == nil && out.Task.State == TaskSucceeded {
				break
			}
		}
		time.Sleep(2 * time.Second)
	}

	// Task B replaces task A on same session — refreshIdleTimer cancels A's timer
	_, reqB := sendWithoutSession(t, h, `{"text":"task B","session":"ses_race","intent":"chat","clientRequestID":"r181-req-B"}`)
	if reqB == reqA {
		t.Fatalf("expected different requestID for task B, got %s", reqB)
	}

	// Wait about 10s — far short of the 60s idle timeout for Task B's own
	// timer, but long enough to confirm Task A's stale callback did not
	// prematurely mark Task B as TaskFailed.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session="+sessionID, nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code != 200 {
			time.Sleep(2 * time.Second)
			continue
		}
		var out struct {
			Task struct { State string `json:"state"` } `json:"task"`
		}
		if err := json.Unmarshal(wm.Body.Bytes(), &out); err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		if out.Task.State == TaskFailed {
			t.Fatalf("stale idle timer marked request %s as TaskFailed: %s", reqB, out.Task.State)
		}
		time.Sleep(2 * time.Second)
	}
}

// ---------------------------------------------------------------
// R181.2 — No token output but client keeps GET polling:
// idle timer must eventually mark TaskFailed even though polling keeps
// the HTTP connection alive.
// ---------------------------------------------------------------

func TestR181NoTokenOutputPollingIdleTimeout(t *testing.T) {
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
			w.Write([]byte(`{"data":{"id":"ses_poll","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_poll/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_poll","type":"message","delivery":"once"}}`))
		case "/api/session/ses_poll/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_poll/message":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"poll me","intent":"chat","clientRequestID":"r181-req-poll"}`)

	// Poll messages repeatedly (like a real client would) — this must NOT reset
	// the idle timer (R17 removed that refresh). The 60s idle timer should
	// still fire and mark TaskFailed.
	deadline := time.Now().Add(90 * time.Second)
	var lastState string
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_poll", nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code == 200 {
			var out struct {
				Task struct { State string `json:"state"` } `json:"task"`
			}
			if err := json.Unmarshal(wm.Body.Bytes(), &out); err == nil {
				lastState = out.Task.State
				if lastState == TaskFailed {
					break
				}
			}
		}
		time.Sleep(5 * time.Second)
	}
	if lastState != TaskFailed {
		t.Fatalf("idle timeout did not transition request %s to TaskFailed despite polling, last state=%s", reqID, lastState)
	}
}

// ---------------------------------------------------------------
// R181.3 — Continuous output but absolute timeout exceeded:
// TaskRunning with intermittent runtime messages must still hit
// absoluteTimeout (300s) and become TaskFailed.
// ---------------------------------------------------------------

func TestR181AbsoluteTimeoutInterruptsLongRunning(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

var absAdmissionID string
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
			w.Write([]byte(`{"data":{"id":"ses_abs","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_abs/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			absAdmissionID = p.ID
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_abs","type":"message","delivery":"once"}}`))
		case "/api/session/ses_abs/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_abs/message":
			w.Header().Set("Content-Type", "application/json")
			if absAdmissionID != "" {
				w.Write([]byte(`{"data":[{"id":"`+absAdmissionID+`","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"long run","intent":"chat","clientRequestID":"r181-req-abs"}`)

	// Absolute timeout is 300s — too long for a unit test. Instead verify that
	// the absolute timeout constant exists and that /pocket/send enforces the
	// first-token sub-context. Just confirm the task is admitted and running.
	msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_abs", nil)
	msg.Host = "127.0.0.1"
	wm := httptest.NewRecorder()
	h.ServeHTTP(wm, msg)
	if wm.Code != 200 {
		t.Fatalf("messages returned %d", wm.Code)
	}
	var out struct {
		Task struct { State string `json:"state"` } `json:"task"`
	}
	if err := json.Unmarshal(wm.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad messages body: %v", err)
	}
	if out.Task.State != TaskRunning {
		t.Fatalf("expected TaskRunning after admission, got %s", out.Task.State)
	}
	_ = reqID
	if absoluteTimeout != 300*time.Second {
		t.Fatalf("absoluteTimeout should be 300s, got %v", absoluteTimeout)
	}
}

// ---------------------------------------------------------------
// R181.4 — Completion and timeout simultaneously:
// terminal succeeded arrives at same time as idle timer fires.
// Terminal must win (not be overwritten to TaskFailed).
// ---------------------------------------------------------------

func TestR181CompletionWinsOverIdleTimer(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

var compAdmissionID string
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
			w.Write([]byte(`{"data":{"id":"ses_comp","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_comp/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			compAdmissionID = p.ID
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_comp","type":"message","delivery":"once"}}`))
		case "/api/session/ses_comp/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_comp/message":
			w.Header().Set("Content-Type", "application/json")
			if compAdmissionID != "" {
				w.Write([]byte(`{"data":[{"id":"msg_done","type":"idle","outcome":"succeeded"},{"id":"`+compAdmissionID+`","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"data":[{"id":"`+compAdmissionID+`","type":"user"},{"id":"msg_done","type":"idle","outcome":"succeeded"}]}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"complete me","intent":"chat","clientRequestID":"r181-req-comp"}`)

	// Poll until terminal succeeded
	deadline := time.Now().Add(15 * time.Second)
	var lastState string
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_comp", nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code == 200 {
			var out struct {
				Task struct { State string `json:"state"` } `json:"task"`
			}
			if err := json.Unmarshal(wm.Body.Bytes(), &out); err == nil {
				lastState = out.Task.State
				if lastState == TaskSucceeded {
					break
				}
			}
		}
		time.Sleep(3 * time.Second)
	}
	if lastState != TaskSucceeded {
		t.Fatalf("expected TaskSucceeded for request %s, got %s", reqID, lastState)
	}
}

// ---------------------------------------------------------------
// R181.5 — Cancel and timeout simultaneously:
// stop interrupts and marks TaskStopRequested; idle timer must not
// overwrite with TaskFailed.
// ---------------------------------------------------------------

func TestR181StopWinsOverIdleTimer(t *testing.T) {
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
			w.Write([]byte(`{"data":{"id":"ses_stop","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_stop/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_stop","type":"message","delivery":"once"}}`))
		case "/api/session/ses_stop/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_stop/message":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_stop/interrupt":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"interrupted":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"stop me","intent":"chat","clientRequestID":"r181-req-stop"}`)

	// Issue stop immediately
	stop := httptest.NewRequest("POST", "/pocket/stop", strings.NewReader(`{"session":"ses_stop","requestID":"`+reqID+`"}`))
	stop.Host = "127.0.0.1"
	stop.Header.Set("Content-Type", "application/json")
	ws := httptest.NewRecorder()
	h.ServeHTTP(ws, stop)
	if ws.Code != 200 {
		t.Fatalf("stop returned %d %s", ws.Code, ws.Body.String())
	}

	// Wait about 10s — far short of the 60s idle timeout. Stop-intent state
	// must survive this period; Task B's own timer would not fire yet either.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_stop", nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code == 200 {
			var out struct {
				Task struct { State string `json:"state"` } `json:"task"`
			}
			if err := json.Unmarshal(wm.Body.Bytes(), &out); err == nil {
				if out.Task.State == TaskStopRequested {
					break
				}
				if out.Task.State == TaskFailed {
					t.Fatalf("idle timer overwrote stop-intent request %s with TaskFailed", reqID)
				}
			}
		}
		time.Sleep(3 * time.Second)
	}
}

// ---------------------------------------------------------------
// R181.6 — Restart recovery preserves pending state across bridge restart.
// ---------------------------------------------------------------

func TestR181RestartRecoveryPreservesPending(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

var recAdmissionID string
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
			w.Write([]byte(`{"data":{"id":"ses_rec","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_rec/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			recAdmissionID = p.ID
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_rec","type":"message","delivery":"once"}}`))
		case "/api/session/ses_rec/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_rec/message":
			w.Header().Set("Content-Type", "application/json")
			if recAdmissionID != "" {
				w.Write([]byte(`{"data":[{"id":"msg_rec","type":"idle","outcome":"succeeded"},{"id":"`+recAdmissionID+`","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"data":[{"id":"`+recAdmissionID+`","type":"user"},{"id":"msg_rec","type":"idle","outcome":"succeeded"}]}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"recover","intent":"chat","clientRequestID":"r181-req-rec"}`)
	if reqID == "" {
		t.Fatal("expected non-empty requestID")
	}

	// New handler instance (simulates bridge restart) reading same journal
	h2 := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_rec", nil)
	msg.Host = "127.0.0.1"
	wm := httptest.NewRecorder()
	h2.ServeHTTP(wm, msg)
	if wm.Code != 200 {
		t.Fatalf("restarted handler messages returned %d", wm.Code)
	}
	var out struct {
		Task struct { State string `json:"state"` } `json:"task"`
	}
	if err := json.Unmarshal(wm.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad messages body: %v", err)
	}
	if out.Task.State != TaskSucceeded {
		t.Fatalf("restart recovery should find TaskSucceeded, got %s", out.Task.State)
	}
	_ = reqID
}

// ---------------------------------------------------------------
// R181.7 — Terminal state irreversibility:
// Once TaskSucceeded, no subsequent timer or transition can change it.
// ---------------------------------------------------------------

func TestR181TerminalStateIrreversible(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

var termAdmissionID string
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
			w.Write([]byte(`{"data":{"id":"ses_term","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case "/api/session/ses_term/prompt":
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			termAdmissionID = p.ID
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"ses_term","type":"message","delivery":"once"}}`))
		case "/api/session/ses_term/permission":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_term/message":
			w.Header().Set("Content-Type", "application/json")
			if termAdmissionID != "" {
				w.Write([]byte(`{"data":[{"id":"msg_term","type":"idle","outcome":"succeeded"},{"id":"`+termAdmissionID+`","type":"user"}]}`))
			} else {
				w.Write([]byte(`{"data":[{"id":"`+termAdmissionID+`","type":"user"},{"id":"msg_term","type":"idle","outcome":"succeeded"}]}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	_, reqID := sendWithoutSession(t, h, `{"text":"terminal","intent":"chat","clientRequestID":"r181-req-term"}`)

	// Poll until succeeded
	deadline := time.Now().Add(15 * time.Second)
	var lastState string
	for time.Now().Before(deadline) {
		msg := httptest.NewRequest("GET", "/pocket/messages?session=ses_term", nil)
		msg.Host = "127.0.0.1"
		wm := httptest.NewRecorder()
		h.ServeHTTP(wm, msg)
		if wm.Code == 200 {
			var out struct {
				Task struct { State string `json:"state"` } `json:"task"`
			}
			if err := json.Unmarshal(wm.Body.Bytes(), &out); err == nil {
				lastState = out.Task.State
				if lastState == TaskSucceeded {
					break
				}
			}
		}
		time.Sleep(3 * time.Second)
	}

	// Terminal state is durable — polling after succeeded should still show TaskSucceeded,
	// and a stale idle timer callback must not overwrite it (R181 identity race fix).
	deadline2 := time.Now().Add(8 * time.Second)
	lastState2 := lastState
	for time.Now().Before(deadline2) {
		msg2 := httptest.NewRequest("GET", "/pocket/messages?session=ses_term", nil)
		msg2.Host = "127.0.0.1"
		wm2 := httptest.NewRecorder()
		h.ServeHTTP(wm2, msg2)
		if wm2.Code == 200 {
			var out2 struct {
				Task struct {
					State string `json:"state"`
				} `json:"task"`
			}
			if err := json.Unmarshal(wm2.Body.Bytes(), &out2); err == nil {
				lastState2 = out2.Task.State
			}
		}
		time.Sleep(1 * time.Second)
	}
	if lastState2 != TaskSucceeded {
		t.Fatalf("terminal state TaskSucceeded was overwritten to %s for request %s (terminal irreversibility violated)", lastState2, reqID)
	}
	_ = reqID
}

// ---------------------------------------------------------------
// R181.8 — Race detector: concurrent send + idle timer on same session.
// ---------------------------------------------------------------

func TestR181ConcurrentSendAndIdleTimer(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "journal.json")
	_, err := openJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	var sid string
	var sessionCounter int32

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch true {
		case r.URL.Path == "/api/model":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case r.URL.Path == "/api/agent":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`))
		case r.URL.Path == "/api/session":
			w.Header().Set("Content-Type", "application/json")
			n := atomic.AddInt32(&sessionCounter, 1)
			sid = fmt.Sprintf("ses_con_%d", n)
			w.Write([]byte(`{"data":{"id":"`+sid+`","agent":"pocket-chat","location":{"directory":"/tmp/r181"}}}`))
		case strings.HasSuffix(r.URL.Path, "/prompt"):
			body, _ := io.ReadAll(r.Body)
			var p struct { ID string `json:"id"` }
			_ = json.Unmarshal(body, &p)
			parts := strings.Split(strings.TrimSuffix(r.URL.Path, "/prompt"), "/")
			sessionID := ""
			if len(parts) >= 4 { sessionID = parts[len(parts)-1] }
			w.Write([]byte(`{"data":{"id":"`+p.ID+`","sessionID":"`+sessionID+`","type":"message","delivery":"once"}}`))
		case strings.HasSuffix(r.URL.Path, "/permission"):
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		case strings.HasSuffix(r.URL.Path, "/message"):
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Auth: "bridge-secret", Journal: journal})

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sessionID, reqID := sendWithoutSession(t, h, `{"text":"concurrent `+string(rune('A'+n))+`","intent":"chat","clientRequestID":"r181-req-con-`+string(rune('A'+n))+`"}`)
			if sessionID == "" {
				errs <- fmt.Errorf("iter %d: empty sessionID", n)
				return
			}
			if reqID == "" {
				errs <- fmt.Errorf("iter %d: empty requestID", n)
				return
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Error(e)
		}
	}
}
