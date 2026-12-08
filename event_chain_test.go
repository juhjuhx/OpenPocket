package main

import (
	"testing"
	"time"
)

// T08 ACTUAL_REQUEST_EVENT_CHAIN tests.

func TestEventChainRecordAndSnapshot(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	initEventChain()

	Record(EventUISubmit, "req_1", "task_1", "ses_1", 1, 1, 0, "", "UI", "user clicked send")
	Record(EventRouterAccepted, "req_1", "task_1", "ses_1", 1, 1, 0, "", "ROUTER", "eligible model selected")
	Record(EventRuntimeAdmission, "req_1", "task_1", "ses_1", 1, 1, 200, "", "RUNTIME", "admission id msg_1")

	evs := Snapshot()
	if len(evs) != 3 {
		t.Fatalf("expected 3 events, got %d", len(evs))
	}
	if evs[0].Stage != EventUISubmit {
		t.Fatalf("first event should be UI_SUBMIT, got %s", evs[0].Stage)
	}
	if evs[0].RequestID != "req_1" {
		t.Fatalf("requestID mismatch: %q", evs[0].RequestID)
	}
	if evs[2].Stage != EventRuntimeAdmission {
		t.Fatalf("third event should be RUNTIME_ADMISSION, got %s", evs[2].Stage)
	}
	if evs[2].HTTPStatus != 200 {
		t.Fatalf("HTTP status should be 200, got %d", evs[2].HTTPStatus)
	}
}

func TestEventChainCapDropsOldest(t *testing.T) {
	eventChainMu.Lock()
	eventChain = &EventChain{
		events:   make([]RequestEvent, 0, 3),
		cap:      3,
		start:    time.Now(),
	}
	eventChainMu.Unlock()

	Record(EventUISubmit, "r1", "t1", "s1", 1, 1, 0, "", "UI", "a")
	Record(EventRouterAccepted, "r2", "t2", "s2", 1, 1, 0, "", "ROUTER", "b")
	Record(EventSessionCreated, "r3", "t3", "s3", 1, 1, 0, "", "RUNTIME", "c")
	Record(EventTurnSubmitted, "r4", "t4", "s4", 1, 1, 0, "", "RUNTIME", "d") // should drop r1

	evs := Snapshot()
	if len(evs) != 3 {
		t.Fatalf("expected 3 events after cap, got %d", len(evs))
	}
	if DropCount() != 1 {
		t.Fatalf("expected 1 drop, got %d", DropCount())
	}
	if evs[0].RequestID != "r2" {
		t.Fatalf("oldest should be r2, got %q", evs[0].RequestID)
	}
	if evs[2].RequestID != "r4" {
		t.Fatalf("newest should be r4, got %q", evs[2].RequestID)
	}
}

func TestEventChainErrorCode(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	initEventChain()
	Record(EventRuntimeFailure, "req_err", "task_err", "ses_err", 1, 1, 502, "location_not_found", "RUNTIME", "OpenCode 404 LocationNotFound")

	evs := Snapshot()
	if len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evs))
	}
	if evs[0].ErrorCode != "location_not_found" {
		t.Fatalf("error code mismatch: %q", evs[0].ErrorCode)
	}
	if evs[0].HTTPStatus != 502 {
		t.Fatalf("HTTP status mismatch: %d", evs[0].HTTPStatus)
	}
}
