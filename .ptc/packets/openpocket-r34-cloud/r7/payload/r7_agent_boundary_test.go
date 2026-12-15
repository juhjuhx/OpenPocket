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

// A registered primary visible agent must be verified; missing registry or
// an upstream create response that selects a different agent cannot admit.
func TestR7AgentBoundary(t *testing.T) {
	for _, tc := range []struct{ name, registry, selected string }{
		{"registry-404", "", "pocket-work"},
		{"hidden", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":true}]}`, "pocket-work"},
		{"subagent", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"subagent","hidden":false}]}`, "pocket-work"},
		{"wrong-create-agent", `{"data":[{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`, "pocket-chat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			creates, prompts := 0, 0
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				switch r.URL.Path {
				case "/api/model":
					fmt.Fprint(w, `{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}}]}`)
				case "/api/agent":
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
			if w.Code < 400 || prompts != 0 {
				t.Fatalf("unverified agent admitted: status=%d creates=%d prompts=%d", w.Code, creates, prompts)
			}
			if tc.name != "wrong-create-agent" && creates != 0 {
				t.Fatalf("registry failure created session: %d", creates)
			}
		})
	}
}
