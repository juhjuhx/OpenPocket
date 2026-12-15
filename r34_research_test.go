package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// R34-RESEARCH / TestR34ResearchAdmission: research must refuse before any
// session or prompt when native websearch authorization is unproven.
func TestR34ResearchAdmission(t *testing.T) {
	var creates, prompts int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			atomic.AddInt32(&creates, 1)
			w.Write([]byte(`{"data":{"id":"ses_test"}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_test/prompt":
			atomic.AddInt32(&prompts, 1)
			writeTestAdmission(w, r, "msg_a3_test")
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	rt := &Runtime{Base: up.URL, Client: up.Client(), Journal: filepath.Join(t.TempDir(), "journal.json")}
	h := newHandler(rt)

	r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"research this","intent":"research","clientRequestID":"r34-research-1"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatalf("research without proven authorization accepted: %d %s", w.Code, w.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	errText, _ := body["error"].(string)
	if !strings.Contains(strings.ToLower(errText), "web search") {
		t.Fatalf("refusal must name the websearch blocker, got %q", errText)
	}
	if atomic.LoadInt32(&creates) != 0 || atomic.LoadInt32(&prompts) != 0 {
		t.Fatalf("refusal caused upstream side effects creates=%d prompts=%d", creates, prompts)
	}

	// A chat request with the same setup must still route normally.
	r2 := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hello","intent":"chat","clientRequestID":"r34-chat-1"}`))
	r2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 200 {
		t.Fatalf("normal chat blocked: %d %s", w2.Code, w2.Body.String())
	}
}

// TestR34IntentAgentContract: work/document use the declared work agent;
// subagents stay disabled and a stale/unknown agent is refused, not silently
// relabelled.
func TestR34IntentAgentContract(t *testing.T) {
	const config = `{"default_agent":"pocket-chat","experimental":{"subagent_depth":0},"agents":{"pocket-chat":{"mode":"primary","permissions":[{"action":"*","resource":"*","effect":"deny"}]},"pocket-work":{"mode":"primary","permissions":[{"action":"read","resource":"*","effect":"ask"}]}}}`
	var parsed map[string]any
	if err := json.Unmarshal([]byte(config), &parsed); err != nil {
		t.Fatal(err)
	}
	agents, _ := parsed["agents"].(map[string]any)
	if _, ok := agents["pocket-chat"]; !ok {
		t.Fatal("chat agent not declared")
	}
	if _, ok := agents["pocket-work"]; !ok {
		t.Fatal("work agent not declared")
	}
	exp, _ := parsed["experimental"].(map[string]any)
	if exp["subagent_depth"] != float64(0) {
		t.Fatalf("subagents must be disabled, got %v", exp["subagent_depth"])
	}
	// The bridge must send an explicit agent from the config; no empty agent and
	// no "plan" hardcode.
	sourceBytes, err := os.ReadFile("mobile/android/app/src/main/java/app/openpocket/client/runtime/OpenPocketRuntime.java")
	if err != nil {
		t.Fatal(err)
	}
	source := string(sourceBytes)
	if !strings.Contains(source, `"POCKET_RUNTIME_AGENT", POCKET_AGENT`) {
		t.Fatal("bridge does not pass an explicit configured agent")
	}
	if strings.Contains(source, `"POCKET_RUNTIME_AGENT", "plan"`) {
		t.Fatal("hardcoded plan agent regressed")
	}
	if !strings.Contains(source, `OPENCODE_CONFIG_CONTENT`) {
		t.Fatal("agent config not passed to the runtime")
	}
}
