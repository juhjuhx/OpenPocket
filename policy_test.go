package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExplicitWorkCapability(t *testing.T) {
	a := model("chat", "opencode", 0, 0)
	a.Capabilities.Input = []string{"text"}
	a.Capabilities.Output = []string{"text"}
	b := model("work", "opencode", 0, 0)
	b.Capabilities.Input = []string{"text"}
	b.Capabilities.Output = []string{"text"}
	b.Capabilities.Tools = true
	if m := chooseTask([]Model{a, b}, "opencode/chat", "hello", "work", "", false); m == nil || m.ID != "work" {
		t.Fatal(m)
	}
	if chooseTask([]Model{a}, "", "hello", "work", "", false) != nil {
		t.Fatal("missing tools")
	}
}
func TestUnknownIntent(t *testing.T) {
	a := model("chat", "opencode", 0, 0)
	a.Capabilities.Input = []string{"text"}
	a.Capabilities.Output = []string{"text"}
	if chooseTask([]Model{a}, "", "hello", "unknown", "", false) != nil {
		t.Fatal("unknown intent")
	}
}
func TestPrivateRemoteGate(t *testing.T) {
	h := protectRemote(newHandler(nil), "https://pocket.example.test", "a-long-test-password-123")
	for _, x := range []struct {
		host, origin, pass string
		want               int
	}{{"pocket.example.test", "", "", 401}, {"pocket.example.test", "https://evil.example", "a-long-test-password-123", 403}, {"evil.example", "", "a-long-test-password-123", 403}, {"pocket.example.test", "https://pocket.example.test", "a-long-test-password-123", 200}} {
		r := httptest.NewRequest("GET", "https://"+x.host+"/pocket/status", nil)
		if x.origin != "" {
			r.Header.Set("Origin", x.origin)
		}
		if x.pass != "" {
			r.SetBasicAuth("pocket", x.pass)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatalf("%+v got %d", x, w.Code)
		}
	}
}
func TestNoCrossSiteLocal(t *testing.T) {
	r := httptest.NewRequest("POST", "http://localhost/pocket/send", strings.NewReader(`{"text":"hi"}`))
	r.Header.Set("Origin", "https://evil.example")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newHandler(nil).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func BenchmarkRoute(b *testing.B) {
	m := make([]Model, 100)
	for i := range m {
		m[i] = model("free", "opencode", 0, 0)
		m[i].Capabilities.Tools = true
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if chooseTask(m, "", "hello", "work", "", false) == nil {
			b.Fatal("route")
		}
	}
}

// Exercise the real bridge HTTP handlers against a deterministic upstream fixture.
func TestR1SendPollStop(t *testing.T) {
	var sent bool
	var selected string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/model":
			chat := model("chat", "opencode", 0, 0)
			work := model("work", "opencode", 0, 0)
			work.Capabilities.Tools = true
			json.NewEncoder(w).Encode(map[string]any{"data": []Model{chat, work}})
		case "/api/session":
			var x struct{ Model struct{ ID string } }
			json.NewDecoder(r.Body).Decode(&x)
			selected = x.Model.ID
			w.Write([]byte(`{"data":{"id":"ses_fixture"}}`))
		case "/api/session/ses_fixture/message":
			if sent {
				w.Write([]byte(`{"data":[{"id":"msg_3","type":"idle","outcome":"succeeded"},{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"output"}]},{"id":"msg_1","type":"user","text":"task"}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case "/api/session/ses_fixture/prompt":
			sent = true
			writeTestAdmission(w, r, "msg_fixture")
		case "/api/session/ses_fixture/interrupt":
			w.Write([]byte(`{"interrupted":true}`))
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			w.WriteHeader(404)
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
	if got := send(`{"text":"task","intent":"work"}`); got != 200 || selected != "work" {
		t.Fatalf("got %d selected %s", got, selected)
	}
	if got := send(`{"text":"duplicate","intent":"work","session":"ses_fixture"}`); got != 409 {
		t.Fatal(got)
	}
	r, e := http.Get(bridge.URL + "/pocket/messages?session=ses_fixture")
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	var reply struct {
		Pending  bool
		Messages []Message
	}
	if e = json.NewDecoder(r.Body).Decode(&reply); e != nil || reply.Pending || len(reply.Messages) != 3 || reply.Messages[1].Text != "output" {
		t.Fatalf("%+v %v", reply, e)
	}
	stop, e := http.Post(bridge.URL+"/pocket/stop", "application/json", strings.NewReader(`{"session":"ses_fixture"}`))
	if e != nil {
		t.Fatal(e)
	}
	defer stop.Body.Close()
	if stop.StatusCode != 200 {
		t.Fatal(stop.StatusCode)
	}
}
