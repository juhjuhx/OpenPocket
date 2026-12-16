package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A registered primary visible agent must be verified; missing registry or
// an upstream create response that selects a different agent cannot admit.
func TestR7AgentBoundary(t *testing.T) {
	for _, tc := range []struct{ name, registry, selected string }{
		{"registry-404", "", "pocket-work"},
		{"missing-mode", `{"data":[{"id":"pocket-work","hidden":false}]}`, "pocket-work"},
		{"hidden", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":true}]}`, "pocket-work"},
		{"subagent", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"subagent","hidden":false}]}`, "pocket-work"},
		{"wrong-create-agent", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`, "pocket-chat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			lookups, creates, prompts := 0, 0, 0
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				switch r.URL.Path {
				case "/api/model":
					fmt.Fprint(w, `{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`)
				case "/api/agent":
					lookups++
					if tc.registry == "" {
						http.NotFound(w, r)
					} else {
						fmt.Fprint(w, tc.registry)
					}
				case "/api/session", "/api/session/ses_test":
					if r.Method == http.MethodPost {
						creates++
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "agent": tc.selected}})
				case "/api/session/ses_test/message":
					fmt.Fprint(w, `{"data":[]}`)
				case "/api/session/ses_test/prompt":
					prompts++
					writeTestAdmission(w, r, "msg_a3_test")
				default:
					http.NotFound(w, r)
				}
			}))
			defer up.Close()
			rt := &Runtime{Base: up.URL, Agent: "pocket-chat", Client: up.Client(), Journal: filepath.Join(t.TempDir(), "journal.json")}
			h := newHandler(rt)
			req := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"verify","intent":"work","clientRequestID":"r7-agent-fence"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			mu.Lock()
			defer mu.Unlock()
			status, wantCreates := 503, 0
			if tc.name == "wrong-create-agent" {
				status, wantCreates = 502, 1
				if !strings.Contains(w.Body.String(), "runtime selected different agent") {
					t.Fatal("expected agent selection refusal")
				}
			}
			if lookups != 1 || w.Code != status || creates != wantCreates || prompts != 0 {
				t.Fatalf("status=%d lookups=%d creates=%d prompts=%d", w.Code, lookups, creates, prompts)
			}
		})
	}
}

// r7ReuseUpstream serves a pinned runtime with an explicit primary registry
// and a terminal idle after the admission, so a second turn can be submitted
// on the same session. It records creates/prompts/switches for assertions.
type r7ReuseUpstream struct {
	mu        sync.Mutex
	lookups   int
	creates   int
	prompts   int
	switches  int
	agent     string
	admission string
}

