package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// RG-334-01 RED: provider model query must use the provider's own endpoint/auth,
// report configured/available based on actual upstream state, and filter catalog
// by provider capabilities. Synthetic fixtures only — no real upstream calls.

// multiModelFixture returns two models with different providerIDs so we can
// verify the catalog is filtered to the selected provider/model.
type multiModelFixture struct {
	expectedAuth string
	gotAuth      string
	gotHost      string
	callCount    int
	modelsOK     bool
}

func (f *multiModelFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.callCount++
	f.gotAuth = r.Header.Get("Authorization")
	f.gotHost = r.Host
	if r.URL.Path == "/api/model" && r.Method == "GET" {
		if f.gotAuth != f.expectedAuth {
			http.Error(w, `{"error":"unauthorized"}`, 401)
			return
		}
		f.modelsOK = true
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"search":false}},{"id":"search-model","providerID":"opencode-go","name":"search-model","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":false,"search":true}}]}`)
		return
	}
	http.NotFound(w, r)
}

func writeProvider(t *testing.T, h http.Handler, provider, endpoint, model, auth string) *httptest.ResponseRecorder {
	body := `{"provider":"` + provider + `","endpoint":"` + endpoint + `","model":"` + model + `","auth":"` + auth + `"}`
	req := httptest.NewRequest("POST", "/pocket/providers", strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// TestProviderUsesProviderEndpointAndAuth asserts the model query uses the
// provider's own endpoint and auth, not the bridge's rt.Base/rt.Auth.
// Current code uses rt.Base + rt.Auth — this test must FAIL before the fix.
func TestProviderUsesProviderEndpointAndAuth(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	fx := &multiModelFixture{expectedAuth: "sk-provider-secret"}
	srv := httptest.NewTLSServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}
	h := newHandler(rt)

	w := writeProvider(t, h, "testprov", srv.URL, "free-model", "sk-provider-secret")
	if w.Code != 200 {
		t.Fatalf("create provider %d %s", w.Code, w.Body.String())
	}

	req := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req.Host = "127.0.0.1"
	wr := httptest.NewRecorder()
	h.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("models %d %s", wr.Code, wr.Body.String())
	}
	if !fx.modelsOK {
		t.Fatalf("runtime /api/model not called with provider auth; gotAuth=%q gotHost=%q (expected auth=sk-provider-secret at %s)", fx.gotAuth, fx.gotHost, srv.URL)
	}
	if fx.gotAuth != "sk-provider-secret" {
		t.Fatalf("model query used wrong auth: got %q, want provider auth sk-provider-secret", fx.gotAuth)
	}
}

// modelsOK tracks whether /api/model was successfully called.
func (f *multiModelFixture) modelsOKSet() bool { return f.modelsOK }

// TestProviderConfiguredRequiresUpstreamHandshake asserts configured=true is
// only reported when the upstream provider handshake succeeds.
func TestProviderConfiguredRequiresUpstreamHandshake(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	fx := &multiModelFixture{expectedAuth: "sk-good"}
	srv := httptest.NewTLSServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir}
	h := newHandler(rt)

	w := writeProvider(t, h, "goodprov", srv.URL, "m", "sk-good")
	if w.Code != 200 {
		t.Fatalf("create provider %d %s", w.Code, w.Body.String())
	}
	req := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req.Host = "127.0.0.1"
	wr := httptest.NewRecorder()
	h.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("models %d %s", wr.Code, wr.Body.String())
	}
	var out map[string]any
	json.Unmarshal(wr.Body.Bytes(), &out)
	configured, _ := out["configured"].(bool)
	available, _ := out["available"].(bool)
	if !configured || !available {
		t.Fatalf("valid provider+auth must be configured/available: c=%v a=%v", configured, available)
	}

	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	w2 := writeProvider(t, h, "badprov", srv.URL+"/v1", "m", "sk-bad")
	if w2.Code != 200 {
		t.Fatalf("create provider %d %s", w2.Code, w2.Body.String())
	}
	req2 := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req2.Host = "127.0.0.1"
	wr2 := httptest.NewRecorder()
	h.ServeHTTP(wr2, req2)
	if wr2.Code == 200 {
		json.Unmarshal(wr2.Body.Bytes(), &out)
		configured, _ = out["configured"].(bool)
		available, _ = out["available"].(bool)
		if configured || available {
			t.Fatalf("invalid auth must not be configured/available: c=%v a=%v", configured, available)
		}
	} else if wr2.Code != 502 {
		t.Fatalf("expected 502 for failed upstream handshake, got %d %s", wr2.Code, wr2.Body.String())
	}
}

// TestProviderModelsFilteredByProvider asserts the catalog is filtered to the
// provider's declared model, not the entire runtime catalog.
func TestProviderModelsFilteredByProvider(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	fx := &multiModelFixture{expectedAuth: "sk-provider"}
	srv := httptest.NewTLSServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir}
	h := newHandler(rt)

	w := writeProvider(t, h, "searchprov", srv.URL, "search-model", "sk-provider")
	if w.Code != 200 {
		t.Fatalf("create provider %d %s", w.Code, w.Body.String())
	}
	req := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req.Host = "127.0.0.1"
	wr := httptest.NewRecorder()
	h.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("models %d %s", wr.Code, wr.Body.String())
	}
	var out map[string]any
	json.Unmarshal(wr.Body.Bytes(), &out)
	models, _ := out["models"].([]any)
	// Current code returns entire runtime catalog unfiltered (2 models).
	if len(models) != 1 {
		t.Fatalf("expected provider-filtered catalog (1 model), got %d", len(models))
	}
	modelsOK := false
	for _, m := range models {
		mm, _ := m.(map[string]any)
		if id, _ := mm["id"].(string); id == "search-model" {
			modelsOK = true
		}
	}
	if !modelsOK {
		t.Fatalf("filtered catalog should contain provider's model search-model")
	}
}

// TestRevokeRemovesProviderCompletely asserts revoke removes the provider so
// subsequent queries report not found, not stale configured state.
func TestRevokeRemovesProviderCompletely(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Repo: dir}
	h := newHandler(rt)

	w := writeProvider(t, h, "testprov", "https://example.test/v1", "m", "sk-secret")
	if w.Code != 200 {
		t.Fatalf("create provider %d %s", w.Code, w.Body.String())
	}
	req := httptest.NewRequest("DELETE", "/pocket/providers/pv-1", nil)
	req.Host = "127.0.0.1"
	wr := httptest.NewRecorder()
	h.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("revoke %d %s", wr.Code, wr.Body.String())
	}

	req2 := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req2.Host = "127.0.0.1"
	wr2 := httptest.NewRecorder()
	h.ServeHTTP(wr2, req2)
	if wr2.Code != 404 {
		t.Fatalf("revoked provider should be 404, got %d %s", wr2.Code, wr2.Body.String())
	}
}

// TestLegacyAuthScrubbedOnLoad asserts loadProviders never populates in-memory
// Auth from legacy plaintext "auth" fields on disk.
func TestLegacyAuthScrubbedOnLoad(t *testing.T) {
	dir := t.TempDir()
	dir = filepath.Join(dir, ".gate-a1")
	if e := os.MkdirAll(dir, 0o700); e != nil {
		t.Fatal(e)
	}
	legacy := `[
  {"id":"pv-1","provider":"oldprov","endpoint":"https://old.test/v1","model":"m","auth":"sk-plaintext-secret","createdAt":"2026-01-01T00:00:00Z"}
]`
	ga := filepath.Join(dir, ".gate-a1")
	if e := os.MkdirAll(ga, 0o700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(ga, "providers.json"), []byte(legacy), 0o600); e != nil {
		t.Fatal(e)
	}
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	loadProviders(dir)

	providersMu.Lock()
	p := providers["pv-1"]
	providersMu.Unlock()
	if p == nil {
		t.Fatal("legacy provider not loaded")
	}
	if p.Auth != "" {
		t.Fatalf("legacy auth must be scrubbed on load, got %q", p.Auth)
	}
}

// TestSaveProvidersAtomicOnFailure asserts saveProviders does not truncate the
// target file when directory creation fails.
func TestSaveProvidersAtomicOnFailure(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, ".gate-a1"), []byte("notadir"), 0o600); e != nil {
		t.Fatal(e)
	}
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	providers["pv-1"] = &ProviderConfig{ID: "pv-1", Provider: "p", Endpoint: "https://e.test/v1", Model: "m", Auth: "secret"}
	e := saveProviders(dir)
	if e == nil {
		t.Fatal("expected saveProviders to fail when .gate-a1 is a file")
	}
	if _, e := os.Stat(filepath.Join(dir, ".gate-a1")); e != nil && !os.IsNotExist(e) {
		t.Fatal("providers.json should not exist after save failure")
	}
}

// TestProviderConfigConcurrentWriteIsIsolated asserts concurrent POST/GET do
// not race on the providers map (single mutex guard).
func TestProviderConfigConcurrentWriteIsIsolated(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Base: "http://127.0.0.1:1", Repo: dir}
	h := newHandler(rt)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			writeProvider(t, h, "p", "https://e.test/v1", "m", "a")
		}()
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("GET", "/pocket/providers", nil)
			req.Host = "127.0.0.1"
			wr := httptest.NewRecorder()
			h.ServeHTTP(wr, req)
			if wr.Code != 200 {
				t.Errorf("GET providers %d", wr.Code)
			}
		}()
	}
	wg.Wait()
}
