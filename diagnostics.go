package main

// diagnostics.go — R33.8 P0-09/P0-10: structured, redacted diagnostic bundle.
// No secret, credential, full prompt, conversation body or user absolute path
// ever enters the export. All content is derived from local observed state.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// redactDetail removes secret-bearing tokens from a safe diagnostic string.
// It keeps the surrounding operational context (stage, HTTP status) so a
// failure can still be located without exposing credentials.
var (
	reAuthHeader = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*)(bearer|basic)\s+[a-z0-9._~+/=:-]+`)
	reKVSecret   = regexp.MustCompile(`(?i)\b(api[_-]?key|token|password|secret)\s*[:=]\s*["']?[a-z0-9._~+/=-]{6,}["']?`)
)

func redactDetail(s string) string {
	out := reAuthHeader.ReplaceAllString(s, "${1}<redacted>")
	out = reKVSecret.ReplaceAllString(out, "${1}=<redacted>")
	return out
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// diagEvent is one structured line. Every field is safe-by-construction:
// IDs and error codes only; no free-form prompt or conversation text.
type diagEvent struct {
	Timestamp        string `json:"timestamp"`
	MonotonicElapsed int64  `json:"monotonicElapsed"`
	Component        string `json:"component"`
	Level            string `json:"level"`
	Event            string `json:"event"`
	RequestID        string `json:"requestID,omitempty"`
	TaskID           string `json:"taskID,omitempty"`
	SessionID        string `json:"sessionID,omitempty"`
	Stage            string `json:"stage,omitempty"`
	HTTPStatus       int    `json:"httpStatus,omitempty"`
	ErrorCode        string `json:"errorCode,omitempty"`
	DurationMs       int64  `json:"durationMs,omitempty"`
	SafeDetail       string `json:"safeDetail,omitempty"`
}

var diagStart = time.Now()

// buildRequestTrace turns journal requests into an identity-only trace.
// The request's free-form Error text is redacted and mapped to an error code;
// no prompt, payload hash, or credential can reach the export.
func buildRequestTrace(store *JournalStore) []diagEvent {
	out := []diagEvent{}
	if store == nil || store.Broken() != nil {
		return out
	}
	snap := store.snapshot()
	ids := make([]string, 0, len(snap.Requests))
	for id := range snap.Requests {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		r := snap.Requests[id]
		if r == nil {
			continue
		}
		ev := diagEvent{
			Timestamp:        r.UpdatedAt,
			MonotonicElapsed: time.Since(diagStart).Milliseconds(),
			Component:        "router",
			Level:            "info",
			Event:            "request_state",
			RequestID:        r.RequestID,
			TaskID:           r.TaskID,
			SessionID:        r.SessionID,
			Stage:            r.State,
			ErrorCode:        diagErrorCode(r.Error),
			DurationMs:       0,
			SafeDetail:       "",
		}
		if r.Error != "" {
			ev.Level = "error"
			ev.SafeDetail = redactDetail(summaryOnly(r.Error))
		}
		out = append(out, ev)
	}
	return out
}

// diagErrorCode reduces an error string to a stable, non-secret code.
func diagErrorCode(errText string) string {
	if errText == "" {
		return ""
	}
	for _, c := range []struct{ needle, code string }{
		{"LocationNotFound", "location_not_found"},
		{"Location not found", "location_not_found"},
		{"404", "runtime_http_404"},
		{"401", "runtime_http_401"},
		{"403", "runtime_http_403"},
		{"502", "bridge_http_502"},
		{"503", "bridge_http_503"},
		{"timeout", "timeout"},
		{"unavailable", "unavailable"},
	} {
		if strings.Contains(errText, c.needle) {
			return c.code
		}
	}
	return "error"
}

// summaryOnly truncates to a bounded first clause, keeping logs small.
func summaryOnly(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\n\r"); i > 0 {
		s = s[:i]
	}
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return s
}

func jsonlAny(lines any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(true)
	switch v := lines.(type) {
	case []diagEvent:
		for _, ev := range v {
			_ = enc.Encode(ev)
		}
	case []RequestEvent:
		for _, ev := range v {
			_ = enc.Encode(ev)
		}
	}
	return b.Bytes()
}

func jsonl(lines []diagEvent) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(true)
	for _, ev := range lines {
		_ = enc.Encode(ev)
	}
	return b.Bytes()
}

// probeDNS attempts a loopback DNS lookup for the given host; result is
// safe-by-construction (only host + lookup status, no user data).
func probeDNS(host string) string {
	if host == "" {
		return "unknown"
	}
	_, e := net.LookupHost(host)
	if e != nil {
		return "lookup_failed"
	}
	return "lookup_ok"
}

