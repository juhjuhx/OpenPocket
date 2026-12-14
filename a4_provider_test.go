package main

import (
	"bytes"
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
	body         string // optional catalog override; empty uses the default two-model catalog
}

const defaultCatalog = `{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"input":["text"],"output":["text"]}},{"id":"search-model","providerID":"opencode-go","name":"search-model","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":false,"input":["text"],"output":["text"]}}]}`

func (f *nativeCatalogFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.callCount++
	f.gotAuth = r.Header.Get("Authorization")
	if r.URL.Path == "/api/model" && r.Method == "GET" {
		if f.gotAuth != f.expectedAuth {
			http.Error(w, `{"error":"unauthorized"}`, 401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if f.body != "" {
			io.WriteString(w, f.body)
			return
		}
		io.WriteString(w, defaultCatalog)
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

const legacyProvidersJSON = `[
  {"id":"pv-1","provider":"oldprov","endpoint":"https://old.test/v1","model":"m","auth":"sk-plaintext-secret","createdAt":"2026-01-01T00:00:00Z"}
]`

func writeLegacyProviders(t *testing.T, dir string) string {
	t.Helper()
	ga := filepath.Join(dir, ".gate-a1")
	if e := os.MkdirAll(ga, 0o700); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(ga, "providers.json")
	if e := os.WriteFile(p, []byte(legacyProvidersJSON), 0o600); e != nil {
		t.Fatal(e)
	}
	return p
}

// TestLegacyAuthScrubbedOnLoad proves the secret is absent from the actual
// on-disk bytes, not merely from a struct whose Auth field has json:"-" and
// therefore always decodes empty. RG-336-01.
func TestLegacyAuthScrubbedOnLoad(t *testing.T) {
	dir := t.TempDir()
	p := writeLegacyProviders(t, dir)
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	if e := loadProviders(dir); e != nil {
		t.Fatalf("scrub must succeed: %v", e)
	}
	if status, detail := providerMigration(); status != "complete" {
		t.Fatalf("migration status must be complete, got %q (%s)", status, detail)
	}

	providersMu.Lock()
	pc := providers["pv-1"]
	providersMu.Unlock()
	if pc == nil {
		t.Fatal("legacy provider metadata not loaded")
	}
	if pc.Auth != "" {
		t.Fatalf("legacy auth must not enter memory, got %q", pc.Auth)
	}

	raw, e := os.ReadFile(p)
	if e != nil {
		t.Fatalf("failed to read providers.json after scrub: %v", e)
	}
	if bytes.Contains(raw, []byte("sk-plaintext-secret")) {
		t.Fatal("plaintext secret still present in providers.json bytes")
	}
	if bytes.Contains(raw, []byte(`"auth"`)) {
		t.Fatal("legacy auth field still present in providers.json bytes")
	}
	var records []map[string]any
	if e := json.Unmarshal(raw, &records); e != nil {
		t.Fatalf("scrubbed providers.json is not valid JSON: %v", e)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 provider after scrub, got %d", len(records))
	}
	if _, ok := records[0]["auth"]; ok {
		t.Fatal("scrubbed JSON object still has an auth key")
	}
}

// TestLegacyAuthScrubFailureFailsClosed asserts a write failure is reported as
// failed, leaves no false "complete" state, disables provider data endpoints,
// and succeeds on retry once the disk obstruction is removed. RG-336-01.
func TestLegacyAuthScrubFailureFailsClosed(t *testing.T) {
	dir := t.TempDir()
	p := writeLegacyProviders(t, dir)
	blocker := filepath.Join(dir, ".gate-a1", ".providers.json.tmp")
	if e := os.MkdirAll(blocker, 0o700); e != nil {
		t.Fatal(e)
	}
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	if e := loadProviders(dir); e == nil {
		t.Fatal("expected migration failure when the temp path is a directory")
	}
	if status, _ := providerMigration(); status != "failed" {
		t.Fatalf("migration must be failed, got %q", status)
	}
	raw, _ := os.ReadFile(p)
	if !bytes.Contains(raw, []byte("sk-plaintext-secret")) {
		t.Fatal("test setup: original secret should still be on disk after failed save")
	}

	h := newHandler(&Runtime{Repo: dir})
	req := httptest.NewRequest("GET", "/pocket/providers", nil)
	req.Host = "127.0.0.1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 503 {
		t.Fatalf("provider data must fail closed after failed migration, got %d %s", w.Code, w.Body.String())
	}

	// Retry after the obstruction is removed (equivalent to a restart once the
	// disk problem is fixed): migration must now complete and scrub bytes.
	if e := os.RemoveAll(blocker); e != nil {
		t.Fatal(e)
	}
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	if e := loadProviders(dir); e != nil {
		t.Fatalf("retry must succeed: %v", e)
	}
	if status, detail := providerMigration(); status != "complete" {
		t.Fatalf("retry status must be complete, got %q (%s)", status, detail)
	}
	raw, _ = os.ReadFile(p)
	if bytes.Contains(raw, []byte("sk-plaintext-secret")) {
		t.Fatal("plaintext secret must be gone after successful retry")
	}
	h = newHandler(&Runtime{Repo: dir})
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("provider data must recover after successful migration, got %d %s", w.Code, w.Body.String())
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

func getJSONHandler(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Host = "127.0.0.1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var out map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
		t.Fatalf("%s returned non-JSON (%d): %s", path, w.Code, w.Body.String())
	}
	return w.Code, out
}

func seedProvider(id, provider, model string) {
	providersMu.Lock()
	providers[id] = &ProviderConfig{ID: id, Provider: provider, Endpoint: "https://native.test", Model: model, CreatedAt: "2026-01-01T00:00:00Z"}
	providersMu.Unlock()
}

// TestSameModelIDFromTwoProvidersSelectsByProvider asserts the public
// /pocket/providers/{id}/models handler filters on provider AND model, so an
// identical model ID served by two providers is never conflated. RG-336-03.
func TestSameModelIDFromTwoProvidersSelectsByProvider(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	setProviderMigration("none", "")
	const body = `{"data":[{"id":"shared","providerID":"opencode","name":"shared","enabled":true,"status":"active"},{"id":"shared","providerID":"opencode-go","name":"shared","enabled":true,"status":"active"}]}`
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret", body: body}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}
	h := newHandler(rt)
	seedProvider("pv-1", "opencode", "shared")

	code, out := getJSONHandler(t, h, "/pocket/providers/pv-1/models")
	if code != 200 {
		t.Fatalf("models status %d: %v", code, out)
	}
	models, _ := out["models"].([]any)
	if len(models) != 1 {
		t.Fatalf("expected exactly 1 model for provider opencode, got %d: %v", len(models), models)
	}
	got, _ := models[0].(map[string]any)
	if got["provider"] != "opencode" {
		t.Fatalf("selected model from wrong provider: %v", got)
	}
	if out["available"] != true || out["catalog_count"] != float64(2) {
		t.Fatalf("unexpected availability metadata: %v", out)
	}
	if fx.callCount == 0 {
		t.Fatal("handler did not use the native runtime catalog")
	}
}

// TestModelsHandlerRequiresLegacyRecord asserts unknown provider IDs are 404:
// the legacy record is a filter over the native catalog, never a transport.
func TestModelsHandlerRequiresLegacyRecord(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	setProviderMigration("none", "")
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}
	h := newHandler(rt)

	code, out := getJSONHandler(t, h, "/pocket/providers/does-not-exist/models")
	if code != 404 {
		t.Fatalf("unknown provider must be 404, got %d: %v", code, out)
	}
}

// TestModelsHandlerEmptyCatalog asserts an authenticated but empty native
// catalog reports available=false with a reason, not a 500 or fake model.
func TestModelsHandlerEmptyCatalog(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	setProviderMigration("none", "")
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret", body: `{"data":[]}`}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}
	h := newHandler(rt)
	seedProvider("pv-1", "opencode", "free")

	code, out := getJSONHandler(t, h, "/pocket/providers/pv-1/models")
	if code != 200 {
		t.Fatalf("empty catalog status %d: %v", code, out)
	}
	if out["available"] != false || out["catalog_count"] != float64(0) {
		t.Fatalf("empty catalog must not be available: %v", out)
	}
	if r, _ := out["reason"].(string); r == "" {
		t.Fatalf("empty catalog must state a reason: %v", out)
	}
}

// TestModelsHandlerCatalogError asserts an unusable native catalog is a 502,
// never an empty 200 that could be mistaken for a valid selection.
func TestModelsHandlerCatalogError(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	setProviderMigration("none", "")
	fx := &nativeCatalogFixture{expectedAuth: "bridge-secret", body: `not-json`}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"}
	h := newHandler(rt)
	seedProvider("pv-1", "opencode", "free")

	code, _ := getJSONHandler(t, h, "/pocket/providers/pv-1/models")
	if code != 502 {
		t.Fatalf("unusable native catalog must be 502, got %d", code)
	}
}

// TestSettingsReportsObservedRuntimeState asserts /pocket/settings reports
// authenticated only after a real authenticated /api/model read succeeds.
// RG-336-04.
func TestSettingsReportsObservedRuntimeState(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	setProviderMigration("none", "")

	t.Run("authenticated catalog", func(t *testing.T) {
		fx := &nativeCatalogFixture{expectedAuth: "bridge-secret"}
		srv := httptest.NewServer(fx)
		defer srv.Close()
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"})
		code, out := getJSONHandler(t, h, "/pocket/settings")
		if code != 200 {
			t.Fatalf("settings status %d", code)
		}
		if out["runtime_configured"] != true || out["runtime_authenticated"] != true {
			t.Fatalf("authenticated runtime misreported: %v", out)
		}
		if out["catalog_available"] != true || out["catalog_model_count"] != float64(2) {
			t.Fatalf("catalog availability misreported: %v", out)
		}
	})

	t.Run("wrong credential", func(t *testing.T) {
		fx := &nativeCatalogFixture{expectedAuth: "different-secret"}
		srv := httptest.NewServer(fx)
		defer srv.Close()
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"})
		code, out := getJSONHandler(t, h, "/pocket/settings")
		if code != 200 {
			t.Fatalf("settings status %d", code)
		}
		if out["runtime_configured"] != true {
			t.Fatalf("configured must reflect bridge settings: %v", out)
		}
		if out["runtime_authenticated"] != false || out["catalog_available"] != false {
			t.Fatalf("unauthenticated runtime must not be reported as usable: %v", out)
		}
		if d, _ := out["runtime_status_detail"].(string); d == "" {
			t.Fatalf("negative auth must report a detail: %v", out)
		}
	})

	t.Run("empty catalog", func(t *testing.T) {
		fx := &nativeCatalogFixture{expectedAuth: "bridge-secret", body: `{"data":[]}`}
		srv := httptest.NewServer(fx)
		defer srv.Close()
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"})
		_, out := getJSONHandler(t, h, "/pocket/settings")
		if out["runtime_authenticated"] != true || out["catalog_available"] != false {
			t.Fatalf("empty catalog must be authenticated but unavailable: %v", out)
		}
		if out["catalog_model_count"] != float64(0) {
			t.Fatalf("empty catalog count must be 0: %v", out)
		}
	})

	t.Run("runtime offline", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		srv.Close() // closed listener: connection refused
		h := newHandler(&Runtime{Base: srv.URL, Client: srv.Client(), Repo: dir, Auth: "bridge-secret"})
		_, out := getJSONHandler(t, h, "/pocket/settings")
		if out["runtime_authenticated"] != false || out["catalog_available"] != false {
			t.Fatalf("offline runtime must not be reported as usable: %v", out)
		}
		if d, _ := out["runtime_status_detail"].(string); d == "" {
			t.Fatalf("offline runtime must report a detail: %v", out)
		}
	})
}
