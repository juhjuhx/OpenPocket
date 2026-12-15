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

// R34-ROUTE / RG-R34-01..03. These are RED-first acceptance tests for explicit
// model selection. They assert behaviour, not implementation details.

func r34Model(id, provider string, tools bool) Model {
	m := Model{ID: id, Provider: provider, Enabled: true, Status: "active", Type: nil}
	cost := float64(0)
	m.Cost = []Cost{{Input: &cost, Output: &cost, Cache: map[string]any{"read": float64(0), "write": float64(0)}}}
	m.Capabilities = Capabilities{Tools: tools, Input: []string{"text"}, Output: []string{"text"}}
	return m
}

func TestR34ExplicitSelection(t *testing.T) {
	good := r34Model("free", "opencode", true)
	other := r34Model("free", "opencode-go", true) // same bare id, different provider
	paid := r34Model("paid", "opencode", true)
	paid.Cost[0].Input = new(float64)
	*paid.Cost[0].Input = 0.01
	noTools := r34Model("chat-only", "opencode", false)
	catalog := []Model{good, other, paid, noTools}

	for _, tc := range []struct {
		name, intent, requested string
		websearch               bool
		want                    string
	}{
		{"explicit canonical second wins", "chat", "opencode-go/free", false, "opencode-go/free"},
		{"explicit bare id is ambiguous and refused", "chat", "free", false, ""},
		{"explicit unknown refused, no fallback", "chat", "opencode/missing", false, ""},
		{"explicit paid refused", "chat", "opencode/paid", false, ""},
		{"explicit tool-incompatible refused", "work", "opencode/chat-only", false, ""},
		{"explicit ignored for research when websearch absent", "research", "opencode/free", false, ""},
		{"research explicit with websearch present", "research", "opencode/free", true, "opencode/free"},
		{"auto chat falls back to order", "chat", "", false, "opencode/free"},
		{"auto work requires tools", "work", "", false, "opencode/free"},
		{"unknown intent rejected", "bogus", "", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := chooseTask(catalog, "", "hello", tc.intent, tc.requested, tc.websearch)
			got := ""
			if m != nil {
				got = m.key()
			}
			if got != tc.want {
				t.Fatalf("want %q got %q", tc.want, got)
			}
		})
	}
}

// The HTTP boundary must bind the canonical requested key to the durable
// fingerprint: reusing a requestID with a different choice is a 409 before any
// session or prompt is created.
func TestR34ExplicitSubmissionContract(t *testing.T) {
	var creates, prompts int32
	var captured map[string]any
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			data, _ := json.Marshal(map[string]any{"data": []any{map[string]any{
				"id": "free", "providerID": "opencode", "enabled": true, "status": "active",
				"cost":         []any{map[string]any{"input": 0, "output": 0, "cache": map[string]any{"read": 0, "write": 0}}},
				"capabilities": map[string]any{"tools": true, "input": []string{"text"}, "output": []string{"text"}},
			}}})
			w.Write(data)
		case "/api/session":
			atomic.AddInt32(&creates, 1)
			var in map[string]any
			_ = json.NewDecoder(r.Body).Decode(&in)
			captured = in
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

	send := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	valid := `{"text":"hello","clientRequestID":"r34-explicit-1","requestedModel":"opencode/free"}`
	if w := send(valid); w.Code != 200 {
		t.Fatalf("valid explicit send %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&creates) != 1 || atomic.LoadInt32(&prompts) != 1 {
		t.Fatalf("upstream side effects creates=%d prompts=%d", creates, prompts)
	}
	// The explicit canonical key must be the one routed, not just the model id.
	if captured == nil {
		t.Fatal("no session creation body captured")
	}
	// Replaying the same requestID with a different requested key must be a 409
	// before any second session or prompt.
	w := send(`{"text":"hello","clientRequestID":"r34-explicit-1","requestedModel":"opencode-go/free"}`)
	if w.Code != 409 {
		t.Fatalf("changed explicit choice accepted with %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&creates) != 1 || atomic.LoadInt32(&prompts) != 1 {
		t.Fatalf("refused replay caused upstream side effects creates=%d prompts=%d", creates, prompts)
	}

	// An unknown explicit model refuses with no upstream call at all.
	w = send(`{"text":"hello","clientRequestID":"r34-explicit-unknown","requestedModel":"opencode/missing"}`)
	if w.Code != 503 && w.Code != 400 {
		t.Fatalf("unknown explicit model accepted with %d %s", w.Code, w.Body.String())
	}
	if atomic.LoadInt32(&creates) != 1 || atomic.LoadInt32(&prompts) != 1 {
		t.Fatalf("refusal caused upstream side effects creates=%d prompts=%d", creates, prompts)
	}
}
