package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGatewayProfileRejectsPublicHTTP(t *testing.T) {
	if err := ValidateGatewayBase("http://example.com:3425"); err == nil {
		t.Fatal("public http gateway must be rejected")
	}
	if err := ValidateGatewayBase("http://127.0.0.1:3425"); err != nil {
		t.Fatalf("loopback gateway should be accepted: %v", err)
	}
	if err := ValidateGatewayBase("ftp://127.0.0.1:3425"); err == nil {
		t.Fatal("non-http(s) gateway must be rejected")
	}
}

func TestGatewayProfileSecretNeverInJSON(t *testing.T) {
	dir := t.TempDir()
	_, err := AddGatewayProfile("local", "Local", "http://127.0.0.1:3425", "magpie-openpocket")
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveGatewayProfiles(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(gatewayProfilesPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	var raw []map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(raw))
	}
	for _, k := range []string{"key", "secret", "auth"} {
		if _, ok := raw[0][k]; ok {
			t.Fatalf("secret field %q persisted to workspace JSON", k)
		}
	}
	if !strings.Contains(string(data), "magpie-openpocket") {
		t.Fatal("keyName metadata missing")
	}
}

func TestGatewayProfileLegacySecretScrubbed(t *testing.T) {
	dir := t.TempDir()
	ga := filepath.Join(dir, ".gate-a1")
	if err := os.MkdirAll(ga, 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := `[{"id":"local","label":"Local","baseURL":"http://127.0.0.1:3425","key":"sk-legacy","secret":"s","auth":"a","keyName":"magpie-openpocket"}]`
	if err := os.WriteFile(gatewayProfilesPath(dir), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadGatewayProfiles(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(gatewayProfilesPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"sk-legacy", `"secret"`, `"auth"`, `"key"`} {
		if strings.Contains(string(data), needle) {
			t.Fatalf("legacy secret %q survived scrub: %s", needle, string(data))
		}
	}
	if err := LoadGatewayProfiles(dir); err != nil {
		t.Fatalf("reload after scrub must be idempotent: %v", err)
	}
}

func TestGatewayKeyRequiresEnv(t *testing.T) {
	old, had := os.LookupEnv(GatewayKeyEnv)
	defer func() {
		if had { os.Setenv(GatewayKeyEnv, old) } else { os.Unsetenv(GatewayKeyEnv) }
	}()
	os.Unsetenv(GatewayKeyEnv)
	if _, err := GatewayKey(); err == nil {
		t.Fatal("missing gateway key must fail closed")
	}
	os.Setenv(GatewayKeyEnv, "magpie-openpocket")
	if k, err := GatewayKey(); err != nil || k != "magpie-openpocket" {
		t.Fatalf("gateway key env: k=%q err=%v", k, err)
	}
}
