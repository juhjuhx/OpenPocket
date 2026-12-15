package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// validatePublicAgentProjection only reads the public projection. The private
// raw capture is intentionally absent from a fresh checkout.
func validatePublicAgentProjection(data []byte) error {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	for k := range doc {
		switch k {
		case "schema", "note", "agents":
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			return fmt.Errorf("unexpected projection envelope field %q", k)
		}
	}
	var schema string
	if err := json.Unmarshal(doc["schema"], &schema); err != nil || schema != "openpocket-agent-projection-v1" {
		return fmt.Errorf("unexpected projection schema")
	}
	var agents []map[string]json.RawMessage
	if err := json.Unmarshal(doc["agents"], &agents); err != nil || len(agents) == 0 {
		return fmt.Errorf("no valid public agents")
	}
	seen := map[string]bool{}
	for i, a := range agents {
		if len(a) != 4 {
			return fmt.Errorf("agent %d: expected exactly 4 identity fields", i)
		}
		for k := range a {
			switch k {
			case "id", "name", "mode", "hidden":
			default:
				return fmt.Errorf("agent %d: unexpected field %q", i, k)
			}
		}
		var id, name, mode string
		for _, field := range []struct {
			k   string
			dst *string
		}{{"id", &id}, {"name", &name}, {"mode", &mode}} {
			if err := json.Unmarshal(a[field.k], field.dst); err != nil || strings.TrimSpace(*field.dst) == "" {
				return fmt.Errorf("agent %d: invalid %s", i, field.k)
			}
		}
		if seen[id] {
			return fmt.Errorf("duplicate agent identity")
		}
		seen[id] = true
		if mode != "primary" && mode != "subagent" {
			return fmt.Errorf("invalid agent mode")
		}
		if string(a["hidden"]) != "true" && string(a["hidden"]) != "false" {
			return fmt.Errorf("invalid hidden type")
		}
	}
	return nil
}

func TestR34EvidenceRedaction(t *testing.T) {
	dir := filepath.Join("docs", "evidence", "r34", "v19-e2e")
	b, err := os.ReadFile(filepath.Join(dir, "agents.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validatePublicAgentProjection(b); err != nil {
		t.Fatal(err)
	}
	// Retain the original public JSON credential-marker regression.
	// Never traverse private/ or require local raw captures in CI.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if !e.Type().IsRegular() {
			t.Fatalf("non-regular public evidence: %s", e.Name())
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid(data) {
			t.Fatalf("invalid JSON: %s", e.Name())
		}
		low := strings.ToLower(string(data))
		for _, marker := range []string{"bearer ", `"authorization"`, `"apikey"`, `"password"`} {
			if strings.Contains(low, marker) {
				t.Fatalf("%s contains sensitive marker %q", e.Name(), marker)
			}
		}
	}
}

func TestR34EvidenceProjectionRejectsLeaks(t *testing.T) {
	base := `{"schema":"openpocket-agent-projection-v1","agents":[{"id":"pocket-chat","name":"Chat","mode":"primary","hidden":false}]}`
	if err := validatePublicAgentProjection([]byte(base)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, data string }{
		{"unknown field", strings.Replace(base, `"hidden":false`, `"hidden":false,"permissions":[]`, 1)},
		{"unrecognized envelope", strings.Replace(base, `"agents":`, `"raw":{},"agents":`, 1)},
		{"wrong hidden type", strings.Replace(base, `"hidden":false`, `"hidden":"false"`, 1)},
		{"missing identity", strings.Replace(base, `"id":"pocket-chat",`, ``, 1)},
		{"empty identity", strings.Replace(base, `"id":"pocket-chat"`, `"id":""`, 1)},
		{"nested content", strings.Replace(base, `"name":"Chat"`, `"name":{"content":"private"}`, 1)},
		{"duplicate identity", strings.Replace(base, `}]`, `},{"id":"pocket-chat","name":"Chat","mode":"primary","hidden":false}]`, 1)},
		{"empty agents", `{"schema":"openpocket-agent-projection-v1","agents":[]}`},
		{"wrong mode", strings.Replace(base, `"mode":"primary"`, `"mode":"unknown"`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validatePublicAgentProjection([]byte(tc.data)); err == nil {
				t.Fatal("unsafe projection accepted")
			}
		})
	}
}
