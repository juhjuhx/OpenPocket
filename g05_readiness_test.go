package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// G05 helper: local-protected handler with a known secret.
func g05Handler(t *testing.T, secret string) http.Handler {
	return protectLocal(newHandler(&Runtime{Journal: filepath.Join(t.TempDir(), "journal.json")}), secret)
}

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
	// Strict boolean: a client that gates its send button on this field must not
	// have to guess what a string, a number or a null means. "true" as a string
	// and 1 as a number are both refused here, because either would make the
	// web layer's readiness check silently wrong.
	rfs, ok := j["ready_for_submission"].(bool)
	if !ok {
		t.Fatalf("ready_for_submission must be a JSON boolean, got %T (%v)", j["ready_for_submission"], j["ready_for_submission"])
	}
	if rfs {
		n, ok := j["eligible_model_count"].(float64)
		if !ok {
			t.Fatalf("eligible_model_count must be a number, got %T", j["eligible_model_count"])
		}
		if n == 0 {
			t.Fatalf("ready_for_submission=true but eligible_model_count=0 - masquerading success")
		}
	}
	// The refusal side must also be a boolean, not a string "false".
	if !rfs && j["ready_for_submission"] != false {
		t.Fatalf("ready_for_submission=false must be the boolean false")
	}
}

// G05: send must be refused with a 4xx/5xx contract refusal when the runtime
// cannot route, and the refusal must be recorded — never a fake 200.
//
// F08: this used to omit Content-Type and therefore passed through the 415
// branch, which proves nothing about routing. It now sends a valid JSON body
// so the request reaches the router, and it asserts the exact refusal contract
// plus zero upstream side effects.
func TestG05SendRefusedWhenNotReady(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	h := protectLocal(newHandler(&Runtime{Journal: filepath.Join(t.TempDir(), "journal.json")}), secret)
	body := strings.NewReader(`{"text":"nonce-g05","clientRequestID":"g05-notready"}`)
	req := httptest.NewRequest("POST", "http://127.0.0.1:8787/pocket/send", body)
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("pocket", secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code == 415 {
		t.Fatalf("test reached the Content-Type guard, not the readiness path: %s", rec.Body.String())
	}
	// F08: a 200 is not an acceptable outcome here at all. This bridge has no
	// runtime, so it cannot read a catalog and cannot route; accepting a 200
	// that merely carried a session/taskID would let a fake success pass the
	// gate. The refusal must be the documented 502.
	if rec.Code == 200 {
		t.Fatalf("not-ready send returned 200 - a refusal test must never accept success: %s", rec.Body.String())
	}
	if rec.Code != 502 {
		t.Fatalf("not-ready send must be refused with 502 catalog_unavailable, got %d: %s", rec.Code, rec.Body.String())
	}
	// It must carry an error string and must not leak a session or admission.
	var j map[string]any
	if e := json.Unmarshal(rec.Body.Bytes(), &j); e != nil {
		t.Fatalf("refusal body is not JSON: %v %s", e, rec.Body.String())
	}
	if j["error"] == nil || j["error"] == "" {
		t.Fatalf("refusal carried no error contract: %s", rec.Body.String())
	}
	if j["session"] != nil || j["admission"] != nil {
		t.Fatalf("refused send leaked a session/admission: %s", rec.Body.String())
	}
	// The refusal must be visible in the real event chain, attributed to the
	// router, with the catalog-unavailable code — not silently dropped.
	var rejected *RequestEvent
	for _, ev := range RequestEventJSON() {
		if ev.RequestID == "g05-notready" && ev.Stage == EventRouterRejected {
			e := ev
			rejected = &e
		}
	}
	if rejected == nil {
		t.Fatalf("no ROUTER_REJECTED event for the refused send")
	}
	if rejected.ErrorCode != "catalog_unavailable" {
		t.Fatalf("unexpected rejection code %q", rejected.ErrorCode)
	}

	// Expected journal result: the refusal IS recorded, as a failed task. The
	// point is not that nothing is written - a refusal the journal forgets is a
	// refusal nobody can audit - but that what is written says failed and never
	// claims an accepted turn.
	tasksReq := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/tasks", nil)
	tasksReq.SetBasicAuth("pocket", secret)
	tasksRec := httptest.NewRecorder()
	h.ServeHTTP(tasksRec, tasksReq)
	if tasksRec.Code != 200 {
		t.Fatalf("tasks read after refusal: %d %s", tasksRec.Code, tasksRec.Body.String())
	}
	var tl struct {
		Tasks []struct {
			RequestID string `json:"requestID"`
			State     string `json:"state"`
			Session   string `json:"session"`
		} `json:"tasks"`
	}
	if e := json.Unmarshal(tasksRec.Body.Bytes(), &tl); e != nil {
		t.Fatalf("tasks body is not JSON: %v %s", e, tasksRec.Body.String())
	}
	var recorded *struct {
		RequestID string `json:"requestID"`
		State     string `json:"state"`
		Session   string `json:"session"`
	}
	for i := range tl.Tasks {
		if tl.Tasks[i].RequestID == "g05-notready" {
			recorded = &tl.Tasks[i]
		}
	}
	if recorded == nil {
		t.Fatalf("refused send left no journal record at all - the refusal must be auditable")
	}
	if recorded.State != "failed" {
		t.Fatalf("refused send recorded state %q, want failed", recorded.State)
	}
	if recorded.Session != "" {
		t.Fatalf("refused send recorded a session %q - it never had one", recorded.Session)
	}

	// And the journal must record the rejection rather than an admitted turn:
	// a journal that shows a turn for a refused request is the fake-success
	// failure this whole test exists to prevent.
	for _, ev := range RequestEventJSON() {
		if ev.RequestID != "g05-notready" {
			continue
		}
		switch ev.Stage {
		case EventRouterAccepted, EventSessionCreated, EventTurnSubmitted:
			t.Fatalf("refused send reached %s in the event chain", ev.Stage)
		}
	}
}

// G05/F08: a send that IS routable must produce exactly one upstream create
// and one upstream prompt, and the journal must settle on the real outcome.
// This is the positive half of the contract the refusal test guards.
func TestG05SendReadyProducesExactContract(t *testing.T) {
	// The timeline must place the idle outcome AFTER the admission message:
	// reconciliation correlates forward from the admission, so an idle that
	// precedes it cannot settle the turn.
	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[{"id":"msg_3","type":"idle","outcome":"succeeded"},{"id":"msg_2","type":"assistant","content":[{"type":"text","text":"ok"}]},{"id":"msg_adm","type":"user","text":"hello"}]}`}
	s := a3Upstream(f)
	defer s.Close()
	journal := filepath.Join(t.TempDir(), "journal.json")
	h := testHandler(t, a3Runtime(s, journal))

	w := a3Send(t, h, `{"text":"hello","clientRequestID":"g05-ready"}`)
	if w.Code != 200 {
		t.Fatalf("ready send must succeed: %d %s", w.Code, w.Body.String())
	}
	var j map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &j); e != nil {
		t.Fatalf("send response is not JSON: %v", e)
	}
	for _, k := range []string{"session", "taskID", "requestID", "turn"} {
		if j[k] == nil {
			t.Fatalf("send contract missing %q: %s", k, w.Body.String())
		}
	}
	if j["state"] == "failed" || j["state"] == "unknown" {
		t.Fatalf("ready send settled on %v", j["state"])
	}
	// Exactly one create and one prompt: no retry, no duplicate submission.
	if n := atomic.LoadInt32(&f.creates); n != 1 {
		t.Fatalf("expected 1 upstream create, got %d", n)
	}
	if n := atomic.LoadInt32(&f.prompts); n != 1 {
		t.Fatalf("expected 1 upstream prompt, got %d", n)
	}
	// The turn must reach the real outcome through the messages endpoint, and
	// the journal must hold the same terminal outcome — not a placeholder.
	msgs := httptest.NewRecorder()
	h.ServeHTTP(msgs, httptest.NewRequest("GET", "http://localhost/pocket/messages?session="+j["session"].(string), nil))
	if msgs.Code != 200 {
		t.Fatalf("messages %d %s", msgs.Code, msgs.Body.String())
	}
	if !strings.Contains(msgs.Body.String(), `"outcome":"succeeded"`) {
		t.Fatalf("turn did not settle as succeeded: %s", msgs.Body.String())
	}
	raw, err := os.ReadFile(journal)
	if err != nil {
		t.Fatalf("journal unreadable: %v", err)
	}
	var stored struct {
		Requests map[string]struct {
			State   string `json:"state"`
			Outcome string `json:"outcome"`
		} `json:"requests"`
	}
	if e := json.Unmarshal(raw, &stored); e != nil {
		t.Fatalf("journal is not JSON: %v", e)
	}
	req, ok := stored.Requests["g05-ready"]
	if !ok {
		t.Fatalf("journal has no entry for the request: %s", string(raw))
	}
	if req.State != TaskSucceeded {
		t.Fatalf("journal state %q, want %q", req.State, TaskSucceeded)
	}
	if req.Outcome != "succeeded" {
		t.Fatalf("journal outcome %q", req.Outcome)
	}
}
