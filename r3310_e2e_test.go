package main

// G07 REAL FIXTURE E2E (RG339-07): isolated deterministic loopback upstream,
// full turn: send -> assistant text -> journal state + event chain, cost 0,
// no external inference.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFixtureE2EFullTurn(t *testing.T) {
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[{"id":"msg_3","type":"idle","outcome":"succeeded"},{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"fixture assistant reply"}]},{"id":"msg_1","type":"user","text":"hello"}]}`}
	s := a3Upstream(f)
	defer s.Close()
	journal := filepath.Join(t.TempDir(), "journal.json")
	h := testHandler(t, a3Runtime(s, journal))

	// 1. Health: runtime reachable + eligible model.
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/status", nil))
	if w.Code != 200 {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
	var status struct {
		ReadyForSubmission bool   `json:"ready_for_submission"`
		CatalogState       string `json:"catalog_state"`
		EligibleCount      int    `json:"eligible_model_count"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &status); e != nil {
		t.Fatal(e)
	}
	if !status.ReadyForSubmission || status.CatalogState != "available" || status.EligibleCount < 1 {
		t.Fatalf("not ready: %+v", status)
	}

	// 2. Send a real turn.
	w = a3Send(t, h, `{"text":"hello","clientRequestID":"e2e-1"}`)
	if w.Code != 200 {
		t.Fatalf("send %d %s", w.Code, w.Body.String())
	}
	var sendResp struct {
		Session   string `json:"session"`
		Admission string `json:"admission"`
		State     string `json:"state"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &sendResp); e != nil {
		t.Fatal(e)
	}
	if sendResp.Session == "" || sendResp.Admission == "" {
		t.Fatalf("bad send resp %v", sendResp)
	}

	// 3. Pull messages: assistant text from the deterministic fixture.
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/messages?session="+sendResp.Session, nil))
	if w.Code != 200 {
		t.Fatalf("messages %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "fixture assistant reply") {
		t.Fatalf("assistant text missing: %s", w.Body.String())
	}

	// 4. Event chain has real recorded stages in the diagnostics ZIP (no synthesized export).
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/diagnostics", nil))
	if w.Code != 200 {
		t.Fatalf("diagnostics %d", w.Code)
	}
	zr, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if e != nil {
		t.Fatal(e)
	}
	var trace []byte
	for _, zf := range zr.File {
		if zf.Name == "request-trace.jsonl" {
			rc, e := zf.Open()
			if e != nil {
				t.Fatal(e)
			}
			trace, _ = io.ReadAll(rc)
			rc.Close()
		}
	}
	if len(trace) == 0 || !bytes.Contains(trace, []byte("BRIDGE_RECEIVED")) || !bytes.Contains(trace, []byte("ROUTER_ACCEPTED")) {
		t.Fatalf("event chain stages missing from trace: %q", trace)
	}

	// 5. Upstream actually called once: one prompt, one create.
	if atomic.LoadInt32(&f.prompts) != 1 || atomic.LoadInt32(&f.creates) != 1 {
		t.Fatalf("upstream calls prompts=%d creates=%d", atomic.LoadInt32(&f.prompts), atomic.LoadInt32(&f.creates))
	}
}
