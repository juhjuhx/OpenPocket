package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// G05 helper: local-protected handler with a known secret.
func g05Handler(t *testing.T, secret string) http.Handler { return protectLocal(newHandler(&Runtime{Journal: filepath.Join(t.TempDir(), "journal.json")}), secret) }

// G05: /pocket/status is the SSOT for readiness. ready_for_submission must be
// true only when the bridge is reachable AND the catalog has eligible models.
func TestG05StatusShapeIsSSOT(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	h := protectLocal(newHandler(&Runtime{Journal: filepath.Join(t.TempDir(), "journal.json")}), secret)
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/status", nil)
	req.SetBasicAuth("pocket", secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var j map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
		t.Fatalf("json: %v", err)
	}
	for _, k := range []string{"ready_for_submission", "runtime_auth_state", "eligible_model_count", "bridge_process_state"} {
		if _, ok := j[k]; !ok {
			t.Fatalf("missing SSOT key %s", k)
		}
	}
	if rfs, ok := j["ready_for_submission"].(bool); ok && rfs {
		if n, _ := j["eligible_model_count"].(float64); n == 0 {
			t.Fatalf("ready_for_submission=true but eligible_model_count=0 - masquerading success")
		}
	}
}

// G05: send must be refused with 4xx when runtime is not ready (no fake 200).
func TestG05SendRefusedWhenNotReady(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	h := protectLocal(newHandler(&Runtime{Journal: filepath.Join(t.TempDir(), "journal.json")}), secret)
	body := strings.NewReader(`{"text":"nonce-g05"}`)
	req := httptest.NewRequest("POST", "http://127.0.0.1:8787/pocket/send", body)
	req.SetBasicAuth("pocket", secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == 200 {
		var j map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &j)
		if j["session"] == nil || j["taskID"] == nil {
			t.Fatalf("send returned 200 without real session/taskID: %s", rec.Body.String())
		}
	} else if rec.Code < 400 || rec.Code > 499 {
		t.Fatalf("expected 4xx refusal, got %d", rec.Code)
	}
}
