package main

import (
	"context"
	"errors"
	"net/url"
)

// Gate A3 recovery: real cursor pagination and admission-correlated results.

type MessagePage struct {
	Messages []Message
	Next     string
	Previous string
}

// messagesPage uses the v2.4.2 cursor token alone. Passing order/limit together
// with cursor is rejected by the runtime (HTTP 400); the token carries them.
func (rt Runtime) messagesPage(ctx context.Context, id, cursor string) (MessagePage, error) {
	suffix := "/message?order=desc&limit=100"
	if cursor != "" {
		suffix = "/message?cursor=" + url.QueryEscape(cursor)
	}
	p, e := path(id, suffix)
	if e != nil {
		return MessagePage{}, e
	}
	var out struct {
		Cursor struct {
			Next     string `json:"next"`
			Previous string `json:"previous"`
		} `json:"cursor"`
		Data []rawMessage `json:"data"`
	}
	if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
		return MessagePage{}, e
	}
	return MessagePage{Messages: convertMessages(out.Data), Next: out.Cursor.Next, Previous: out.Cursor.Previous}, nil
}

// messagesThrough walks older pages until the admission is seen. The checkpoint
// is deliberately NOT a stop condition: stopping on it produced a short page
// without the admission and regressed a confirmed terminal to unknown. It is
// kept in the signature for the history caller only.
func (rt Runtime) messagesThrough(ctx context.Context, id, checkpoint, admissionID string, maxPages int) ([]Message, error) {
	_ = checkpoint
	if maxPages < 1 {
		maxPages = 1
	}
	pages := []MessagePage{}
	cursor := ""
	for i := 0; i < maxPages; i++ {
		p, err := rt.messagesPage(ctx, id, cursor)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
		found := false
		for _, m := range p.Messages {
			if admissionID != "" && m.ID == admissionID {
				found = true
			}
		}
		if found || p.Next == "" || p.Next == cursor {
			break
		}
		cursor = p.Next
	}
	res := []Message{}
	for i := len(pages) - 1; i >= 0; i-- {
		res = append(res, pages[i].Messages...)
	}
	return res, nil
}

type ReconcileResult struct {
	Pending    bool
	Outcome    string
	State      string
	Checkpoint string
	Error      string
}

// reconcileTimeline only accepts an idle message that appears AFTER the task's
// admission message. Prior idle outcomes belong to earlier turns and are never
// reused as the result of this task.
func reconcileTimeline(msgs []Message, req *Request) ReconcileResult {
	if req == nil || req.AdmissionID == "" {
		return ReconcileResult{State: TaskUnknown, Error: "no admission identity to correlate"}
	}
	idx := -1
	for i, m := range msgs {
		if m.ID == req.AdmissionID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ReconcileResult{State: TaskUnknown, Error: "admission message absent from runtime timeline"}
	}
	checkpoint := ""
	if len(msgs) > 0 {
		checkpoint = msgs[len(msgs)-1].ID
	}
	for _, m := range msgs[idx+1:] {
		if m.Type != "idle" {
			continue
		}
		outcome := m.Outcome
		if outcome == "" {
			outcome = "unknown"
		}
		r := ReconcileResult{Outcome: outcome, Checkpoint: checkpoint}
		switch outcome {
		case "succeeded":
			r.State = TaskSucceeded
		case "interrupted":
			r.State = TaskInterrupted
		case "unknown":
			r.State = TaskUnknown
		default:
			r.State = TaskFailed
		}
		return r
	}
	// R34-06 F06B: a known admission with no terminal idle keeps the durable
	// stop intent instead of regressing to plain "running". The task is still
	// pending, so the UI keeps the reconcile affordance rather than claiming a
	// cancellation that has no termination evidence.
	if req.State == TaskStopRequested {
		return ReconcileResult{State: TaskStopRequested, Pending: true, Checkpoint: checkpoint}
	}
	return ReconcileResult{State: TaskRunning, Pending: true, Checkpoint: checkpoint}
}

// findAdmission searches the real timeline for a caller-supplied admission id
// that the bridge never saw an acknowledgement for. It never re-sends anything.
func (rt Runtime) findAdmission(ctx context.Context, id, expectedID string, maxPages int) ([]Message, bool, error) {
	if expectedID == "" {
		return nil, false, errors.New("expected admission id is required")
	}
	msgs, err := rt.messagesThrough(ctx, id, "", expectedID, maxPages)
	if err != nil {
		return nil, false, err
	}
	for _, m := range msgs {
		if m.ID == expectedID {
			return msgs, true, nil
		}
	}
	return msgs, false, nil
}
