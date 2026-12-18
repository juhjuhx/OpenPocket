package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// Gate A3 Closure — permission bridge contract. RED first.

func TestPermissionListAndReplyAreForwarded(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var replyBody map[string]any
	var replyPath string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/session/ses_test/permission" && r.Method == "GET":
			w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a3.txt"]}]}`))
		case r.URL.Path == "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test/message":
			w.Write([]byte(`{"data":[]}`))
		case strings.HasPrefix(r.URL.Path, "/api/session/ses_test/permission/") && strings.HasSuffix(r.URL.Path, "/reply"):
			replyPath = r.URL.Path
			json.NewDecoder(r.Body).Decode(&replyBody)
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	seedOwnedSession(t, journal, "ses_test", "/repo/.gate-a1/workspace")
	h := testHandler(t, a3Runtime(up, journal))
	r := httptest.NewRequest("GET", "http://localhost/pocket/permissions?session=ses_test", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "perm-1") {
		t.Fatalf("list %d %s", w.Code, w.Body.String())
	}
	post := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost/pocket/permission/reply", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, r)
		return resp
	}
	if w = post(`{"session":"ses_test","requestID":"perm-1","decision":"maybe"}`); w.Code != 400 {
		t.Fatalf("invalid decision accepted: %d", w.Code)
	}
	if w = post(`{"session":"ses_test","requestID":"perm-1","decision":"deny","message":"no"}`); w.Code != 200 {
		t.Fatalf("reply %d %s", w.Code, w.Body.String())
	}
	if replyPath != "/api/session/ses_test/permission/perm-1/reply" || replyBody["decision"] != "reject" {
		t.Fatalf("wrong forward: %s %v", replyPath, replyBody)
	}
}
