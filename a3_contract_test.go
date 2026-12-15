package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// Gate A3 P0 — Reviewer 重現的必要欄位與 workspace 契約。先 RED。

func TestPromptAdmissionRequiresCompleteIdentity(t *testing.T) {
	for name, payload := range map[string]string{
		"missing sessionID": `{"data":{"id":"msg_1","delivery":"steer"}}`,
		"empty sessionID":   `{"data":{"id":"msg_1","sessionID":"","delivery":"steer"}}`,
		"wrong sessionID":   `{"data":{"id":"msg_1","sessionID":"ses_other","delivery":"steer"}}`,
		"missing delivery":  `{"data":{"id":"msg_1","sessionID":"ses_test"}}`,
		"empty delivery":    `{"data":{"id":"msg_1","sessionID":"ses_test","delivery":""}}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(payload))
			}))
			defer s.Close()
			rt := Runtime{Base: s.URL, Client: s.Client()}
			if a, err := rt.prompt(context.Background(), "ses_test", "hi"); err == nil {
				t.Fatalf("accepted incomplete admission: %+v", a)
			}
		})
	}
}

func TestCreateRejectsMismatchedRuntimeLocation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/outside/workspace"}}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace"}
	if id, _, err := rt.create(context.Background(), ""); err == nil {
		t.Fatalf("accepted wrong runtime location, id=%q", id)
	}
}

func TestCreateAcceptsMatchingRuntimeLocation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace"}
	if id, _, err := rt.create(context.Background(), ""); err != nil || id != "ses_test" {
		t.Fatalf("matching location rejected: id=%q err=%v", id, err)
	}
}

func TestSessionGetRejectsMismatchedRuntimeLocation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/outside/workspace"}}}`))
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace"}
	if err := rt.verifySessionLocation(context.Background(), "ses_test"); err == nil {
		t.Fatal("session.get accepted wrong runtime location")
	}
}

func TestRepoRootRequiresExplicitCanonicalEnv(t *testing.T) {
	t.Setenv("POCKET_REPO_ROOT", "")
	if _, err := resolveRepoRoot(); err == nil {
		t.Fatal("empty POCKET_REPO_ROOT accepted")
	}
	repo := t.TempDir()
	want, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("POCKET_REPO_ROOT", repo)
	got, err := resolveRepoRoot()
	if err != nil || got != want {
		t.Fatalf("valid repo root rejected: %q want %q err %v", got, want, err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POCKET_REPO_ROOT", link)
	got, err = resolveRepoRoot()
	if err != nil || got != want {
		t.Fatalf("repo root not canonicalized: %q want %q err %v", got, want, err)
	}
}
