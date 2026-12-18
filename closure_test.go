package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRejectTrailingRuntimeJSON(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":[]} {"extra":true}`)) }))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	if _, err := rt.models(context.Background()); err == nil {
		t.Fatal("accepted trailing runtime JSON")
	}
}
func TestRejectTrailingPromptJSON(t *testing.T) {
	rt := Runtime{Base: "http://127.0.0.1:1", Client: &http.Client{Timeout: time.Second}}
	for _, body := range []string{`{"text":"hi"} {}`, `{"text":"hi","typo":1}`} {
		r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		testHandler(t, &rt).ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatalf("accepted %s: %d", body, w.Code)
		}
	}
}
func TestStatusDoesNotWaitForSlowRuntime(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Write([]byte(`{"data":[]}`))
	}))
	defer s.Close()
	h := testHandler(t, &Runtime{Base: s.URL, Client: s.Client()})
	done := make(chan struct{})
	go func() {
		r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hi"}`))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(httptest.NewRecorder(), r)
		close(done)
	}()
	<-started
	poll := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_unknown", nil))
		poll <- w.Code
	}()
	select {
	case code := <-poll:
		if code != 404 {
			t.Errorf("code %d", code)
		}
	case <-time.After(250 * time.Millisecond):
		t.Error("unrelated session blocked by slow catalog")
	}
	// unblock handler before closing fixture
	close(release)
	<-done
}
func TestRouteEquivalence(t *testing.T) {
	a := model("chat", "opencode", 0, 0)
	b := model("tools", "opencode", 0, 0)
	b.Capabilities.Tools = true
	c := model("paid", "opencode", 0, 1)
	c.Capabilities.Tools = true
	d := model("search", "opencode", 0, 0)
	d.Capabilities.Input = []string{"text"}
	d.Capabilities.Output = []string{"text"}
	for _, ms := range [][]Model{nil, {a, b, c}, {c, b, a}, {a, c}, {c}, {d}, {a, d}, {b, d}} {
		for _, sticky := range []string{"", "opencode/chat", "opencode/tools", "opencode/paid", "opencode/search", "missing"} {
			for _, intent := range []string{"work", "document", "chat", "write", "research", "bad"} {
				var want *Model
				switch intent {
				case "work", "document":
					for _, m := range ms {
						if eligible(m) && m.Capabilities.Tools {
							if m.key() == sticky {
								copy := m
								want = &copy
								break
							}
							if want == nil {
								copy := m
								want = &copy
							}
						}
					}
				case "research":
					// websearch unavailable -> research must be nil
					want = nil
				case "", "chat", "write":
					// pick() order: sticky first (if eligible), then first eligible model.
					if sticky != "" {
						for _, m := range ms {
							if eligible(m) && m.key() == sticky {
								copy := m
								want = &copy
								break
							}
						}
					}
					if want == nil {
						for _, m := range ms {
							if eligible(m) {
								copy := m
								want = &copy
								break
							}
						}
					}
				}
				got := chooseTask(ms, sticky, "hello", intent, "", false)
				if (want == nil) != (got == nil) || want != nil && want.key() != got.key() {
					t.Fatalf("route mismatch %s %s: want %v got %v", sticky, intent, want, got)
				}
			}
		}
	}
}

func TestResearchRequiresNativeWebsearch(t *testing.T) {
	// websearchProvider not available -> research must be Unavailable, not fall through to chat routing.
	noSearch := model("chat", "opencode", 0, 0)
	noSearch.Capabilities.Input = []string{"text"}
	noSearch.Capabilities.Output = []string{"text"}
	noSearch.Capabilities.Tools = true
	if got := chooseTask([]Model{noSearch}, "", "hello", "research", "", false); got != nil {
		t.Fatalf("research without websearch provider must return nil, got %s", got.key())
	}
	// websearchProvider available but model lacks tools -> research must be Unavailable.
	noTools := model("chat", "opencode", 0, 0)
	noTools.Capabilities.Input = []string{"text"}
	noTools.Capabilities.Output = []string{"text"}
	if got := chooseTask([]Model{noTools}, "", "hello", "research", "", true); got != nil {
		t.Fatalf("research without tools must return nil, got %s", got.key())
	}
	// websearchProvider available + model with tools -> research routes.
	hasSearch := model("searcher", "opencode", 0, 0)
	hasSearch.Capabilities.Input = []string{"text"}
	hasSearch.Capabilities.Output = []string{"text"}
	hasSearch.Capabilities.Tools = true
	if got := chooseTask([]Model{hasSearch}, "", "hello", "research", "", true); got == nil || got.key() != "opencode/searcher" {
		t.Fatalf("research with websearch provider must route to searcher, got %v", got)
	}
}

func TestWorkRequiresToolCapability(t *testing.T) {
	// No model with Tools capability -> work must be Unavailable.
	noTools := model("chat", "opencode", 0, 0)
	noTools.Capabilities.Input = []string{"text"}
	noTools.Capabilities.Output = []string{"text"}
	if got := chooseTask([]Model{noTools}, "", "hello", "work", "", false); got != nil {
		t.Fatalf("work without tool capability must return nil, got %s", got.key())
	}
	// Model with Tools capability -> work routes to it.
	hasTools := model("worker", "opencode", 0, 0)
	hasTools.Capabilities.Input = []string{"text"}
	hasTools.Capabilities.Output = []string{"text"}
	hasTools.Capabilities.Tools = true
	if got := chooseTask([]Model{hasTools}, "", "hello", "work", "", false); got == nil || got.key() != "opencode/worker" {
		t.Fatalf("work with tool capability must route to worker, got %v", got)
	}
}

func TestRuntimeResponseLimit(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[]}` + strings.Repeat(" ", (8<<20)+1)))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	if _, err := rt.models(context.Background()); err == nil {
		t.Fatal("oversized response accepted")
	}
}

func TestNoAutomaticReplayAfterRateLimit(t *testing.T) {
	for _, code := range []int{403, 429, 502} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			calls := 0
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/model":
					w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
				case "/api/session":
					w.Write([]byte(`{"data":{"id":"ses_test"}}`))
				case "/api/session/ses_test/message":
					w.Write([]byte(`{"data":[]}`))
				case "/api/session/ses_test/prompt":
					calls++
					w.WriteHeader(code)
				case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
					http.NotFound(w, r)
				}
			}))
			defer upstream.Close()
			h := testHandler(t, &Runtime{Base: upstream.URL, Client: upstream.Client()})
			send := func(body string) int {
				r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w.Code
			}
			if got := send(`{"text":"first"}`); got != 502 {
				t.Fatalf("first status %d", got)
			}
			if got := send(`{"text":"again","session":"ses_test"}`); got != 409 {
				t.Fatalf("replay status %d", got)
			}
			if calls != 1 {
				t.Fatalf("prompt called %d times", calls)
			}
		})
	}
}
