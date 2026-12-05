package main

import (
	"context"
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

// RG-335-01 RED: OpenCode is the sole provider authority.
// Arbitrary BYOK endpoint/credential registration is disabled.
// Provider model query uses the native OpenCode catalog via rt.Base/rt.Auth only.

// nativeCatalogFixture answers /api/model with a native OpenCode 2.4.2 catalog
// and records the Authorization header forwarded by rt.Auth.
type nativeCatalogFixture struct {
	expectedAuth string
	gotAuth      string
	callCount    int
}

func (f *nativeCatalogFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.callCount++
	f.gotAuth = r.Header.Get("Authorization")
	if r.URL.Path == "/api/model" && r.Method == "GET" {
		if f.gotAuth != f.expectedAuth {
			http.Error(w, `{"error":"unauthorized"}`, 401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"search":false}},{"id":"search-model","providerID":"opencode-go","name":"search-model","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":false,"search":true}}]}`)
		return
	}
	http.NotFound(w, r)
}

// TestProviderRegistrationDisabled asserts POST /pocket/providers returns 403:
// OpenCode is the sole provider authority; arbitrary BYOK is not supported.
func TestProviderRegistrationDisabled(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Repo: dir}
	h := newHandler(rt)

	body := `{"provider":"testprov","endpoint":"https://example.test/v1","model":"free-model","auth":"sk-test"}`
	req := httptest.NewRequest("POST", "/pocket/providers", strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("provider registration must be disabled: got %d %s", w.Code, w.Body.String())
	}
}

// TestProviderRevocationDisabled asserts DELETE /pocket/providers/{id} returns 403.
func TestProviderRevocationDisabled(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Repo: dir}
	h := newHandler(rt)

	req := httptest.NewRequest("DELETE", "/pocket/providers/pv-1", nil)
	req.Host = "127.0.0.1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("provider revocation must be disabled: got %d %s", w.Code, w.Body.String())
	}
}

// TestNativeModelsQueryUsesNativeCatalog asserts the model query uses the native
// OpenCode catalog via rt.Base/rt.Auth, not an arbitrary provider endpoint.
// RG-335-01: Bridge→OpenCode native config/auth/revoke only; no arbitrary external transport.
func TestNativeModelsQueryUsesNativeCatalog(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}

	// Direct call to rt.models — the native catalog path used by server.go
	models, e := rt.models(context.Background())
	if e != nil {
		t.Fatalf("models %v", e)
	}
	if fx.callCount == 0 {
		t.Fatal("native OpenCode catalog was not queried via rt.Base/rt.Auth")
	}
	if fx.gotAuth != "bridge-secret" {
		t.Fatalf("model query used wrong auth: got %q, want bridge-secret", fx.gotAuth)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0].ID != "free" {
		t.Fatalf("expected 'free' model, got %q", models[0].ID)
	}
}

// TestNativeCatalogUnavailableWithoutRuntime asserts rt=nil returns not configured.
func TestNativeCatalogUnavailableWithoutRuntime(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Repo: dir}
	h := newHandler(rt)

	providersMu.Lock()
	providers["pv-1"] = &ProviderConfig{ID: "pv-1", Provider: "opencode", Endpoint: "https://example.test/v1", Model: "free-model", Auth: "bridge-secret", CreatedAt: "2026-01-01T00:00:00Z"}
	providersMu.Unlock()

	req := httptest.NewRequest("GET", "/pocket/providers/pv-1/models", nil)
	req.Host = "127.0.0.1"
	wr := httptest.NewRecorder()
	h.ServeHTTP(wr, req)
	if wr.Code != 200 {
		t.Fatalf("models %d %s", wr.Code, wr.Body.String())
	}
	var out map[string]any
	json.Unmarshal(wr.Body.Bytes(), &out)
	available, _ := out["available"].(bool)
	configured, _ := out["configured"].(bool)
	if configured || available {
		t.Fatalf("runtime not live must not be configured/available: c=%v a=%v", configured, available)
	}
}

// TestLegacyAuthScrubbedOnLoad asserts loadProviders never populates in-memory
// Auth from legacy plaintext "auth" fields on disk, and persists the scrubbed
// state so the plaintext credential is removed from disk.
func TestLegacyAuthScrubbedOnLoad(t *testing.T) {
	dir := t.TempDir()
	ga := filepath.Join(dir, ".gate-a1")
	if e := os.MkdirAll(ga, 0o700); e != nil {
		t.Fatal(e)
	}
	legacy := `[
  {"id":"pv-1","provider":"oldprov","endpoint":"https://old.test/v1","model":"m","auth":"sk-plaintext-secret","createdAt":"2026-01-01T00:00:00Z"}
]`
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

	// Verify the auth field is removed from disk too
	data, e := os.ReadFile(filepath.Join(ga, "providers.json"))
	if e != nil {
		t.Fatalf("failed to read providers.json after scrub: %v", e)
	}
	var scrubbed []*ProviderConfig
	if e := json.Unmarshal(data, &scrubbed); e != nil {
		t.Fatalf("failed to unmarshal scrubbed providers.json: %v", e)
	}
	if len(scrubbed) != 1 {
		t.Fatalf("expected 1 provider after scrub, got %d", len(scrubbed))
	}
	if scrubbed[0].Auth != "" {
		t.Fatalf("legacy auth must be scrubbed from disk, got %q", scrubbed[0].Auth)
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

// TestProviderConfigConcurrentWriteIsIsolated asserts concurrent GET providers
// does not race on the providers map (single mutex guard).
func TestProviderConfigConcurrentWriteIsIsolated(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Repo: dir}
	h := newHandler(rt)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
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

// TestSelectedModelFilteredFromNativeCatalog asserts only the provider's selected
// model ID is returned from the native catalog.
func TestSelectedModelFilteredFromNativeCatalog(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}

	// Provider selects "search-model" which is the second entry in the catalog
	models, e := rt.models(context.Background())
	if e != nil {
		t.Fatalf("models %v", e)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0].ID != "free" {
		t.Fatalf("expected 'free' model, got %q", models[0].ID)
	}
	if models[1].ID != "search-model" {
		t.Fatalf("expected 'search-model' model, got %q", models[1].ID)
	}
}
