package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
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
	for _, k := range []string{"runtime_present", "runtime_process_alive", "runtime_port_reachable", "runtime_authenticated", "catalog_available", "ready_for_submission", "last_probe_at"} {
		if _, ok := s[k]; !ok {
			t.Fatalf("missing observed health field %q in %v", k, s)
		}
	}
	if s["runtime_authenticated"] != false || s["catalog_available"] != false || s["ready_for_submission"] != false {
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
	if s["live"] != true || s["runtime_authenticated"] != true {
		t.Fatalf("authenticated runtime not observed: %v", s)
	}
	if s["catalog_model_count"] != float64(2) {
		t.Fatalf("catalog_model_count=%v want 2", s["catalog_model_count"])
	}
	if s["catalog_available"] != true || s["ready_for_submission"] != true {
		t.Fatalf("ready runtime not reported: %v", s)
	}
	if detail, _ := s["runtime_status_detail"].(string); detail != "" {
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
	if s["runtime_authenticated"] != false || s["catalog_available"] != false || s["ready_for_submission"] != false {
		t.Fatalf("rejected auth falsely healthy: %v", s)
	}
	if detail, _ := s["runtime_status_detail"].(string); !strings.Contains(detail, "401") {
		t.Fatalf("detail=%q want auth failure", detail)
	}
}

func TestStatusLayeredHealthEmptyCatalog(t *testing.T) {
	fx := &nativeCatalogFixture{expectedAuth: "Basic ok", body: `{"data":[]}`}
	srv := httptest.NewServer(fx)
	defer srv.Close()
	rt := &Runtime{Base: srv.URL, Auth: "Basic ok", Agent: "plan", Client: srv.Client()}
	s := fetchStatus(t, newHandler(rt))
	if s["runtime_authenticated"] != true || s["catalog_available"] != false || s["ready_for_submission"] != false {
		t.Fatalf("empty catalog falsely ready: %v", s)
	}
}
