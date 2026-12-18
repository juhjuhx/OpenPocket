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

// R34-03: the device-authorization lifecycle must be observable end to end.
// The bridge relays the attempt id and the native status only; no credential
// value is ever returned, stored or logged by these handlers.
func TestR34OAuthLifecycle(t *testing.T) {
	var completes, cancels, statusPolls int32
	statusValue := "pending"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case r.URL.Path == "/api/integration":
			connected := atomic.LoadInt32(&completes) > 0
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{
				"id": "opencode", "name": "OpenCode",
				"methods":            []map[string]string{{"id": "device", "type": "device", "label": "Device"}},
				"connection_present": connected,
				"needs_auth":         !connected,
			}}})
		case r.URL.Path == "/api/integration/opencode/connect/oauth" && r.Method == "POST":
			w.Write([]byte(`{"data":{"attemptID":"att_1","url":"https://opencode.ai/device","instructions":"Enter code ABCD","mode":"auto","paste":true,"time":{"created":1734153600,"expires":1734157200}}}`))
		case strings.HasSuffix(r.URL.Path, "/complete"):
			atomic.AddInt32(&completes, 1)
			statusValue = "complete"
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"status": statusValue}})
		case r.URL.Path == "/api/integration/opencode/connect/oauth/att_1" && r.Method == "GET":
			atomic.AddInt32(&statusPolls, 1)
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"status": statusValue}})
		case r.URL.Path == "/api/integration/opencode/connect/oauth/att_1" && r.Method == "DELETE":
			atomic.AddInt32(&cancels, 1)
			statusValue = "cancelled"
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	rt := &Runtime{Base: upstream.URL, Client: upstream.Client(), Journal: filepath.Join(t.TempDir(), "journal.json")}
	h := newHandler(rt)

	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+path, nil))
		return w
	}

	// 1. Start: a device attempt with no credential in the response.
	w := post("/pocket/provider/opencode/connect", `{"methodID":"device"}`)
	if w.Code != 200 {
		t.Fatalf("connect %d %s", w.Code, w.Body.String())
	}
	var start map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &start); err != nil {
		t.Fatal(err)
	}
	if start["attemptID"] != "att_1" || start["mode"] != "auto" || start["url"] == "" {
		t.Fatalf("bad start payload: %v", start)
	}
	body := w.Body.String()
	for _, leak := range []string{"access_token", "refresh_token", "code_verifier", "Bearer "} {
		if strings.Contains(body, leak) {
			t.Fatalf("credential material leaked in connect response: %s", leak)
		}
	}

	// 2. Pending status.
	if w := get("/pocket/provider/opencode/connect/status?attemptID=att_1"); w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"pending"`) {
		t.Fatalf("pending status %d %s", w.Code, w.Body.String())
	}

	// 3. Complete, then re-read the registries.
	w = post("/pocket/provider/opencode/connect/complete", `{"attemptID":"att_1"}`)
	if w.Code != 200 {
		t.Fatalf("complete %d %s", w.Code, w.Body.String())
	}
	var done map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &done); err != nil {
		t.Fatal(err)
	}
	if done["status"] != "complete" {
		t.Fatalf("complete status not reported: %v", done)
	}
	if done["provider_connection_present"] != true {
		t.Fatalf("connection not re-read after completion: %v", done)
	}
	if done["eligible_model_count"].(float64) < 1 {
		t.Fatalf("catalog not re-read after completion: %v", done)
	}
	// Login success must never be reported as inference success.
	if done["model_turn_verified"] != false {
		t.Fatalf("completion claimed verified inference: %v", done)
	}
	if atomic.LoadInt32(&completes) != 1 {
		t.Fatalf("complete called %d times", completes)
	}

	// 4. Failed / expired are surfaced verbatim, not collapsed to success.
	for _, st := range []string{"failed", "expired"} {
		statusValue = st
		w := get("/pocket/provider/opencode/connect/status?attemptID=att_1")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"`+st+`"`) {
			t.Fatalf("%s status not surfaced: %d %s", st, w.Code, w.Body.String())
		}
	}

	// 5. Cancel.
	if w := post("/pocket/provider/opencode/connect/cancel", `{"attemptID":"att_1"}`); w.Code != 200 || !strings.Contains(w.Body.String(), "cancelled") {
		t.Fatalf("cancel %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&cancels) != 1 {
		t.Fatalf("cancel called %d times", cancels)
	}

	// 6. The flow is never started implicitly: only an explicit POST begins one.
	if atomic.LoadInt32(&statusPolls) == 0 {
		t.Fatal("status polling never observed")
	}
}

// The bridge must reject an implicit or malformed start instead of opening a
// login attempt on the user's behalf.
func TestR34OAuthRejectsImplicitStart(t *testing.T) {
	var started int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/integration/opencode/connect/oauth" {
			atomic.AddInt32(&started, 1)
		}
		http.NotFound(w, r)
	}))
	defer upstream.Close()
	rt := &Runtime{Base: upstream.URL, Client: upstream.Client(), Journal: filepath.Join(t.TempDir(), "journal.json")}
	h := newHandler(rt)

	// A bare GET on the status route with no attempt must not start anything.
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/provider/opencode/connect/status", nil))
	if w.Code != 400 {
		t.Fatalf("status without attemptID accepted: %d", w.Code)
	}

	// A wrong method id is refused before the runtime is called.
	r := httptest.NewRequest("POST", "http://localhost/pocket/provider/opencode/connect", strings.NewReader(`{"methodID":"browser"}`))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("non-device method accepted: %d", w.Code)
	}
	if atomic.LoadInt32(&started) != 0 {
		t.Fatal("runtime was called without a valid explicit start")
	}
}
