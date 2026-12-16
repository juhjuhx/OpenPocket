package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Gate A2.1 — Reviewer findings R05/R06/R07/R08. RED first.

func TestZeroPriceRequiresBothCacheFields(t *testing.T) {
	good := model("free", "opencode", 0, 0) // cache has read=0 and write=0
	if !eligible(good) {
		t.Fatal("real free model rejected")
	}
	cases := map[string]func(Model) Model{
		"cache read only": func(m Model) Model {
			m.Cost[0].Cache = map[string]any{"read": float64(0)}
			return m
		},
		"cache write only": func(m Model) Model {
			m.Cost[0].Cache = map[string]any{"write": float64(0)}
			return m
		},
		"cache null": func(m Model) Model {
			m.Cost[0].Cache = nil
			return m
		},
		"input null": func(m Model) Model {
			m.Cost[0].Input = nil
			return m
		},
		"output null": func(m Model) Model {
			m.Cost[0].Output = nil
			return m
		},
		"nonzero": func(m Model) Model {
			v := 0.01
			m.Cost[0].Output = &v
			return m
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			if eligible(mutate(model("free", "opencode", 0, 0))) {
				t.Fatal("incomplete or nonzero price accepted")
			}
		})
	}
	// Existing selection order must be preserved for the real catalog shape.
	a := model("first", "opencode", 0, 0)
	b := model("second", "opencode", 0, 0)
	if p := pick([]Model{a, b}, "", nil, ""); p == nil || p.ID != "first" {
		t.Fatalf("selection order changed: %v", p)
	}
}

func TestBridgeRejectsIncompleteCachePriceOverHTTP(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			// Reviewer reproduction: cache has read=0 but no write.
			w.Write([]byte(`{"data":[{"id":"incomplete","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0}}]}]}`))
		case "/api/session/ses_test/prompt":
			calls++
			writeTestAdmission(w, r, "msg_1")
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	h := testHandler(t, &Runtime{Base: upstream.URL, Client: upstream.Client()})
	r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hi"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatalf("incomplete price accepted: %d", w.Code)
	}
	if calls != 0 {
		t.Fatalf("prompt called %d times", calls)
	}
}

func TestWorkspaceCanonicalizationRejectsSymlinkEscape(t *testing.T) {
	repo := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(repo, "workspace")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveWorkspace(repo, link); err == nil {
		t.Fatal("symlink escaping repo accepted")
	}
	if _, err := resolveWorkspace(repo, outside); err == nil {
		t.Fatal("outside directory accepted")
	}
	if _, err := resolveWorkspace(repo, filepath.Join(repo, "missing")); err == nil {
		t.Fatal("nonexistent workspace accepted")
	}
	real := filepath.Join(repo, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	got, err := resolveWorkspace(repo, real)
	if err != nil || got != want {
		t.Fatalf("valid workspace rejected: %q want %q err %v", got, want, err)
	}
}

func TestPromptAdmissionRejectsInvalidResponses(t *testing.T) {
	for name, payload := range map[string]string{
		"empty":         ``,
		"empty object":  `{}`,
		"missing id":    `{"data":{"sessionID":"ses_test","delivery":"steer"}}`,
		"wrong session": `{"data":{"id":"msg_1","sessionID":"ses_other","delivery":"steer"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(payload))
			}))
			defer s.Close()
			rt := Runtime{Base: s.URL, Client: s.Client()}
			if a, err := rt.prompt(context.Background(), "ses_test", "hi"); err == nil {
				t.Fatalf("accepted invalid admission: %+v", a)
			}
		})
	}
}

func TestPromptAdmissionKeepsRealIdentity(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"id":"msg_227ea0ca9001MxDXt3m7F6h656","sessionID":"ses_test","type":"user","payload":{"text":"hi"},"delivery":"steer"}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	a, err := rt.prompt(context.Background(), "ses_test", "hi")
	if err != nil || a == nil || a.ID == "" || a.SessionID != "ses_test" || a.Delivery != "steer" {
		t.Fatalf("bad admission %+v %v", a, err)
	}
}

func TestInterruptAckMustContainBoolean(t *testing.T) {
	for name, payload := range map[string]string{
		"missing": `{}`,
		"string":  `{"interrupted":"true"}`,
	} {
		t.Run(name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/model":
					w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
				case "/api/session":
					w.Write([]byte(`{"data":{"id":"ses_test"}}`))
				case "/api/session/ses_test/message":
					w.Write([]byte(`{"data":[]}`))
				case "/api/session/ses_test/prompt":
					writeTestAdmission(w, r, "msg_1")
				case "/api/session/ses_test/interrupt":
					w.Write([]byte(payload))
				case "/api/agent":
					w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
				default:
					http.NotFound(w, r)
				}
			}))
			defer upstream.Close()
			h := testHandler(t, &Runtime{Base: upstream.URL, Client: upstream.Client()})
			send := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hi"}`))
			send.Header.Set("Content-Type", "application/json")
			w0 := httptest.NewRecorder()
			h.ServeHTTP(w0, send)
			if w0.Code != 200 {
				t.Fatalf("send %d", w0.Code)
			}
			req := httptest.NewRequest("POST", "http://localhost/pocket/stop", strings.NewReader(`{"session":"ses_test"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != 502 {
				t.Fatalf("accepted invalid interrupt ack: %d %s", w.Code, w.Body.String())
			}
		})
	}
}
