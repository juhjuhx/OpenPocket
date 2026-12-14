package main

import (
	"sync"
	"time"
)

// EventStage is one stage in the request event chain.
type EventStage string

const (
	EventUISubmit         EventStage = "UI_SUBMIT"
	EventUIBlocked        EventStage = "UI_BLOCKED"
	EventBridgeReceived   EventStage = "BRIDGE_RECEIVED"
	EventRouterAccepted   EventStage = "ROUTER_ACCEPTED"
	EventRouterRejected   EventStage = "ROUTER_REJECTED"
	EventSessionCreated   EventStage = "SESSION_CREATED"
	EventSessionResumed   EventStage = "SESSION_RESUMED"
	EventTurnSubmitted    EventStage = "TURN_SUBMITTED"
	EventRuntimeAdmission EventStage = "RUNTIME_ADMISSION"
	EventProviderResponse EventStage = "PROVIDER_RESPONSE"
	EventRuntimeFailure   EventStage = "RUNTIME_FAILURE"
	EventJournalUpdated   EventStage = "JOURNAL_UPDATED"
	EventUIRendered       EventStage = "UI_RENDERED"
	EventTaskTerminal     EventStage = "TASK_TERMINAL"
)

// RequestEvent is one structured event in the chain.
type RequestEvent struct {
	Timestamp   string     `json:"timestamp"`
	MonotonicMs int64      `json:"monotonicMs"`
	Stage       EventStage `json:"stage"`
	RequestID   string     `json:"requestID,omitempty"`
	TaskID      string     `json:"taskID,omitempty"`
	SessionID   string     `json:"sessionID,omitempty"`
	TurnID      int        `json:"turnID,omitempty"`
	AttemptID   int        `json:"attemptID,omitempty"`
	HTTPStatus  int        `json:"httpStatus,omitempty"`
	ErrorCode   string     `json:"errorCode,omitempty"`
	DurationMs  int64      `json:"durationMs,omitempty"`
	Source      string     `json:"source,omitempty"` // UI/BRIDGE/ROUTER/RUNTIME/JOURNAL
	SafeDetail  string     `json:"safeDetail,omitempty"`
	// R34-09: identity of the decision this event belongs to. These are opaque
	// runtime identifiers, never credentials, prompts or tool payloads.
	ProviderID  string `json:"providerID,omitempty"`
	ModelID     string `json:"modelID,omitempty"`
	AgentID     string `json:"agentID,omitempty"`
	AdmissionID string `json:"admissionID,omitempty"`
	// TerminalOutcome is the observed end state of the request, empty while the
	// request is still open. It is never inferred from an unrelated idle.
	TerminalOutcome string `json:"terminalOutcome,omitempty"`
}

// EventChain is a bounded, append-only request event log.
// It is capped at maxEvents; older events are dropped (dropCount tracked).
type EventChain struct {
	mu        sync.Mutex
	events    []RequestEvent
	cap       int
	dropCount int
	start     time.Time
}

var eventChainMu sync.Mutex
var eventChain *EventChain

const maxEventChainEvents = 4096

// ensureEventChainLocked initialises the global chain. The CALLER MUST hold
// eventChainMu. RG339-03: the previous initEventChain() re-acquired the mutex
// that Record() already held, which deadlocked on the very first event of a
// cold process. Keeping the helper lock-free removes that nested acquisition.
func ensureEventChainLocked() {
	if eventChain == nil {
		eventChain = &EventChain{
			events: make([]RequestEvent, 0, maxEventChainEvents),
			cap:    maxEventChainEvents,
			start:  time.Now(),
		}
	}
}

// initEventChain initialises the chain for callers that do not already hold
// the mutex (e.g. main at start-up).
func initEventChain() {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	ensureEventChainLocked()
}

// Record appends one event to the chain. Caps at maxEventChainEvents;
// oldest events are dropped and dropCount incremented.
func Record(stage EventStage, reqID, taskID, sessionID string, turn, attempt int, httpStatus int, errorCode, source, safeDetail string) {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	ensureEventChainLocked()
	now := time.Now()
	ev := RequestEvent{
		Timestamp:   now.UTC().Format(time.RFC3339Nano),
		MonotonicMs: now.Sub(eventChain.start).Milliseconds(),
		Stage:       stage,
		RequestID:   reqID,
		TaskID:      taskID,
		SessionID:   sessionID,
		TurnID:      turn,
		AttemptID:   attempt,
		HTTPStatus:  httpStatus,
		ErrorCode:   errorCode,
		Source:      source,
		SafeDetail:  safeDetail,
	}
	if len(eventChain.events) >= eventChain.cap {
		eventChain.events = eventChain.events[1:]
		eventChain.dropCount++
	}
	eventChain.events = append(eventChain.events, ev)
}

// RecordIdentity records an event carrying the routing/agent identity this
// decision belongs to. Record() stays as the compatibility entry point.
func RecordIdentity(stage EventStage, reqID, taskID, sessionID string, turn, attempt, httpStatus int,
	errorCode, source, safeDetail, providerID, modelID, agentID, admissionID, terminalOutcome string) {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	ensureEventChainLocked()
	now := time.Now()
	ev := RequestEvent{
		Timestamp:       now.UTC().Format(time.RFC3339Nano),
		MonotonicMs:     now.Sub(eventChain.start).Milliseconds(),
		Stage:           stage,
		RequestID:       reqID,
		TaskID:          taskID,
		SessionID:       sessionID,
		TurnID:          turn,
		AttemptID:       attempt,
		HTTPStatus:      httpStatus,
		ErrorCode:       errorCode,
		Source:          source,
		SafeDetail:      safeDetail,
		ProviderID:      providerID,
		ModelID:         modelID,
		AgentID:         agentID,
		AdmissionID:     admissionID,
		TerminalOutcome: terminalOutcome,
	}
	if len(eventChain.events) >= eventChain.cap {
		eventChain.events = eventChain.events[1:]
		eventChain.dropCount++
	}
	eventChain.events = append(eventChain.events, ev)
}

// Snapshot returns a copy of the current event chain.
func Snapshot() []RequestEvent {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	if eventChain == nil {
		return nil
	}
	out := make([]RequestEvent, len(eventChain.events))
	copy(out, eventChain.events)
	return out
}

// DropCount returns the number of events dropped due to cap.
func DropCount() int {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	if eventChain == nil {
		return 0
	}
	return eventChain.dropCount
}

// EventCount returns the number of events currently in the chain.
func EventCount() int {
	eventChainMu.Lock()
	defer eventChainMu.Unlock()
	if eventChain == nil {
		return 0
	}
	return len(eventChain.events)
}

// RequestEventJSON converts events to JSON-serializable form for diagnostics export.
func RequestEventJSON() []RequestEvent {
	return Snapshot()
}

// agentForRecord returns the configured product agent id for diagnostics, or
// empty when the bridge is not running against a live runtime. It is an
// identifier only; no prompt, header or permission payload is included.
func agentForRecord() string { return "" }
