package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Seed an existing admitted request to isolate stop/recovery from router changes.
func TestR34StopContract(t *testing.T) {
	for _, tc := range []struct {
		name     string
		initial  string
		terminal bool
		ack      string
		check    string
	}{
		{"pending_after_stop", "running", false, `{"interrupted":true}`, "pending"},
		{"false_ack_not_terminal", "running", false, `{"interrupted":false}`, "pending"},
		{"repeat_stop", "running", false, `{"interrupted":true}`, "repeat"},
		{"stale_request_stop", "running", false, `{"interrupted":true}`, "stale"},
		{"terminal_conflicting_timeline", "succeeded", true, `{"interrupted":false}`, "terminal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journal := filepath.Join(t.TempDir(), "journal.json")
			js, err := openJournal(journal)
			if err != nil {
				t.Fatal(err)
			}
			err = js.update(func(j *Journal) error {
				j.Tasks["task-r34"] = &Task{TaskID: "task-r34", RuntimeSessionID: "ses_r34", ActiveRequestID: "req-r34", State: tc.initial, Turns: 1, AdmissionID: "msg_r34"}
				req := &Request{RequestID: "req-r34", TaskID: "task-r34", SessionID: "ses_r34", Turn: 1, AdmissionID: "msg_r34", ExpectedAdmissionID: "msg_r34", State: tc.initial, Terminal: tc.terminal}
				if tc.terminal {
					req.Outcome = "succeeded"
					j.Tasks["task-r34"].Outcome = "succeeded"
				}
				j.Requests[req.RequestID] = req
				j.Active[req.SessionID] = req.RequestID
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			var interrupts int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/session/ses_r34/interrupt":
					atomic.AddInt32(&interrupts, 1)
					w.Write([]byte(tc.ack))
				case "/api/session/ses_r34/permission":
					w.Write([]byte(`{"data":[]}`))
				case "/api/session/ses_r34/message":
					if tc.terminal {
						w.Write([]byte(`{"data":[{"id":"msg_conflict","type":"idle","outcome":"failed"},{"id":"msg_r34","type":"user"}]}`))
						return
					}
					w.Write([]byte(`{"data":[{"id":"msg_r34","type":"user"}]}`))
				case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
					t.Errorf("unexpected upstream call %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer up.Close()
			h := newHandler(&Runtime{Base: up.URL, Client: up.Client(), Journal: journal})
			call := func(method, path, body string) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, "http://localhost/pocket/"+path, strings.NewReader(body))
				if method == "POST" {
					r.Header.Set("Content-Type", "application/json")
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w
			}
			read := func() *Request {
				j, e := openJournal(journal)
				if e != nil {
					t.Fatal(e)
				}
				return j.snapshot().Requests["req-r34"]
			}
			stop := func(req string) *httptest.ResponseRecorder {
				if req == "" {
					return call("POST", "stop", `{"session":"ses_r34"}`)
				}
				return call("POST", "stop", `{"session":"ses_r34","requestID":"`+req+`"}`)
			}
			if tc.check == "stale" {
				w := stop("req-older")
				if w.Code != 409 || atomic.LoadInt32(&interrupts) != 0 || read().State != TaskRunning {
					t.Fatalf("stale stop accepted: HTTP %d interrupts=%d state=%s", w.Code, interrupts, read().State)
				}
				return
			}
			if tc.check == "terminal" {
				w := call("GET", "messages?session=ses_r34", "")
				if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"succeeded"`) || read().State != TaskSucceeded {
					t.Fatalf("terminal conflict not preserved: HTTP %d %s", w.Code, w.Body.String())
				}
				return
			}
			w := stop("")
			if w.Code != 200 {
				t.Fatalf("stop HTTP %d %s", w.Code, w.Body.String())
			}
			if tc.check == "repeat" {
				w = stop("")
				if w.Code != 200 || atomic.LoadInt32(&interrupts) != 1 {
					t.Fatalf("repeat stop HTTP %d interrupts=%d", w.Code, interrupts)
				}
				return
			}
			w = call("GET", "messages?session=ses_r34", "")
			var out struct {
				Pending bool `json:"pending"`
				Task    struct {
					State string `json:"state"`
				} `json:"task"`
			}
			if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
			req := read()
			if w.Code != 200 || !out.Pending || out.Task.State != TaskStopRequested || req.State != TaskStopRequested || req.Terminal {
				t.Fatalf("stop intent lost: HTTP %d state=%s pending=%v disk=%s terminal=%v", w.Code, out.Task.State, out.Pending, req.State, req.Terminal)
			}
		})
	}
}
