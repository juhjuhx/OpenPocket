package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func model(id, provider string, input, output float64) Model {
	chat := "chat"
	return Model{ID: id, Provider: provider, Enabled: true, Status: "active", Type: &chat,
		Cost:         []Cost{{Input: &input, Output: &output, Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
}
func TestRouter(t *testing.T) {
	a := model("big-pickle", "opencode", 0, 0)
	b := model("paid", "opencode", 0, 2)
	c := model("fake-free", "other", 0, 0)
	d := model("missing", "opencode", 0, 0)
	d.Cost = nil
	e := model("disabled", "opencode", 0, 0)
	e.Enabled = false
	f := model("old", "opencode", 0, 0)
	f.Status = "deprecated"
	got := pick([]Model{b, c, d, e, f, a}, "", nil, "")
	if got == nil || got.ID != a.ID {
		t.Fatalf("bad pick %v", got)
	}
	if pick([]Model{b, c, d, e, f}, "", nil, "") != nil {
		t.Fatal("unsafe fallback")
	}
}
func TestRouterStickyAndCooldown(t *testing.T) {
	a := model("a", "opencode", 0, 0)
	b := model("b", "opencode", 0, 0)
	if p := pick([]Model{a, b}, "opencode/b", nil, ""); p == nil || p.ID != "b" {
		t.Fatal("lost sticky")
	}
	if p := pick([]Model{a, b}, "opencode/b", map[string]bool{"opencode/b": true}, ""); p == nil || p.ID != "a" {
		t.Fatal("cooldown ignored")
	}
}
func TestCacheCost(t *testing.T) {
	m := model("free", "opencode", 0, 0)
	m.Cost[0].Cache["read"] = float64(1)
	if pick([]Model{m}, "", nil, "") != nil {
		t.Fatal("cache fee accepted")
	}
	m.Cost[0].Cache = nil
	if pick([]Model{m}, "", nil, "") != nil {
		t.Fatal("unknown cache accepted")
	}
}
func TestRuntimeContract(t *testing.T) {
	var calls []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("missing auth")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/model":
			json.NewEncoder(w).Encode(map[string]any{"data": []Model{model("big-pickle", "opencode", 0, 0)}})
		case "/api/session":
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"id": "ses_test"}})
		case "/api/session/ses_test/model":
			w.WriteHeader(204)
		case "/api/session/ses_test/prompt":
			var x map[string]any
			json.NewDecoder(r.Body).Decode(&x)
			if x["text"] != "hello" {
				t.Error("wrong prompt")
			}
			w.Write([]byte(`{"data":{"id":"msg_fixture","sessionID":"ses_test","delivery":"steer"}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[{"id":"msg_3","type":"idle","outcome":"succeeded"},{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"world"}]},{"id":"msg_1","type":"user","text":"hello"}]}`))
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Auth: "Bearer fixture", Client: s.Client()}
	ctx := context.Background()
	ms, err := rt.models(ctx)
	if err != nil || len(ms) != 1 {
		t.Fatalf("models %v %v", ms, err)
	}
	id, _, err := rt.create(ctx, "")
	if err != nil || id != "ses_test" {
		t.Fatalf("create %s %v", id, err)
	}
	if err = rt.switchModel(ctx, id, ms[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.prompt(ctx, id, "hello"); err != nil {
		t.Fatal(err)
	}
	msg, err := rt.messages(ctx, id)
	if err != nil || len(msg) != 3 || msg[1].Text != "world" {
		t.Fatalf("messages %v %v", msg, err)
	}
	if len(calls) != 5 {
		t.Fatal(calls)
	}
}
func TestInvalidSession(t *testing.T) {
	rt := Runtime{}
	if _, err := rt.prompt(context.Background(), "../x", "hi"); err == nil {
		t.Fatal("path traversal")
	}
}
func TestDemoNoRuntime(t *testing.T) {
	s := httptest.NewServer(newHandler(nil))
	defer s.Close()
	r, err := http.Post(s.URL+"/pocket/send", "application/json", strings.NewReader(`{"text":"hello"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if r.StatusCode != 503 {
		t.Fatal(r.StatusCode)
	}
}

func TestTaskAwareRoute(t *testing.T) {
	a := model("chat", "opencode", 0, 0)
	a.Capabilities.Input = []string{"text"}
	a.Capabilities.Output = []string{"text"}
	b := model("tools", "opencode", 0, 0)
	b.Capabilities.Input = []string{"text"}
	b.Capabilities.Output = []string{"text"}
	b.Capabilities.Tools = true
	p := chooseTask([]Model{a, b}, "", "請修改程式並執行測試", "work", "", false)
	if p == nil || p.ID != "tools" {
		t.Fatal("tool capability not preferred")
	}
	p = chooseTask([]Model{a}, "", "請修改程式", "work", "", false)
	if p != nil {
		t.Fatal("tool task routed to incapable model")
	}
	p = chooseTask([]Model{a, b}, "opencode/chat", "翻譯這句話", "chat", "", false)
	if p == nil || p.ID != "chat" {
		t.Fatal("lost session preference")
	}
}
