package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Gate A2 — 這些測試對應 v2.4.2 實際 API 回執；先看到 RED，再改 production code。

func TestModelsRejectBareArrayAndModelsWrapper(t *testing.T) {
	for name, payload := range map[string]string{
		"bare array":  `[{"id":"free","providerID":"opencode"}]`,
		"models wrap": `{"models":[{"id":"free","providerID":"opencode"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(payload))
			}))
			defer s.Close()
			rt := Runtime{Base: s.URL, Client: s.Client()}
			if ms, err := rt.models(context.Background()); err == nil {
				t.Fatalf("accepted non-v2 catalog shape: %v", ms)
			}
		})
	}
}

func TestCreateSendsRepoLocalLocationAndUsesDataID(t *testing.T) {
	var sent map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&sent)
		w.Write([]byte(`{"data":{"id":"ses_real","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace", Agent: "plan"}
	id, _, err := rt.create(context.Background(), "plan", model("free", "opencode", 0, 0))
	if err != nil || id != "ses_real" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	loc, ok := sent["location"].(map[string]any)
	if !ok || loc["directory"] != "/repo/.gate-a1/workspace" {
		t.Fatalf("missing location: %v", sent)
	}
	if sent["agent"] != "plan" {
		t.Fatalf("missing agent: %v", sent)
	}
	m, ok := sent["model"].(map[string]any)
	if !ok || m["id"] != "free" || m["providerID"] != "opencode" {
		t.Fatalf("wrong model ref: %v", sent)
	}
}

func TestCreateRejectsDirectIDWithoutData(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"ses_direct"}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	if id, _, err := rt.create(context.Background(), ""); err == nil {
		t.Fatalf("accepted direct id %q", id)
	}
}

func TestMessagesSurfaceFailureOutcomeAndAssistantError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[
			{"id":"msg_4","type":"idle","outcome":"failed"},
			{"id":"msg_3","type":"assistant","finish":"error","error":{"type":"provider.free-limit","message":"Free usage limit reached","status":429}},
			{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"partial"}]},
			{"id":"msg_1","type":"user","text":"hello"}
		]}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	ms, err := rt.messages(context.Background(), "ses_test")
	if err != nil {
		t.Fatal(err)
	}
	foundErr, foundOutcome := false, false
	for _, m := range ms {
		if m.Finish == "error" && m.ErrorText == "" {
			t.Fatal("assistant error message not surfaced")
		}
		if m.Finish == "error" {
			foundErr = true
		}
		if m.Type == "idle" && m.Outcome == "failed" {
			foundOutcome = true
		}
	}
	if !foundErr || !foundOutcome {
		t.Fatalf("missing semantics: %+v", ms)
	}
}

func TestBridgeReportsInterruptConfirmedNotStopped(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test"}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_test/prompt":
			writeTestAdmission(w, r, "msg_fixture")
		case "/api/session/ses_test/interrupt":
			w.Write([]byte(`{"interrupted":true}`))
		case "/api/session/ses_test/permission":
			w.Write([]byte(`{"data":[]}`))
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	bridge := httptest.NewServer(testHandler(t, &Runtime{Base: upstream.URL, Client: upstream.Client()}))
	defer bridge.Close()
	send := func(body string) int {
		r, e := http.Post(bridge.URL+"/pocket/send", "application/json", strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		return r.StatusCode
	}
	if got := send(`{"text":"hello"}`); got != 200 {
		t.Fatalf("send %d", got)
	}
	resp, e := http.Post(bridge.URL+"/pocket/stop", "application/json", strings.NewReader(`{"session":"ses_test"}`))
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	var out map[string]any
	if e = json.NewDecoder(resp.Body).Decode(&out); e != nil {
		t.Fatal(e)
	}
	if out["interrupted"] != true {
		t.Fatalf("interrupt confirmation missing: %v", out)
	}
	if strings.Contains(strings.ToLower(out["state"].(string)), "stopped") {
		t.Fatalf("stop must not claim stopped: %v", out)
	}
}

// Fixture-only error injection: these are NOT real provider failures.
func TestRuntimeTimeoutIsExplicitAndNotRetried(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(400 * time.Millisecond)
		w.Write([]byte(`{"data":[]}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: &http.Client{Timeout: 60 * time.Millisecond}}
	if _, err := rt.models(context.Background()); err == nil {
		t.Fatal("timeout not reported")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("automatic retry after timeout: %d calls", got)
	}
}

func TestBridgeDisconnectDoesNotCreateSession(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/api/model" {
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("hijack unsupported")
			}
			conn, _, err := hijacker.Hijack()
			if err == nil {
				conn.Close()
			}
			return
		}
		w.Write([]byte(`{}`))
	}))
	defer upstream.Close()
	h := testHandler(t, &Runtime{Base: upstream.URL, Client: upstream.Client()})
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hello"}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 502 {
			t.Fatalf("attempt %d status %d", i, w.Code)
		}
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("unexpected retries: %d", got)
	}
}

func TestBridgeMessagesExposeOutcome(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[
				{"id":"msg_3","type":"idle","outcome":"succeeded"},
				{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"ok"}]},
				{"id":"msg_1","type":"user","text":"hello"}
			]}`))
		case "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	rt := Runtime{Base: upstream.URL, Client: upstream.Client()}
	ms, err := rt.messages(context.Background(), "ses_test")
	if err != nil {
		t.Fatal(err)
	}
	last := ""
	for _, m := range ms {
		if m.Type == "idle" {
			last = m.Outcome
		}
	}
	if last != "succeeded" {
		t.Fatalf("outcome not preserved: %q in %+v", last, ms)
	}
}
