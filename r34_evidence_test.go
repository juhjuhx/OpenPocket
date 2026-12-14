package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R34-EVIDENCE / RG-R34-04: published evidence carries only allowlisted agent
// identity fields. Raw upstream request/permission/instruction payloads stay
// private and are never copied into a public snapshot.
func TestR34EvidenceRedaction(t *testing.T) {
	p := filepath.Join("docs", "evidence", "r34", "v19-e2e", "agents.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	agents, ok := doc["agents"].([]any)
	if !ok || len(agents) == 0 {
		t.Fatal("no allowlisted agents in public evidence")
	}
	forbidden := []string{"request", "headers", "permissions", "system", "instruction", "path", "content", "authorization", "token"}
	for _, raw := range agents {
		m, ok := raw.(map[string]any)
		if !ok {
			t.Fatal("agent entry is not an object")
		}
		for k := range m {
			for _, f := range forbidden {
				if strings.EqualFold(k, f) {
					t.Fatalf("public agent leaked field %q", k)
				}
			}
		}
		if _, ok := m["id"]; !ok {
			t.Fatal("agent without id")
		}
	}
	// A private raw copy must exist for recoverability.
	if _, err := os.Stat(filepath.Join("docs", "evidence", "r34", "v19-e2e", "private", "agents.raw.json")); err != nil {
		t.Fatalf("raw private evidence missing: %v", err)
	}
	// No public evidence file may contain an actual credential or auth header.
	dir := filepath.Join("docs", "evidence", "r34", "v19-e2e")
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		low := strings.ToLower(string(data))
		for _, leak := range []string{"bearer ", "\"authorization\"", "\"apikey\"", "\"password\""} {
			if strings.Contains(low, leak) {
				t.Fatalf("%s contains sensitive field %q", e.Name(), leak)
			}
		}
	}
}
