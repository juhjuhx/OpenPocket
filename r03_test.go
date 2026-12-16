package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
)

// OPENPOCKET-R03-B0-DEVICE — independent distinct permission-ID reproduction. RED first.

func r03Fixture(t *testing.T, journal string, pending map[string]bool, listFail *int32) http.Handler {
	var admID string
	var permGets int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case r.URL.Path == "/api/session":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case r.URL.Path == "/api/session/ses_test":
			w.Write([]byte(`{"data":{"id":"ses_test","location":{"directory":"/repo/.gate-a1/workspace"}}}`))
		case strings.HasSuffix(r.URL.Path, "/message"):
			items := `{"id":"msg_idle","type":"idle","outcome":"succeeded"}`
			if admID != "" {
				items += `,{"id":"` + admID + `","type":"user"}`
			}
			w.Write([]byte(`{"cursor":{"next":"","previous":""},"data":[` + items + `]}`))
		case strings.HasSuffix(r.URL.Path, "/prompt"):
			admID = testPromptID(r)
			writeTestAdmission(w, r, "msg_adm")
		case r.URL.Path == "/api/session/ses_test/permission":
			atomic.AddInt32(&permGets, 1)
			if atomic.LoadInt32(listFail) == 1 && atomic.LoadInt32(&permGets) > 1 {
				w.WriteHeader(500)
				return
			}
			ids := []string{}
			for id := range pending {
				if pending[id] {
					ids = append(ids, id)
				}
			}
			sort.Strings(ids)
			items := []string{}
			for _, id := range ids {
				items = append(items, `{"id":"`+id+`","action":"write","resources":["a.txt"]}`)
			}
			w.Write([]byte(`{"data":[` + strings.Join(items, ",") + `]}`))
		case strings.HasSuffix(r.URL.Path, "/reply"):
			var in struct{ Decision string }
			json.NewDecoder(r.Body).Decode(&in)
			id := strings.Split(r.URL.Path, "/")[5]
			delete(pending, id)
			w.Write([]byte(`{}`))
		case r.URL.Path == "/api/agent":
			w.Write([]byte(`{"location":{"directory":"/repo/.gate-a1/workspace"},"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.NotFound(w, r)
		}
	}))
	return testHandler(t, a3Runtime(up, journal))
}

func r03Reply(h http.Handler, id string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"session": "ses_test", "requestID": id, "decision": "approve"})
	r := httptest.NewRequest("POST", "http://localhost/pocket/permission/reply", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestR03DistinctPermissionReplyMustNotPersistTerminalEarly(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	pending := map[string]bool{"perm-1": true, "perm-2": true}
	var listFail int32
	h := r03Fixture(t, journal, pending, &listFail)
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-r03"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	w := r03Reply(h, "perm-1")
	if w.Code != 200 {
		t.Fatalf("reply %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"state":"succeeded"`) || strings.Contains(w.Body.String(), `"state":"running"`) {
		t.Fatalf("terminal/running persisted while perm-2 pending: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("reply did not keep awaiting: %s", w.Body.String())
	}
	j, _ := openJournal(journal)
	if r := j.snapshot().Requests["req-1"]; r == nil || r.State != TaskAwaitingPermission || r.Terminal {
		t.Fatalf("journal state wrong: %+v", r)
	}
	// Repeated read while another permission is pending must stay awaiting.
	q := httptest.NewRecorder()
	h.ServeHTTP(q, httptest.NewRequest("GET", "http://localhost/pocket/messages?session=ses_test", nil))
	if !strings.Contains(q.Body.String(), `"state":"awaiting_permission"`) {
		t.Fatalf("messages regressed: %s", q.Body.String())
	}
	// Second distinct ID clears the last pending permission.
	w = r03Reply(h, "perm-2")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"succeeded"`) {
		t.Fatalf("final reply %d %s", w.Code, w.Body.String())
	}
}

func TestR03PermissionListFailureAfterReplyReportsUncertainty(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "journal.json")
	pending := map[string]bool{"perm-1": true}
	var listFail int32
	h := r03Fixture(t, journal, pending, &listFail)
	if w := a3Send(t, h, `{"text":"hi","clientRequestID":"req-1","taskID":"task-r03"}`); w.Code != 200 {
		t.Fatalf("send %d", w.Code)
	}
	// Fail the post-reply pending query only (not the pre-reply ownership query).
	atomic.StoreInt32(&listFail, 1)
	w := r03Reply(h, "perm-1")
	if w.Code != 502 || !strings.Contains(w.Body.String(), "permission list failed") {
		t.Fatalf("list failure not reported: %d %s", w.Code, w.Body.String())
	}
	j, _ := openJournal(journal)
	if r := j.snapshot().Requests["req-1"]; r == nil || isTerminalState(r.State) || r.Terminal {
		t.Fatalf("journal claimed terminal despite uncertainty: %+v", r)
	}
}
