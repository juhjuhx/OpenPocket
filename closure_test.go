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
	for _, ms := range [][]Model{nil, {a, b, c}, {c, b, a}, {a, c}, {c}} {
		for _, sticky := range []string{"", "opencode/chat", "opencode/tools", "opencode/paid", "missing"} {
			for _, intent := range []string{"work", "document", "chat", "write", "research", "bad"} {
				var want *Model
				if intent == "work" || intent == "document" {
					for _, m := range ms {
						if m.Capabilities.Tools && eligible(m) {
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
				} else if intent != "bad" {
					want = choose(ms, sticky, "hello")
				}
				got := chooseTask(ms, sticky, "hello", intent)
				if (want == nil) != (got == nil) || want != nil && want.key() != got.key() {
					t.Fatalf("route mismatch %s %s", sticky, intent)
				}
			}
		}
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
					w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}]}]}`))
				case "/api/session":
					w.Write([]byte(`{"data":{"id":"ses_test"}}`))
				case "/api/session/ses_test/message":
					w.Write([]byte(`{"data":[]}`))
				case "/api/session/ses_test/prompt":
					calls++
					w.WriteHeader(code)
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
