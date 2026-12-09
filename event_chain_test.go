package main

import (
	"sync"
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

// RG339-03: the FIRST Record() in a cold process must not deadlock. The old
// code held eventChainMu and then called initEventChain(), which re-locked the
// same mutex. Every existing test pre-initialised the chain, so this path was
// never exercised.
func TestEventChainColdStartRecordDoesNotDeadlock(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	done := make(chan struct{})
	go func() {
		Record(EventUISubmit, "req_cold", "task_cold", "ses_cold", 1, 1, 0, "", "UI", "cold start")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Record deadlocked on cold start (nested mutex acquisition)")
	}
	if EventCount() != 1 {
		t.Fatalf("expected 1 event after cold start, got %d", EventCount())
	}
}

// RG339-03: concurrent cold-start Records must all land without deadlock or loss.
func TestEventChainColdStartConcurrent(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	const n = 32
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			Record(EventBridgeReceived, "r", "t", "s", 1, 1, 0, "", "BRIDGE", "concurrent")
		}()
	}
	waitDone := make(chan struct{})
	go func() { wg.Wait(); close(waitDone) }()
	select {
	case <-waitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent cold-start Record deadlocked")
	}
	if got := EventCount(); got != n {
		t.Fatalf("expected %d events, got %d", n, got)
	}
}

// RG339-03: a REAL /pocket/send through the production handler must produce a
// non-empty event chain. This is the production-reachability proof: the events
// are recorded by the handler, not by the test.
func TestEventChainPopulatedByRealSend(t *testing.T) {
	eventChainMu.Lock()
	eventChain = nil
	eventChainMu.Unlock()

	f := &a3Fixture{admID: "msg_adm", msgs: `{"data":[]}`}
	s := a3Upstream(f)
	defer s.Close()
	h := testHandler(t, a3Runtime(s, ""))

	body := `{"text":"hello event chain","clientRequestID":"req_evt_1","taskID":"task_evt_1","turn":1}`
	w := a3Send(t, h, body)
	if w.Code != 200 {
		t.Fatalf("send HTTP %d: %s", w.Code, w.Body.String())
	}

	evs := Snapshot()
	if len(evs) == 0 {
		t.Fatal("real /pocket/send produced NO events — Record has no production callsite")
	}
	stages := map[EventStage]bool{}
	for _, e := range evs {
		stages[e.Stage] = true
		if e.RequestID != "req_evt_1" {
			t.Fatalf("event carried wrong request id: %+v", e)
		}
	}
	for _, want := range []EventStage{EventBridgeReceived, EventRouterAccepted, EventSessionCreated, EventTurnSubmitted, EventRuntimeAdmission, EventJournalUpdated} {
		if !stages[want] {
			t.Fatalf("missing stage %s in chain; got %v", want, evs)
		}
	}
}
