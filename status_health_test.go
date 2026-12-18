package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// R33.8 UAT: /pocket/status must report OBSERVED facts, not just config
// presence. live=true (rt != nil) must never be treated as turn readiness.
func fetchStatus(t *testing.T, h http.Handler) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	return out
}

func TestStatusLayeredHealthNoRuntime(t *testing.T) {
	s := fetchStatus(t, newHandler(nil))
	if s["live"] != false {
		t.Fatalf("live=%v want false", s["live"])
	}
	for _, k := range []string{"live", "runtime_process_state", "runtime_port_state", "runtime_auth_state", "catalog_state", "ready_for_submission", "last_probe_at", "snapshot_generation", "journal_state"} {
		if _, ok := s[k]; !ok {
			t.Fatalf("missing observed health field %q in %v", k, s)
		}
	}
	if s["runtime_auth_state"] != "unknown" || s["catalog_state"] != "not_probed" || s["ready_for_submission"] != false {
		t.Fatalf("no-runtime falsely reports readiness: %v", s)
	}
	// Backward compatibility: live still exists and mirrors runtime presence.
	if s["mode"] != "demo" {
		t.Fatalf("mode=%v want demo", s["mode"])
	}
}

func TestStatusLayeredHealthAuthenticatedCatalog(t *testing.T) {
	fx := &nativeCatalogFixture{expectedAuth: "Basic test"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	dir := t.TempDir()
	rt := &Runtime{Base: srv.URL, Auth: "Basic test", Agent: "plan", Client: srv.Client(), Repo: dir, Journal: filepath.Join(dir, "journal.json")}
	s := fetchStatus(t, newHandler(rt))
	if s["live"] != true || s["runtime_auth_state"] != "reachable" {
		t.Fatalf("authenticated runtime not observed: %v", s)
	}
	if s["catalog_model_count"] != float64(2) {
		t.Fatalf("catalog_model_count=%v want 2", s["catalog_model_count"])
	}
	if s["catalog_state"] != "available" || s["ready_for_submission"] != true {
		t.Fatalf("ready runtime not reported: %v", s)
	}
	if detail, _ := s["last_error_stage"].(string); detail != "" {
		t.Fatalf("unexpected detail %q", detail)
	}
	if stamp, _ := s["last_probe_at"].(string); stamp == "" {
		t.Fatal("last_probe_at missing")
	}
}

func TestStatusLayeredHealthAuthRejected(t *testing.T) {
	fx := &nativeCatalogFixture{expectedAuth: "Basic right"}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Auth: "Basic wrong", Agent: "plan", Client: srv.Client()}
	s := fetchStatus(t, newHandler(rt))
	if s["runtime_auth_state"] != "rejected" || s["catalog_state"] != "not_probed" || s["ready_for_submission"] != false {
		t.Fatalf("rejected auth falsely healthy: %v", s)
	}
	if detail, _ := s["last_error_stage"].(string); detail != "runtime_auth" {
		t.Fatalf("detail=%q want auth failure", detail)
	}
}

func TestStatusLayeredHealthEmptyCatalog(t *testing.T) {
	fx := &nativeCatalogFixture{expectedAuth: "Basic ok", body: `{"data":[]}`}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Auth: "Basic ok", Agent: "plan", Client: srv.Client()}
	s := fetchStatus(t, newHandler(rt))
	if s["runtime_auth_state"] != "reachable" || s["catalog_state"] != "empty" || s["ready_for_submission"] != false {
		t.Fatalf("empty catalog falsely ready: %v", s)
	}
}

// F10: a runtime that answers 5xx is NOT an authentication rejection. The
// bridge must report the port as reachable, auth as unknown, and point at the
// runtime error stage so the user does not chase a credential problem.
func TestStatusServerErrorIsNotAuthRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal fault", http.StatusInternalServerError)
	}))
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client()}
	s := fetchStatus(t, newHandler(rt))
	if s["runtime_auth_state"] == "rejected" {
		t.Fatalf("5xx was misreported as auth rejection: %v", s)
	}
	if s["runtime_auth_state"] != "unknown" {
		t.Fatalf("auth state %v, want unknown", s["runtime_auth_state"])
	}
	if s["runtime_port_state"] != "reachable" {
		t.Fatalf("port state %v, want reachable (the runtime answered)", s["runtime_port_state"])
	}
	if stage, _ := s["last_error_stage"].(string); stage != "runtime_error" {
		t.Fatalf("stage %q, want runtime_error", stage)
	}
	if s["ready_for_submission"] != false {
		t.Fatalf("unhealthy runtime reported ready: %v", s)
	}
}

// F10: a timeout / refused connection is a transport failure, not an auth
// rejection either.
func TestStatusTimeoutIsNotAuthRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Client: srv.Client()}
	s := fetchStatus(t, newHandler(rt))
	if s["runtime_auth_state"] == "rejected" {
		t.Fatalf("timeout was misreported as auth rejection: %v", s)
	}
	if stage, _ := s["last_error_stage"].(string); stage != "network" {
		t.Fatalf("stage %q, want network", stage)
	}
	if s["ready_for_submission"] != false {
		t.Fatalf("timed-out runtime reported ready: %v", s)
	}
}

// F10: 401 and 403 both mean "credential refused" and must be distinguished
// from every other failure mode.
func TestStatus401And403AreAuthRejected(t *testing.T) {
	for _, code := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		status := code
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
		}))
		rt := &Runtime{Base: srv.URL, Client: srv.Client()}
		s := fetchStatus(t, newHandler(rt))
		srv.Close()
		if s["runtime_auth_state"] != "rejected" {
			t.Fatalf("HTTP %d: auth state %v, want rejected", status, s["runtime_auth_state"])
		}
		if stage, _ := s["last_error_stage"].(string); stage != "runtime_auth" {
			t.Fatalf("HTTP %d: stage %q, want runtime_auth", status, stage)
		}
	}
}

// F12: the settings view renders observed state, so /pocket/settings must
// expose the same observation fields as /pocket/status. A settings response
// that only echoes configuration leaves every row at "未觀測".
func TestSettingsExposesObservedState(t *testing.T) {
	h := testHandler(t, &Runtime{Base: "http://127.0.0.1:1", Auth: "x", Journal: filepath.Join(t.TempDir(), "j.json")})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/settings", nil)
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("settings must answer 200, got %d", w.Code)
	}
	var j map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &j); e != nil {
		t.Fatalf("settings is not JSON: %v", e)
	}
	for _, k := range []string{
		"bridge_process_state", "bridge_port_state", "bridge_auth_state",
		"journal_state", "last_probe_at", "binary_version_observed",
	} {
		if _, ok := j[k]; !ok {
			t.Fatalf("settings response is missing observed field %q", k)
		}
	}
	// ready_for_submission must be a real boolean, never a string: the web
	// readiness contract fails closed on anything but literal true.
	if _, ok := j["ready_for_submission"].(bool); !ok {
		t.Fatalf("ready_for_submission must be a boolean, got %T", j["ready_for_submission"])
	}
}