func (f *r7ReuseUpstream) start(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.URL.Path {
		case "/api/model":
			fmt.Fprint(w, `{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`)
		case "/api/agent":
			f.lookups++
			fmt.Fprint(w, `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`)
		case "/api/session":
			var body struct {
				Agent string `json:"agent"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.creates++
			f.agent = body.Agent
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "agent": body.Agent}})
		case "/api/session/ses_test":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "agent": f.agent}})
		case "/api/session/ses_test/model":
			f.switches++
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test"}})
		case "/api/session/ses_test/message":
			data := []map[string]any{}
			if f.admission != "" {
				data = append(data,
					map[string]any{"id": "msg_idle_1", "type": "idle", "outcome": "succeeded"},
					map[string]any{"id": f.admission, "type": "user"},
				)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"cursor": map[string]string{"next": "", "previous": ""}, "data": data})
		case "/api/session/ses_test/permission":
			fmt.Fprint(w, `{"data":[]}`)
		case "/api/session/ses_test/prompt":
			f.prompts++
			f.admission = testPromptID(r)
			writeTestAdmission(w, r, "msg_a3_test")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func r7Post(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func r7ResolveTurn(t *testing.T, h http.Handler, session string) {
	t.Helper()
	r := httptest.NewRequest("GET", "http://localhost/pocket/messages?session="+session, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"succeeded"`) {
		t.Fatalf("resolve turn: %d %s", w.Code, w.Body.String())
	}
}

// C80: the same model must not be re-bound to another agent. A session created
// for pocket-chat refuses a work turn (409) before any prompt or model switch,
// both in memory and after a handler restart from the same journal, while a
// same-agent continuation still succeeds.
func TestR7AgentBoundarySameModelReuse(t *testing.T) {
	for _, mode := range []string{"in-memory", "after-restart"} {
		t.Run(mode, func(t *testing.T) {
			f := &r7ReuseUpstream{}
			srv := f.start(t)
			journal := filepath.Join(t.TempDir(), "journal.json")
			h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Journal: journal})
			if w := r7Post(t, h, `{"text":"chat","intent":"chat","clientRequestID":"r8-same-1"}`); w.Code != 200 {
				t.Fatalf("first chat %d %s", w.Code, w.Body.String())
			}
			r7ResolveTurn(t, h, "ses_test")
			if mode == "after-restart" {
				h = newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Journal: journal})
			}
			w := r7Post(t, h, `{"text":"work","intent":"work","session":"ses_test","clientRequestID":"r8-same-2"}`)
			if w.Code != 409 || !strings.Contains(w.Body.String(), "session agent mismatch") {
				t.Fatalf("cross-agent switch %d %s", w.Code, w.Body.String())
			}
			f.mu.Lock()
			creates, prompts, switches := f.creates, f.prompts, f.switches
			f.mu.Unlock()
			if creates != 1 || prompts != 1 || switches != 0 {
				t.Fatalf("after refusal creates=%d prompts=%d switches=%d", creates, prompts, switches)
			}
			if w := r7Post(t, h, `{"text":"chat again","intent":"chat","session":"ses_test","clientRequestID":"r8-same-3"}`); w.Code != 200 {
				t.Fatalf("same-agent continuation %d %s", w.Code, w.Body.String())
			}
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.creates != 1 || f.prompts != 2 || f.switches != 0 {
				t.Fatalf("after continuation creates=%d prompts=%d switches=%d", f.creates, f.prompts, f.switches)
			}
		})
	}
}

// C80: a journal write failure must refuse the submission without mutating the
// runtime (no session create, no prompt, no model switch).
func TestR7AgentBoundaryJournalWriteFailure(t *testing.T) {
	t.Run("routing-identity-not-persisted", func(t *testing.T) {
		f := &r7ReuseUpstream{}
		srv := f.start(t)
		journal := filepath.Join(t.TempDir(), "journal.json")
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Journal: journal})
		oldSync := journalDirSync
		calls := 0
		journalDirSync = func(d *os.File) error {
			calls++
			if calls == 2 {
				return fmt.Errorf("injected dir sync failure")
			}
			return d.Sync()
		}
		t.Cleanup(func() { journalDirSync = oldSync })
		w := r7Post(t, h, `{"text":"chat","intent":"chat","clientRequestID":"r8-journal-1"}`)
		if w.Code != 502 || !strings.Contains(w.Body.String(), "routing identity not persisted") {
			t.Fatalf("journal failure %d %s", w.Code, w.Body.String())
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.creates != 0 || f.prompts != 0 || f.switches != 0 {
			t.Fatalf("journal failure mutated upstream: creates=%d prompts=%d switches=%d", f.creates, f.prompts, f.switches)
		}
	})
	t.Run("journal-unavailable", func(t *testing.T) {
		f := &r7ReuseUpstream{}
		srv := f.start(t)
		bad := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(bad, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Journal: filepath.Join(bad, "journal.json")})
		w := r7Post(t, h, `{"text":"chat","intent":"chat","clientRequestID":"r8-journal-2"}`)
		if w.Code != 503 {
			t.Fatalf("unavailable journal %d %s", w.Code, w.Body.String())
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.creates != 0 || f.prompts != 0 {
			t.Fatalf("unavailable journal mutated upstream: creates=%d prompts=%d", f.creates, f.prompts)
		}
	})
}
