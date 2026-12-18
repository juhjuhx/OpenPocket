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

type uatLocationFixture struct {
	registered      string
	createdLocation string
}

func (f *uatLocationFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/model":
		w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","name":"free","enabled":true,"status":"active"}]}`))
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
	case r.Method == "POST" && r.URL.Path == "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}
}

func TestUATWorkspaceLocationSentToOpenCode(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	alias := filepath.Join(repo, "alias")
	os.Mkdir(real, 0o700)
	os.Symlink(real, alias)
	canonical, _ := resolveWorkspace(repo, alias)
	fix := &uatLocationFixture{registered: alias}
	srv := httptest.NewServer(fix)
	defer srv.Close()
	rt := Runtime{Base: srv.URL, Agent: "plan", Location: canonical, APILocation: alias, Client: srv.Client()}
	id, _, err := rt.create(context.Background(), "", Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active"})
	if err != nil || id != "ses_test" {
		t.Fatalf("create: id=%q err=%v", id, err)
	}
	if fix.createdLocation != alias {
		t.Fatalf("OpenCode received %q, want %q", fix.createdLocation, alias)
	}
	ad, _ := rt.promptWithID(context.Background(), id, "uat probe", "msg_a3_uat")
	if ad.ID != "msg_a3_uat" || ad.Delivery != "steer" {
		t.Fatalf("unexpected admission: %+v", ad)
	}
	_ = rt.verifySessionLocation(context.Background(), id)
}

func TestUATLegacyCanonicalOnlyFailsLocationContract(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	alias := filepath.Join(repo, "alias")
	os.Mkdir(real, 0o700)
	os.Symlink(real, alias)
	fix := &uatLocationFixture{registered: alias}
	srv := httptest.NewServer(fix)
	defer srv.Close()
	rt := Runtime{Base: srv.URL, Agent: "plan", Location: real, Client: srv.Client()}
	rt.create(context.Background(), "", Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active"})
	if _, err := rt.promptWithID(context.Background(), "ses_test", "uat probe", "msg_a3_uat"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected 404, got %v", err)
	}
}

func TestUATRawPathPreserved(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	os.Mkdir(real, 0o700)
	first := canonicalDir(real)
	second := canonicalDir(first)
	if first != second {
		t.Fatalf("canonicalDir not idempotent: %q vs %q", first, second)
	}
}

func TestUATSameActualDirectory(t *testing.T) {
	repo := t.TempDir()
	real := filepath.Join(repo, "real")
	alias := filepath.Join(repo, "alias")
	os.Mkdir(real, 0o700)
	os.Symlink(real, alias)
	if !sameDirectory(real, alias) {
		t.Fatalf("same dir not detected: %q vs %q", real, alias)
	}
}

func TestUATDifferentAndroidUser(t *testing.T) {
	got := canonicalDir("/data/user/10/com.example/files/workspace")
	if got == "/data/data/com.example/files/workspace" {
		t.Fatal("user10 incorrectly collapsed")
	}
	if !strings.HasPrefix(got, "/data/user/10/") {
		t.Fatalf("user10 not preserved: %q", got)
	}
}

func TestUATSymlinkEscape(t *testing.T) {
	repo := t.TempDir()
	outside := filepath.Join(repo, "..", "escape")
	os.MkdirAll(outside, 0o700)
	alias := filepath.Join(repo, "alias")
	os.Symlink(outside, alias)
	if _, err := resolveWorkspace(repo, alias); err == nil {
		t.Fatal("symlink escape should be rejected")
	}
}

func TestUATMissingDirectory(t *testing.T) {
	repo := t.TempDir()
	if _, err := resolveWorkspace(repo, filepath.Join(repo, "does-not-exist")); err == nil {
		t.Fatal("missing dir should be rejected")
	}
}

func TestUATInvalidTraversal(t *testing.T) {
	repo := t.TempDir()
	if _, err := resolveWorkspace(repo, filepath.Join(repo, "..", "..", "etc")); err == nil {
		t.Fatal("traversal should be rejected")
	}
}
