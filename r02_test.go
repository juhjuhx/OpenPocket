package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// OPENPOCKET-R02-P0 — reviewer reproduction and permission lifecycle. RED first.

func r02PermissionFixture(t *testing.T, journal string, pending *int32) http.Handler {
	var admID string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case r.URL.Path == "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case strings.HasSuffix(r.URL.Path, "/message"):
			items := `{"id":"msg_reply","type":"assistant","text":"partial"}`
			if atomic.LoadInt32(pending) == 0 {
				items = `{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"msg_reply","type":"assistant","text":"done"}`
			}
			if admID != "" {
				items += `,{"id":"` + admID + `","type":"user"}`
			}
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[` + items + `]}`))
		case strings.HasSuffix(r.URL.Path, "/prompt"):
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case r.URL.Path == "/api/session/ses_test/permission":
			if atomic.LoadInt32(pending) > 0 {
				w.Write([]byte(`{"data":[{"id":"perm-1","action":"write","resources":["a.txt"]}]}`))
			} else {
				w.Write([]byte(`{"data":[]}`))
			}
		case strings.HasSuffix(r.URL.Path, "/reply"):
			atomic.AddInt32(pending, -1)
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	return testHandler(t, a3Runtime(up, journal))
}

func r02Post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://localhost"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestReviewerResumeKeepsPendingPermission(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var pending int32 = 1
	h := r02PermissionFixture(t, journal, &pending)
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-r02"}`); w.Code != 200 {
		t.Fatalf("send %d %s", w.Code, w.Body.String())
	}
	// Messages must expose the pending permission state.
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil))
	if !strings.Contains(w.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("messages %s", w.Body.String())
	}
	// Reviewer reproduction: resume must NOT turn awaiting into running.
	w = r02Post(h, "/pocket/resume", `{"session":"ses_test","requestID":"req-1"}`)
	if w.Code != 200 {
		t.Fatalf("resume %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("resume changed pending permission state: %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"state":"running"`) {
		t.Fatalf("resume returned running while permission pending: %s", w.Body.String())
	}
}

func TestMultiplePermissionsStayAwaitingUntilAllResolved(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	var pending int32 = 2
	h := r02PermissionFixture(t, journal, &pending)
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-r02"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	w := r02Post(h, "/pocket/permission/reply", `{"session":"ses_test","requestID":"perm-1","decision":"approve"}`)
	if w.Code != 200 {
		t.Fatalf("reply-1 %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"state":"running"`) || strings.Contains(w.Body.String(), `"state":"succeeded"`) {
		t.Fatalf("premature terminal after first approval: %s", w.Body.String())
	}
	// Resume with one permission still pending.
	w = r02Post(h, "/pocket/resume", `{"session":"ses_test","requestID":"req-1"}`)
	if !strings.Contains(w.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("resume with remaining permission: %s", w.Body.String())
	}
	w = r02Post(h, "/pocket/permission/reply", `{"session":"ses_test","requestID":"perm-1","decision":"deny"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"succeeded"`) {
		t.Fatalf("final reply %d %s", w.Code, w.Body.String())
	}
}
