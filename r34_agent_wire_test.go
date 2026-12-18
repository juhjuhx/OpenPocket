package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Test actual HTTP session creation, not a Java string or a self-reported
// journal label. OpenCode v2.4.2 selects an agent on session creation;
// /prompt does not accept a session-agent override.
func TestR34AgentWire(t *testing.T) {
	for _, tc := range []struct {
		intent, want string
		missing      bool
	}{
		{"chat", "pocket-chat", false},
		{"write", "pocket-chat", false},
		{"work", "pocket-work", false},
		{"document", "pocket-work", false},
		{"work", "", true},
		{"research", "", false},
	} {
		name := tc.intent
		if tc.missing {
			name += "-unregistered"
		}
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var creates, prompts int
			var selected string
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/model":
					fmt.Fprint(w, `{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`)
				case "/api/agent":
					if tc.missing {
						fmt.Fprint(w, `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false}]}`)
					} else {
						fmt.Fprint(w, `{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`)
					}
				case "/api/session":
					if r.Method != http.MethodPost {
						http.NotFound(w, r)
						return
					}
					var body struct {
						Agent string `json:"agent"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, "bad body", 400)
						return
					}
					mu.Lock()
					creates++
					selected = body.Agent
					mu.Unlock()
					_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "agent": body.Agent}})
				case "/api/session/ses_test":
					mu.Lock()
					a := selected
					mu.Unlock()
					_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ses_test", "agent": a}})
				case "/api/session/ses_test/message":
					fmt.Fprint(w, `{"data":[]}`)
				case "/api/session/ses_test/prompt":
					mu.Lock()
					prompts++
					mu.Unlock()
					writeTestAdmission(w, r, "msg_a3_test")
				default:
					http.NotFound(w, r)
				}
			}))
			defer up.Close()
			rt := &Runtime{Base: up.URL, Agent: "pocket-chat", Client: up.Client(), Journal: filepath.Join(t.TempDir(), "journal.json")}
			h := newHandler(rt)
			req := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(fmt.Sprintf(`{"text":"verify","intent":%q,"clientRequestID":"r34-agent-wire-1"}`, tc.intent)))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			mu.Lock()
			defer mu.Unlock()
			if tc.want == "" {
				if w.Code < 400 || creates != 0 || prompts != 0 {
					t.Fatalf("expected refusal before mutation: status=%d creates=%d prompts=%d", w.Code, creates, prompts)
				}
				return
			}
			if w.Code != 200 || creates != 1 || prompts != 1 || selected != tc.want {
				t.Fatalf("intent=%s want agent=%s, got=%s status=%d creates=%d prompts=%d", tc.intent, tc.want, selected, w.Code, creates, prompts)
			}
		})
	}
}
