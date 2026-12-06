package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// This test builds a real handler with the production routing registration;
// only the upstream Magpie process is replaced by an httptest server (the
// adapter contract itself was already tested against a real gateway).
func TestGatewayHTTPRoutes(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/hello":
			w.Write([]byte(`{"name":"magpie","version":"0.1.5791"}`))
		case "/v1/models":
			w.Write([]byte(`{"data":[{"id":"group/never-stuck","kind":"chat","owned_by":"nvidia"},{"id":"auto/free","kind":"chat","owned_by":"openrouter"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()

	t.Setenv(GatewayKeyEnv, "magpie-openpocket")
	gatewayMu.Lock()
	gatewayProfiles = map[string]*GatewayProfile{}
	gatewayMu.Unlock()
	if _, err := AddGatewayProfile("local", "Local", up.URL, "magpie-openpocket"); err != nil {
		t.Fatal(err)
	}

	h := newHandler(nil)

	// GET /pocket/gateways
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/gateways", nil))
	if w.Code != 200 {
		t.Fatalf("gateways %d %s", w.Code, w.Body.String())
	}
	var gw map[string]any
	json.Unmarshal(w.Body.Bytes(), &gw)
	if gw["keyPresent"] != true {
		t.Fatalf("keyPresent must be true: %v", gw)
	}

	// GET catalog
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:8787/pocket/gateways/local/catalog", nil))
	if w.Code != 200 {
		t.Fatalf("catalog %d %s", w.Code, w.Body.String())
	}
	var cat map[string]any
	json.Unmarshal(w.Body.Bytes(), &cat)
	if cat["state"] != "available" || cat["count"] != float64(2) {
		t.Fatalf("catalog response wrong: %v", cat)
	}
	groups, _ := cat["groups"].([]any)
	if len(groups) != 1 {
		t.Fatalf("expected one group, got %v", groups)
	}
}

func TestGatewayCatalogFourStates(t *testing.T) {
	if got := GatewayCatalogState(nil, 5); got != "success" {
		t.Fatalf("success state: %q", got)
	}
	if got := GatewayCatalogState(nil, 0); got != "empty" {
		t.Fatalf("empty state: %q", got)
	}
	if got := GatewayCatalogState(errNoGateway, 0); got != "error" {
		t.Fatalf("error state: %q", got)
	}
}

func TestGatewayKeyNameOrDefault(t *testing.T) {
	if got := GatewayKeyNameOrDefault(""); got != "magpie-openpocket" {
		t.Fatalf("default: %q", got)
	}
	if got := GatewayKeyNameOrDefault("foo"); got != "magpie-foo" {
		t.Fatalf("named: %q", got)
	}
	if got := GatewayKeyNameOrDefault("magpie-bar"); got != "magpie-bar" {
		t.Fatalf("already named: %q", got)
	}
}

func TestGatewayProfileRejectsSecretInJSON(t *testing.T) {
	w := httptest.NewRecorder()
	body := strings.NewReader(`{"id":"x","label":"X","baseURL":"http://127.0.0.1:3425","key":"sk-leak"}`)
	h := newHandler(nil)
	r := httptest.NewRequest("POST", "http://127.0.0.1:8787/pocket/gateways", body)
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("unknown secret field must be rejected: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "sk-leak") {
		t.Fatal("secret leaked in error response")
	}
	_ = time.Second
}
