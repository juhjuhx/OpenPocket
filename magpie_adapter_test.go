package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// R34-EXEC-01: real Magpie gateway adapter contract (fixture covers only the
// upstream LLM, never the Magpie gateway itself). Every request that reaches
// the fixture was forwarded by the adapter through the real gateway contract:
// GET /api/hello, GET /v1/models, POST /v1/chat/completions.

func TestMagpieAdapterHelloAndCatalog(t *testing.T) {
	var helloCalls, catalogCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/hello":
			helloCalls++
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"name":"magpie","version":"0.1.5791"}`))
		case "/v1/models":
			catalogCalls++
			if r.Header.Get("Authorization") != "Bearer magpie-openpocket" {
				t.Errorf("gateway must receive app-named key: %q", r.Header.Get("Authorization"))
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data":[{"id":"group/never-stuck","owned_by":"nvidia","kind":"chat","context_window":1049000},{"id":"auto/free","owned_by":"openrouter","kind":"chat"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	a := NewMagpieAdapter(srv.URL, "magpie-openpocket", 2*time.Second)
	info, err := a.Hello(context.Background())
	if err != nil {
		t.Fatalf("hello: %v", err)
	}
	if info.Name != "magpie" || info.Version != "0.1.5791" {
		t.Fatalf("unexpected identity: %+v", info)
	}
	catalog, err := a.Catalog(context.Background())
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(catalog) != 2 {
		t.Fatalf("catalog len=%d", len(catalog))
	}
	if catalog[0].ID != "group/never-stuck" || !catalog[0].IsGroup() {
		t.Fatalf("group model not detected: %+v", catalog[0])
	}
	if helloCalls != 1 || catalogCalls != 1 {
		t.Fatalf("adapter did not use gateway contract: hello=%d catalog=%d", helloCalls, catalogCalls)
	}
}

func TestMagpieAdapterOpenCodeProviderContract(t *testing.T) {
	contract := MagpieOpenCodeProviderContract("http://127.0.0.1:3425")
	if contract.BaseURL != "http://127.0.0.1:3425/v1" {
		t.Fatalf("base url wrong: %q", contract.BaseURL)
	}
	if contract.NPM != "openai-compatible" {
		t.Fatalf("npm must be openai-compatible: %q", contract.NPM)
	}
	if contract.APIKeyEnv != "MAGPIE_GATEWAY_KEY" {
		t.Fatalf("api key env wrong: %q", contract.APIKeyEnv)
	}
	if strings.Contains(contract.BaseURL, "/api/hello") {
		t.Fatalf("provider base must be /v1, not identity endpoint")
	}
}

func TestMagpieAdapterStreamingAndCancel(t *testing.T) {
	var gotModel, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		gotModel, _ = body["model"].(string)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\n"))
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n"))
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	a := NewMagpieAdapter(srv.URL, "magpie-openpocket", 2*time.Second)
	var parts []string
	err := a.Stream(context.Background(), "group/never-stuck", "hi", "", time.Second, func(s string) {
		parts = append(parts, s)
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if strings.Join(parts, "") != "hello" {
		t.Fatalf("stream parts=%v", parts)
	}
	if gotModel != "group/never-stuck" {
		t.Fatalf("model not forwarded: %q", gotModel)
	}
	if !strings.HasPrefix(gotAuth, "Bearer magpie-") {
		t.Fatalf("auth must name app: %q", gotAuth)
	}
}

func TestMagpieAdapterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := NewMagpieAdapter("http://127.0.0.1:1", "magpie-openpocket", 2*time.Second)
	started := time.Now()
	err := a.Stream(ctx, "auto/free", "hi", "", 3*time.Second, func(string) {})
	if err == nil {
		t.Fatal("cancel must return error")
	}
	if time.Since(started) > 2*time.Second {
		t.Fatalf("cancel too slow: %v", time.Since(started))
	}
}

func TestMagpieAdapterWrongGatewayIdentity(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"not-magpie","version":"9"}`))
	}))
	defer srv.Close()
	a := NewMagpieAdapter(srv.URL, "magpie-openpocket", 2*time.Second)
	if _, err := a.Hello(context.Background()); err == nil {
		t.Fatal("wrong gateway identity must be rejected")
	}
}
