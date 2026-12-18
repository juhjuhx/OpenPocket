package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R33.8 P0-09/P0-10: diagnostics must NEVER leak secrets, prompts, or full
// environment. RED first: these functions/types do not exist yet.

func TestDiagRedactSecrets(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		forbid []string
		keep   string
	}{
		{"bearer", "GET /api/model failed Authorization: Bearer abc123SECRETtoken", []string{"abc123SECRETtoken", "Bearer abc"}, "GET /api/model failed"},
		{"basic", "auth Authorization: Basic pocket:s3cr3tValue", []string{"s3cr3tValue", "Basic pocket"}, "auth"},
		{"apikey", "request api_key=sk-1234567890abcdef failed", []string{"sk-1234567890abcdef"}, "request"},
		{"token", "token=eyJhbGciOiJIUzI1NiJ9.payload rejected", []string{"eyJhbGciOiJIUzI1NiJ9"}, "rejected"},
		{"password", "password=hunter2 from config", []string{"hunter2"}, "from config"},
		{"benign", "runtime HTTP 404; no automatic retry", nil, "runtime HTTP 404"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := redactDetail(c.in)
			for _, f := range c.forbid {
				if strings.Contains(got, f) {
					t.Fatalf("secret %q leaked in %q", f, got)
				}
			}
			if c.keep != "" && !strings.Contains(got, c.keep) {
				t.Fatalf("benign text %q lost in %q", c.keep, got)
			}
		})
	}
}

func TestDiagTraceHasNoPromptText(t *testing.T) {
	dir := t.TempDir()
	s, e := openJournal(filepath.Join(dir, "journal.json"))
	if e != nil || s == nil {
		t.Fatalf("openJournal: %v", e)
	}
	// Seed one request with a secret-looking error and a marker that must not leak.
	_ = s.update(func(j *Journal) error {
		j.Requests["req_diag"] = &Request{RequestID: "req_diag", TaskID: "task_diag", SessionID: "ses_diag", Turn: 1,
			State: TaskFailed, Error: "Authorization: Bearer SECRET_MUST_NOT_LEAK", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:01Z"}
		return nil
	})
	trace := buildRequestTrace(s)
	if len(trace) == 0 {
		t.Fatal("empty trace")
	}
	raw, _ := json.Marshal(trace)
	if strings.Contains(string(raw), "SECRET_MUST_NOT_LEAK") || strings.Contains(strings.ToLower(string(raw)), "bearer") {
		t.Fatalf("trace leaked secret: %s", raw)
	}
	// Must still carry identity fields for reconciliation.
	found := false
	for _, ev := range trace {
		if ev.RequestID == "req_diag" && ev.ErrorCode != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no request identity in trace: %s", raw)
	}
}

func TestDiagBundleFilesAndZipIntegrity(t *testing.T) {
	dir := t.TempDir()
	s, e := openJournal(filepath.Join(dir, "journal.json"))
	if e != nil {
		t.Fatal(e)
	}
	health := map[string]any{"live": true, "runtime_authenticated": true, "ready_for_submission": false}
	files := buildDiagnosticBundle(nil, health, s)
	for _, name := range []string{"request-trace.jsonl", "runtime-health.json", "build-identity.json", "resource-snapshot.json", "README-DIAGNOSTICS.txt", "SHA256SUMS"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("missing diagnostic file %q", name)
		}
	}
	// No user absolute paths or credentials anywhere in the bundle.
	for name, body := range files {
		var b []byte
		switch v := body.(type) {
		case []byte:
			b = v
		case string:
			b = []byte(v)
		default:
			b, _ = json.Marshal(v)
		}
		if strings.Contains(string(b), "/Users/") || strings.Contains(string(b), "POCKET_LOCAL_PASSWORD") || strings.Contains(string(b), "OPENCODE_SERVER_PASSWORD") {
			t.Fatalf("%s leaked path/credential", name)
		}
	}
	var buf bytes.Buffer
	sha, e := writeDiagnosticZip(&buf, files)
	if e != nil {
		t.Fatalf("writeDiagnosticZip: %v", e)
	}
	if len(sha) != 64 {
		t.Fatalf("bad zip sha %q", sha)
	}
	zr, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		t.Fatalf("open zip: %v", e)
	}
	got := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if f.CRC32 != crc32.ChecksumIEEE(b) {
			t.Fatalf("zip CRC32 mismatch for %s", f.Name)
		}
		got[f.Name] = b
	}
	if len(got) != len(files) {
		t.Fatalf("zip has %d files, want %d", len(got), len(files))
	}
	for name, want := range files {
		var wb []byte
		switch v := want.(type) {
		case []byte:
			wb = v
		case string:
			wb = []byte(v)
		default:
			wb, _ = json.Marshal(v)
		}
		if !bytes.Equal(got[name], wb) {
			t.Fatalf("zip content mismatch for %s", name)
		}
	}
	// SHA256SUMS entries must match actual bytes.
	sums := string(got["SHA256SUMS"])
	for name, body := range files {
		if name == "SHA256SUMS" {
			continue
		}
		var hb []byte
		switch v := body.(type) {
		case []byte:
			hb = v
		case string:
			hb = []byte(v)
		default:
			hb, _ = json.Marshal(v)
		}
		h := sha256Hex(hb)
		if !strings.Contains(sums, h+"  "+name) {
			t.Fatalf("SHA256SUMS missing %s=%s", name, h)
		}
	}
}

