package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Gate A3 — recovery/reconciliation. RED first.

func TestReconcileIgnoresPriorIdleOutcome(t *testing.T) {
	msgs := []Message{
		{ID: "msg_old_idle", Type: "idle", Outcome: "succeeded"},
		{ID: "msg_adm", Type: "user", Text: "new task"},
		{ID: "msg_assistant", Type: "assistant", Text: "result"},
		{ID: "msg_new_idle", Type: "idle", Outcome: "failed"},
	}
	task := &Request{AdmissionID: "msg_adm", State: TaskAdmitted, Checkpoint: "msg_old_idle"}
	r := reconcileTimeline(msgs, task)
	if r.State != TaskFailed || r.Outcome != "failed" || r.Pending {
		t.Fatalf("prior idle outcome leaked: %+v", r)
	}
	if r.Checkpoint != "msg_new_idle" {
		t.Fatalf("checkpoint not advanced: %+v", r)
	}
}

func TestReconcileWithoutAdmissionStaysUnknown(t *testing.T) {
	msgs := []Message{{ID: "msg_idle", Type: "idle", Outcome: "succeeded"}}
	r := reconcileTimeline(msgs, &Request{State: TaskPrepared})
	if r.State != TaskUnknown || r.Pending || r.Outcome != "" {
		t.Fatalf("missing admission claimed terminal: %+v", r)
	}
}

func TestReconcileAdmissionAbsentStaysUnknown(t *testing.T) {
	msgs := []Message{{ID: "msg_idle", Type: "idle", Outcome: "succeeded"}}
	r := reconcileTimeline(msgs, &Request{AdmissionID: "msg_absent", State: TaskRunning})
	if r.State != TaskUnknown || r.Outcome != "" {
		t.Fatalf("absent admission claimed terminal: %+v", r)
	}
}

func TestReconcileWaitsForIdleAfterAdmission(t *testing.T) {
	msgs := []Message{
		{ID: "msg_old_idle", Type: "idle", Outcome: "succeeded"},
		{ID: "msg_adm", Type: "user"},
		{ID: "msg_assistant", Type: "assistant", Text: "partial"},
	}
	r := reconcileTimeline(msgs, &Request{AdmissionID: "msg_adm", State: TaskRunning})
	if r.State != TaskRunning || !r.Pending {
		t.Fatalf("premature terminal state: %+v", r)
	}
}

func TestMessagesThroughFollowsRealCursorShape(t *testing.T) {
	var queries []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		switch r.URL.Query().Get("cursor") {
		case "":
			w.Write([]byte(`{"cursor":{"next":"tok-old","previous":"tok-new"},"data":[{"id":"msg_idle","type":"idle","outcome":"succeeded"},{"id":"msg_assistant","type":"assistant","content":[{"type":"text","text":"answer"}]}]}`))
		case "tok-old":
			w.Write([]byte(`{"cursor":{"next":"","previous":"tok-new"},"data":[{"id":"msg_adm","type":"user"}]}`))
		case "/api/agent":
		w.Write([]byte(`{"data":[{"id":"pocket-chat","name":"pocket-chat","mode":"primary","hidden":false},{"id":"pocket-work","name":"pocket-work","mode":"primary","hidden":false}]}`))
	default:
			http.Error(w, "unexpected cursor", 400)
		}
	}))
	defer s.Close()
	rt := Runtime{Base: s.URL, Client: s.Client()}
	msgs, err := rt.messagesThrough(context.Background(), "ses_test", "msg_before", "msg_adm", 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 3 || msgs[0].ID != "msg_adm" || msgs[2].ID != "msg_idle" {
		t.Fatalf("wrong chronological timeline: %+v", msgs)
	}
	if len(queries) < 2 || strings.Contains(queries[1], "order=") || strings.Contains(queries[1], "limit=") {
		t.Fatalf("cursor page must not resend order/limit: %v", queries)
	}
}
