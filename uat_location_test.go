package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R33.8 UAT root cause. OpenCode 2.4.2 registers a session project under the
// EXACT path string supplied at creation and rejects /prompt when that string
// is not the form OpenCode itself was configured with. On Android
// /data/user/0/... (Java's form) and /data/data/... (Go EvalSymlinks form) are
// the same inode, but only the first works on /prompt. This fixture reproduces
// that contract with a symlink alias on the host.
type uatLocationFixture struct {
	registered      string
	createdLocation string
}

func (f *uatLocationFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/model":
		w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"tools":true,"search":false}}]}`))
	case r.Method == "POST" && r.URL.Path == "/api/session":
		var in struct {
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.createdLocation = in.Location.Directory
		w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"` + in.Location.Directory + `"}}}`))
	case r.Method == "POST" && r.URL.Path == "/api/session/ses_test/prompt":
		if f.createdLocation != f.registered {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"_tag":"LocationNotFoundError"}`))
			return
		}
		w.Write([]byte(`{"data":{"id":"msg_a3_uat","sessionID":"ses_test","type":"user","delivery":"steer"}}`))
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/session/"):
		w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"` + f.createdLocation + `"}}}`))
	default:
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}
}

func TestUATWorkspaceLocationSentToOpenCode(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	alias := filepath.Join(repo, "alias")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	canonical, err := resolveWorkspace(repo, alias)
	if err != nil || canonical == alias {
		t.Fatalf("resolveWorkspace alias: canonical=%q alias=%q err %v", canonical, alias, err)
	}
	fix := &uatLocationFixture{registered: alias}
	srv := httptest.NewServer(fix)
	defer srv.Close()
	rt := Runtime{
		Base:        srv.URL,
		Agent:       "plan",
		Location:    canonical,
		APILocation: alias,
		Client:      srv.Client(),
	}
	model := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active"}
	id, err := rt.create(context.Background(), model)
	if err != nil || id != "ses_test" {
		t.Fatalf("create: id=%q err=%v", id, err)
	}
	if fix.createdLocation != alias {
		t.Fatalf("OpenCode received location %q, want operator-supplied %q", fix.createdLocation, alias)
	}
	ad, err := rt.promptWithID(context.Background(), id, "uat probe", "msg_a3_uat")
	if err != nil {
		t.Fatalf("prompt rejected by OpenCode location contract: %v", err)
	}
	if ad.ID != "msg_a3_uat" || ad.Delivery != "steer" {
		t.Fatalf("unexpected admission: %+v", ad)
	}
	// Canonical containment comparison must still accept the alias echo.
	if err := rt.verifySessionLocation(context.Background(), id); err != nil {
		t.Fatalf("verifySessionLocation: %v", err)
	}
}

func TestUATLegacyCanonicalOnlyFailsLocationContract(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	alias := filepath.Join(repo, "alias")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	fix := &uatLocationFixture{registered: alias}
	srv := httptest.NewServer(fix)
	defer srv.Close()
	// Pre-fix behaviour: only the canonical Location is carried.
	rt := Runtime{Base: srv.URL, Agent: "plan", Location: real, Client: srv.Client()}
	if _, err := rt.create(context.Background(), Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active"}); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.promptWithID(context.Background(), "ses_test", "uat probe", "msg_a3_uat"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected LocationNotFoundError 404, got %v", err)
	}
}
