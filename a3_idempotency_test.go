package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// Gate A3 — caller-supplied prompt identity (verified on pinned v2.4.2). RED first.

func TestRuntimePromptSendsCallerSuppliedID(t *testing.T) {
	var sent map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&sent)
		w.Write([]byte(`{"data":{"id":"msg_a3_fixed","sessionID":"ses_test","delivery":"steer"}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	if _, err := rt.promptWithID(context.Background(), "ses_test", "hi", "msg_a3_fixed"); err != nil {
		t.Fatal(err)
	}
	if sent["id"] != "msg_a3_fixed" || sent["text"] != "hi" {
		t.Fatalf("prompt payload missing id: %v", sent)
	}
}

func TestBridgePassesDeterministicRuntimePromptID(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var sent map[string]any
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[]}`))
		case "/api/session/ses_test/prompt":
			json.NewDecoder(r.Body).Decode(&sent)
			id, _ := sent["id"].(string)
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "sessionID": "ses_test", "delivery": "steer"}})
		case "/api/agent":
		w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	h := testHandler(t, a3Runtime(up, journal))
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	id, _ := sent["id"].(string)
	if !strings.HasPrefix(id, "msg_a3_") || len(id) != len("msg_a3_")+32 {
		t.Fatalf("not a deterministic runtime id: %q", id)
	}
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1"}`); w.Code != 200 {
		t.Fatalf("reuse %d", w.Code)
	}
	if n := len(sent); n == 0 {
		t.Fatal("prompt was not called once")
	}
}