// buildDiagnosticBundle assembles only safe, locally observed content.
// rt is reserved for future build-identity extension; never place its Auth,
// Base credentials, APILocation or any secret into the bundle.
func buildDiagnosticBundle(rt *Runtime, health map[string]any, store *JournalStore) map[string]any {
	// RG339-03/I11: the trace is the REAL production event chain, not a
	// reconstruction of the journal's last state.
	trace := RequestEventJSON()
	healthJSON, _ := json.MarshalIndent(health, "", "  ")
	digest, buildVersion := observedBinaryIdentity()
	if digest == "" {
		digest = "not_measured"
	}
	if buildVersion == "" {
		buildVersion = "not_measured"
	}
	identity := map[string]any{
		"product":                "OpenPocket Lite",
		"component":              "OpenPocket Go Bridge",
		"diagnosticVer":          "r34-1",
		"generatedAt":            time.Now().UTC().Format(time.RFC3339Nano),
		"runtime":                "OpenCode 2.4.2 (pinned)",
		"runningBinarySHA256":    digest,
		"runningBinaryBuildInfo": buildVersion,
		"identityNote":           "digest is of the running executable, not a packaging lock",
	}
	identityJSON, _ := json.MarshalIndent(identity, "", "  ")
	res := map[string]any{
		"capturedAt": time.Now().UTC().Format(time.RFC3339Nano),
		"scope":      "bridge-local-observed",
		"note":       "Only bridge-visible process/health facts; device-level RSS/PSS/FD not measured here.",
	}
	resJSON, _ := json.MarshalIndent(res, "", "  ")
	readme := "OpenPocket diagnostics export\n" +
		"Generated locally; no secrets, credentials, prompts or conversation content are included.\n" +
		"request-trace.jsonl carries identity + error codes only.\n" +
		"runtime-health.json is a point-in-time observation, not a turn-readiness guarantee.\n"
	files := map[string]any{
		"request-trace.jsonl":    jsonlAny(trace),
		"runtime-health.json":    healthJSON,
		"build-identity.json":    identityJSON,
		"resource-snapshot.json": resJSON,
		"README-DIAGNOSTICS.txt": []byte(readme),
	}

	// R17 FINAL FIX diagnostics: add event counts + journal state snapshot
	eventCounts := map[string]int{}
	if store != nil && store.Broken() == nil {
		snap := store.snapshot()
		for id := range snap.Requests {
			r := snap.Requests[id]
			if r == nil {
				continue
			}
			eventCounts[r.State]++
		}
	}
	eventCountsJSON, _ := json.MarshalIndent(eventCounts, "", "  ")
	files["event-counts.json"] = eventCountsJSON

	// DNS probe for the runtime base host (loopback host extracted from rt.Base)
	if rt != nil && rt.Base != "" {
		host := rt.Base
		if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
			if u, e := url.Parse(host); e == nil {
				host = u.Hostname()
			}
		}
		dns := map[string]string{"host": host, "lookup": probeDNS(host)}
		dnsJSON, _ := json.MarshalIndent(dns, "", "  ")
		files["dns-result.json"] = dnsJSON
	}

	// Deterministic SHA256SUMS over all other files.
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var sums bytes.Buffer
	for _, n := range names {
		var payload []byte
		switch v := files[n].(type) {
		case []byte:
			payload = v
		case string:
			payload = []byte(v)
		default:
			payload, _ = json.Marshal(v)
		}
		fmt.Fprintf(&sums, "%s  %s\n", sha256Hex(payload), n)
	}
	files["SHA256SUMS"] = sums.Bytes()

	return files
}

// writeDiagnosticZip streams a bounded ZIP and returns its SHA256.
func writeDiagnosticZip(w io.Writer, files map[string]any) (string, error) {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var tee bytes.Buffer
	zw := zip.NewWriter(io.MultiWriter(w, &tee))
	for _, n := range names {
		var payload []byte
		switch v := files[n].(type) {
		case []byte:
			payload = v
		case string:
			payload = []byte(v)
		default:
			payload, _ = json.Marshal(v)
		}
		fh := &zip.FileHeader{Name: n, Method: zip.Deflate}
		fh.SetModTime(time.Unix(0, 0).UTC())
		fw, e := zw.CreateHeader(fh)
		if e != nil {
			return "", e
		}
		if _, e = fw.Write(payload); e != nil {
			return "", e
		}
	}
	if e := zw.Close(); e != nil {
		return "", e
	}
	return sha256Hex(tee.Bytes()), nil
}

// exportDiagnosticsZip writes a bounded diagnostic zip to an app-private path.
// The Android host is responsible for SAF sharing the resulting file to a
// user-chosen destination; this function never exposes an absolute path to UI.
func exportDiagnosticsZip(path string, health map[string]any, store *JournalStore) (string, error) {
	files := buildDiagnosticBundle(nil, health, store)
	tmp := path + ".tmp"
	f, e := os.Create(tmp)
	if e != nil {
		return "", e
	}
	sha, e := writeDiagnosticZip(f, files)
	f.Close()
	if e != nil {
		_ = os.Remove(tmp)
		return "", e
	}
	if st, e := os.Stat(tmp); e == nil && st.Size() > 32<<20 {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("diagnostic zip exceeds 32 MiB budget")
	}
	if e := os.Rename(tmp, path); e != nil {
		_ = os.Remove(tmp)
		return "", e
	}
	return sha, nil
}