func TestDiagnosticsEndpointZip(t *testing.T) {
	dir := t.TempDir()
	if _, e := openJournal(filepath.Join(dir, "journal.json")); e != nil {
		t.Fatal(e)
	}
	h := newHandler(&Runtime{Repo: dir, Journal: filepath.Join(dir, "journal.json")})
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/diagnostics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostics HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("content-type %q", ct)
	}
	sha := rec.Header().Get("X-Diagnostic-SHA256")
	if len(sha) != 64 || sha != sha256Hex(rec.Body.Bytes()) {
		t.Fatalf("zip sha mismatch: hdr=%s computed=%s", sha, sha256Hex(rec.Body.Bytes()))
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "OpenPocket-Diagnostics-") {
		t.Fatalf("disposition %q", rec.Header().Get("Content-Disposition"))
	}
	// Preserve a real handler-produced bundle as delivery evidence.
	evDir := filepath.Join("dist", "lite-r33.8")
	if e := os.MkdirAll(evDir, 0o755); e == nil {
		name := filepath.Join(evDir, "emulator-diagnostics.zip")
		if e := os.WriteFile(name, rec.Body.Bytes(), 0o644); e != nil {
			t.Logf("evidence write skipped: %v", e)
		} else {
			t.Logf("evidence: %s sha256=%s bytes=%d", name, sha, rec.Body.Len())
		}
	}
}

// RG339-03/I11: the exported bundle must carry the REAL event chain, not a
// journal reconstruction. A real /pocket/send is executed first, then the
// diagnostics ZIP is inspected for those stages.
func TestDiagnosticsContainsRealEventChain(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, ""))
	if w := a3Send(t, h, `{"text":"trace me","clientRequestID":"req_trace_1"}`); w.Code != 200 {
		t.Fatalf("send %d: %s", w.Code, w.Body.String())
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/diagnostics", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("diagnostics %d: %s", rec.Code, rec.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	var trace string
	for _, zf := range zr.File {
		if zf.Name == "request-trace.jsonl" {
			rc, _ := zf.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			trace = string(b)
		}
	}
	if trace == "" {
		t.Fatal("request-trace.jsonl missing or empty — diagnostics did not consume the real event chain")
	}
	for _, want := range []string{"BRIDGE_RECEIVED", "ROUTER_ACCEPTED", "RUNTIME_ADMISSION", "req_trace_1"} {
		if !strings.Contains(trace, want) {
			t.Fatalf("trace missing %q; trace=%s", want, trace)
		}
	}
}
