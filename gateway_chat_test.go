package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// B10: product /pocket gateway chat stream + cancel. Only the upstream LLM is
// faked; the adapter and the HTTP product path are the real code under test.
func TestGatewayChatStreamProductPath(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\n"))
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n"))
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer up.Close()

	t.Setenv(GatewayKeyEnv, "magpie-openpocket")
	gatewayMu.Lock()
	gatewayProfiles = map[string]*GatewayProfile{}
	gatewayMu.Unlock()
	AddGatewayProfile("local", "Local", up.URL, "magpie-openpocket")

	h := newHandler(nil)
	body := strings.NewReader(`{"model":"group/never-stuck","prompt":"hi","taskID":"t-b10-1"}`)
	r := httptest.NewRequest("POST", "http://127.0.0.1:8787/pocket/gateways/local/chat", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 200 {
		t.Fatalf("chat status %d %s", w.Code, w.Body.String())
	}
	scanner := bufio.NewScanner(strings.NewReader(w.Body.String()))
	var events []string
	var result map[string]any
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event: ") {
			events = append(events, strings.TrimPrefix(line, "event: "))
		}
		if strings.HasPrefix(line, "data: ") {
			var v map[string]any
			json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &v)
			if v["state"] == "completed" || v["state"] == "error" || v["state"] == "cancelled" {
				result = v
			}
		}
	}
	if result == nil || result["state"] != "completed" || result["text"] != "hello" {
		t.Fatalf("unexpected result: %v", result)
	}
	if len(events) < 4 {
		t.Fatalf("expected status+delta+delta+result events, got %v", events)
	}
}

func TestGatewayChatCancelProductPath(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n"))
		<-r.Context().Done()
	}))
	defer up.Close()

	t.Setenv(GatewayKeyEnv, "magpie-openpocket")
	gatewayMu.Lock()
	gatewayProfiles = map[string]*GatewayProfile{}
	gatewayMu.Unlock()
	AddGatewayProfile("local", "Local", up.URL, "magpie-openpocket")

	// cancel before stream: endpoint returns cancelled=false (no active task)
	h := newHandler(nil)
	body := strings.NewReader(`{"taskID":"t-b10-none"}`)
	r := httptest.NewRequest("POST", "http://127.0.0.1:8787/pocket/gateways/local/cancel", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("cancel status %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"cancelled":false`) {
		t.Fatalf("unexpected cancel response: %s", w.Body.String())
	}

	// gatewayChatCancelTask registry itself
	ctx, cancel := context.WithCancel(context.Background())
	if err := gatewayChatRegister("t-b10-2", cancel); err != nil {
		t.Fatal(err)
	}
	if !gatewayChatCancelTask("t-b10-2") {
		t.Fatal("registered task must be cancellable")
	}
	if ctx.Err() == nil {
		t.Fatal("cancel func must cancel context")
	}
	_ = time.Second
}
