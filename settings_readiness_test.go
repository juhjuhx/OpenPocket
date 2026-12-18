package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// I03 RED before patch: RG339-01 P0 — settings endpoint must return
// ready_for_submission and runtime_auth_state so UI can gate send.
func TestSettingsReadinessFields(t *testing.T) {
	dir := t.TempDir()
	fx := &nativeCatalogFixture{expectedAuth: "Basic test"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Auth: "Basic test", Agent: "plan", Client: srv.Client(), Repo: dir, Journal: filepath.Join(dir, "journal.json")}
	h := newHandler(rt)

	// /pocket/settings must expose readiness fields.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/settings", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("settings HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	if _, ok := out["ready_for_submission"]; !ok {
		t.Fatalf("settings missing ready_for_submission field: %v", out)
	}
	if _, ok := out["runtime_auth_state"]; !ok {
		t.Fatalf("settings missing runtime_auth_state field: %v", out)
	}
}

// I03 RED: settings readiness must match status endpoint (single SSOT).
func TestSettingsReadinessMatchesStatus(t *testing.T) {
	dir := t.TempDir()
	fx := &nativeCatalogFixture{expectedAuth: "Basic test"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Auth: "Basic test", Agent: "plan", Client: srv.Client(), Repo: dir, Journal: filepath.Join(dir, "journal.json")}
	h := newHandler(rt)

	recS := httptest.NewRecorder()
	reqS := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/status", nil)
	h.ServeHTTP(recS, reqS)
	var s map[string]any
	json.Unmarshal(recS.Body.Bytes(), &s)

	recP := httptest.NewRecorder()
	reqP := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/settings", nil)
	h.ServeHTTP(recP, reqP)
	var p map[string]any
	json.Unmarshal(recP.Body.Bytes(), &p)

	if p["ready_for_submission"] != s["ready_for_submission"] {
		t.Fatalf("ready_for_submission mismatch: settings=%v status=%v", p["ready_for_submission"], s["ready_for_submission"])
	}
}
