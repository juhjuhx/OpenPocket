package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type session struct {
	mu        sync.Mutex
	model     string
	pending   bool
	before    string
	admission string
	taskID    string
	requestID string
	turn      int
}

// ProviderConfig is the product-facing BYOK endpoint/model/credential store.
// Bridge->Runtime auth (rt.Auth) is separate and never exposed here.
type ProviderConfig struct {
	ID        string `json:"id"`
	Provider  string `json:"provider"`   // e.g. "openrouter"
	Endpoint  string `json:"endpoint"`   // base URL, https only
	Model     string `json:"model"`      // selected model id
	Auth      string `json:"auth,omitempty"` // bearer token, never returned in list
	CreatedAt string `json:"createdAt"`
}

var validClientRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// providersMu guards the in-memory provider BYOK store.
var providersMu sync.Mutex
var providers map[string]*ProviderConfig
var nextProviderID int

func newClientRequestID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "task-" + hex.EncodeToString([]byte(time.Now().Format("20060102150405.000000000")))
	}
	return "task-" + hex.EncodeToString(b)
}

// payloadHash binds a submission to its request, task, target session and turn.
// A second turn with a new request ID therefore never collides with the first.
func payloadHash(reqID, text, intent, workspace, taskID, targetSession string, turn int) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		reqID, taskID, targetSession, fmt.Sprintf("%d", turn), text, intent, workspace,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}

func decodeRequest(w http.ResponseWriter, r *http.Request, limit int64, out any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("trailing request data")
	}
	return nil
}

func newHandler(rt *Runtime) http.Handler {
	mux := http.NewServeMux()
	web, _ := fs.Sub(assets, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))
	var mu sync.Mutex
	sessions := map[string]*session{}
	creating := 0
	const maxSessions = 128

	// Persist provider BYOK configs across restarts.
	if rt != nil && rt.Repo != "" {
		loadProviders(rt.Repo)
	}

	var store *JournalStore
	if rt != nil && rt.Journal != "" {
		s, e := openJournal(rt.Journal)
		store = s
		if e != nil {
			log.Printf("OpenPocket journal unavailable: %v", e)
		} else if e = repairDanglingPrepared(s); e != nil {
			log.Printf("OpenPocket prepared repair failed: %v", e)
		}
	}
	journalErr := func() error {
		if store == nil {
			return errors.New("journal not configured")
		}
		return store.Broken()
	}

	// All session lookups go through the explicit Active mapping. No task is
	// ever chosen by iterating a map.
	lookupOrRestore := func(id string) *session {
		mu.Lock()
		defer mu.Unlock()
		if st := sessions[id]; st != nil {
			return st
		}
		if store == nil || store.Broken() != nil {
			return nil
		}
		snap := store.snapshot()
		reqID := activeRequestForSession(snap, id)
		req := snap.Requests[reqID]
		if req == nil || req.SessionID != id {
			return nil
		}
		st := &session{
			model:     req.ProviderID + "/" + req.ModelID,
			pending:   !req.Terminal && (req.State == TaskPrepared || req.State == TaskSubmitting || req.State == TaskAdmitted || req.State == TaskRunning || req.State == TaskAwaitingPermission || req.State == TaskStopRequested),
			before:    req.Checkpoint,
			admission: req.AdmissionID,
			taskID:    req.TaskID,
			requestID: req.RequestID,
			turn:      req.Turn,
		}
		sessions[id] = st
		return st
	}

	// refreshSession makes the journal request the single source of truth for
	// in-memory pending state (including after resume or a Bridge restart).
	refreshSession := func(st *session) {
		if st == nil || store == nil {
			return
		}
		req := store.snapshot().Requests[st.requestID]
		if req == nil {
			return
		}
		st.taskID = req.TaskID
		st.admission = req.AdmissionID
		st.model = req.ProviderID + "/" + req.ModelID
		st.pending = !req.Terminal && (req.State == TaskPrepared || req.State == TaskSubmitting ||
			req.State == TaskAdmitted || req.State == TaskRunning || req.State == TaskAwaitingPermission || req.State == TaskStopRequested)
	}

	// permissionSessionRegistered is the ownership gate: permission routes only
	// accept sessions that OpenPocket itself registered in the journal, at the
	// expected workspace.
	permissionSessionRegistered := func(sid string) bool {
		if store == nil || store.Broken() != nil {
			return false
		}
		snap := store.snapshot()
		reqID := activeRequestForSession(snap, sid)
		req := snap.Requests[reqID]
		if req == nil || req.SessionID != sid {
			return false
		}
		task := snap.Tasks[req.TaskID]
		if task == nil {
			return false
		}
		if rt != nil && task.Workspace != "" && task.Workspace != rt.Location {
			return false
		}
		return true
	}

	pendingPerms := func(ctx context.Context, sid string) ([]map[string]any, error) {
		p, e := path(sid, "/permission")
		if e != nil {
			return nil, e
		}
		var out struct {
			Data []map[string]any `json:"data"`
		}
		if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
			// Fixture runtimes and older servers may not expose this experimental
			// route. 404 means "no pending permissions", not a task failure.
			if strings.Contains(e.Error(), "runtime HTTP 404") {
				return []map[string]any{}, nil
			}
			return nil, e
		}
		if out.Data == nil {
			return []map[string]any{}, nil
		}
		return out.Data, nil
	}

	refreshSessionLocked := func(st *session) {
		if st == nil {
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		refreshSession(st)
	}

	setTaskState := func(reqID, state, outcome, checkpoint, errText string) error {
		if store == nil || reqID == "" {
			return errors.New("journal not configured")
		}
		return store.update(func(j *Journal) error {
			r := j.Requests[reqID]
			if r == nil {
				return errors.New("request missing from journal")
			}
			if r.State == state && r.Outcome == outcome && r.Error == errText {
				return nil
			}
			if !validTransition(r.State, state) {
				return fmt.Errorf("invalid transition %s -> %s", r.State, state)
			}
			r.State = state
			r.Outcome = outcome
			r.Error = errText
			if checkpoint != "" {
				r.Checkpoint = checkpoint
			}
			r.Terminal = isTerminalState(state)
			r.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
			if t := j.Tasks[r.TaskID]; t != nil {
				t.State, t.Outcome, t.Error, t.Checkpoint = state, outcome, errText, r.Checkpoint
				t.UpdatedAt = r.UpdatedAt
			}
			return nil
		})
	}

	sendJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, status int, e string) { sendJSON(w, status, map[string]string{"error": e}) }

	mux.HandleFunc("GET /pocket/status", func(w http.ResponseWriter, r *http.Request) {
		jmode, tasks, requests := "off", 0, 0
		if store != nil {
			jmode = "ok"
			if store.Broken() != nil {
				jmode = "unavailable"
			} else {
				snap := store.snapshot()
				tasks, requests = len(snap.Tasks), len(snap.Requests)
			}
		}
		sendJSON(w, 200, map[string]any{"live": rt != nil, "mode": map[bool]string{true: "runtime", false: "demo"}[rt != nil], "journal": jmode, "tasks": tasks, "requests": requests})
	})

	mux.HandleFunc("GET /pocket/debug", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		sendJSON(w, 200, map[string]any{"goroutines": runtime.NumGoroutine(), "alloc": m.Alloc, "sys": m.Sys})
	})

	mux.HandleFunc("GET /pocket/tasks", func(w http.ResponseWriter, r *http.Request) {
		if e := journalErr(); e != nil {
			fail(w, 503, "journal unavailable: "+e.Error())
			return
		}
		type view struct {
			TaskID             string `json:"taskID"`
			RequestID          string `json:"requestID"`
			Session            string `json:"session"`
			Turn               int    `json:"turn"`
			Turns              int    `json:"turns"`
			State              string `json:"state"`
			Outcome            string `json:"outcome,omitempty"`
			AdmissionID        string `json:"admissionID,omitempty"`
			ProviderID         string `json:"providerID,omitempty"`
			ModelID            string `json:"modelID,omitempty"`
			CreatedAt          string `json:"createdAt"`
			UpdatedAt          string `json:"updatedAt"`
			Error              string `json:"error,omitempty"`
			AwaitingPermission bool   `json:"awaitingPermission"`
		}
		snap := store.snapshot()
		items := []view{}
		for _, t := range snap.Tasks {
			req := snap.Requests[t.ActiveRequestID]
			if req == nil {
				// Legacy mirror without an active request: never invent one.
				items = append(items, view{TaskID: t.TaskID, Session: t.RuntimeSessionID, State: t.State, Outcome: t.Outcome, AdmissionID: t.AdmissionID, ProviderID: t.ProviderID, ModelID: t.ModelID, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt, Error: t.Error, AwaitingPermission: t.State == TaskAwaitingPermission})
				continue
			}
			items = append(items, view{TaskID: t.TaskID, RequestID: req.RequestID, Session: req.SessionID, Turn: req.Turn, Turns: t.Turns, State: req.State, Outcome: req.Outcome, AdmissionID: req.AdmissionID, ProviderID: req.ProviderID, ModelID: req.ModelID, CreatedAt: t.CreatedAt, UpdatedAt: req.UpdatedAt, Error: req.Error, AwaitingPermission: req.State == TaskAwaitingPermission})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
		sendJSON(w, 200, map[string]any{"tasks": items})
	})

	mux.HandleFunc("POST /pocket/send", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil {
			fail(w, 503, "Preview mode: no runtime connected")
			return
		}
		if e := journalErr(); e != nil {
			fail(w, 503, "journal unavailable: "+e.Error()+"; nothing submitted")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct {
			Text, Session, Intent, ClientRequestID, TaskID string
			Turn                                           int
		}
		if e := decodeRequest(w, r, 64<<10, &in); e != nil || strings.TrimSpace(in.Text) == "" || len(in.Text) > 16000 {
			fail(w, 400, "invalid prompt")
			return
		}
		reqID := in.ClientRequestID
		if reqID == "" {
			reqID = newClientRequestID()
		} else if !validClientRequestID.MatchString(reqID) {
			fail(w, 400, "invalid clientRequestID")
			return
		}
		taskID := in.TaskID
		if taskID == "" {
			taskID = reqID // legacy single-turn task
		}
		workspace := rt.Location
		snap := store.snapshot()
		turn := in.Turn
		if old := snap.Requests[reqID]; old != nil {
			turn = old.Turn
		} else if turn <= 0 {
			if t := snap.Tasks[taskID]; t != nil {
				turn = t.Turns + 1
			} else {
				turn = 1
			}
		}
		hash := payloadHash(reqID, in.Text, in.Intent, workspace, taskID, in.Session, turn)
		expected := "msg_a3_" + hash[:32]

		// Idempotent replay is handled before any reservation or session lookup.
		if old := snap.Requests[reqID]; old != nil {
			if old.PayloadHash != "" && old.PayloadHash != hash {
				fail(w, 409, "clientRequestID reused for a different payload")
				return
			}
			sendJSON(w, 200, map[string]any{"taskID": old.TaskID, "requestID": old.RequestID, "session": old.SessionID, "turn": old.Turn, "admission": old.AdmissionID, "delivery": old.Delivery, "state": old.State, "reused": true})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		// Resolve and lock the existing session BEFORE reserving a new request.
		// Otherwise the new prepared request becomes the active turn and is then
		// mistaken for an unresolved pending submission.
		var st *session
		if in.Session != "" {
			st = lookupOrRestore(in.Session)
			if st == nil || !st.mu.TryLock() {
				fail(w, 409, "session unavailable or busy; no duplicate send")
				return
			}
			defer st.mu.Unlock()
			refreshSession(st)
			if st.pending {
				fail(w, 409, "session pending; no duplicate send")
				return
			}
		} else {
			mu.Lock()
			if len(sessions)+creating >= maxSessions {
				mu.Unlock()
				fail(w, 503, "session limit reached; export results before restarting bridge")
				return
			}
			creating++
			mu.Unlock()
			defer func() { mu.Lock(); creating--; mu.Unlock() }()
		}
		// Reserve the new request only after the session has been resolved and
		// accepted. Uniqueness and payload conflicts are checked INSIDE the same
		// journal transaction so concurrent submissions cannot double-reserve.
		var existing Request
		var hasExisting bool
		e := store.update(func(j *Journal) error {
			if old := j.Requests[reqID]; old != nil {
				if old.PayloadHash != "" && old.PayloadHash != hash {
					return errors.New("clientRequestID reused for a different payload")
				}
				existing = *old // deep copy: never retain a pointer into the live journal
				hasExisting = true
				return nil
			}
			if in.Session != "" {
				if activeID := activeRequestForSession(*j, in.Session); activeID != "" && activeID != reqID {
					if active := j.Requests[activeID]; active != nil && !active.Terminal {
						return errors.New("active turn on this session is unresolved (" + active.State + "); resume or stop it first")
					}
				}
			}
			now := time.Now().UTC().Format(time.RFC3339Nano)
			t := j.Tasks[taskID]
			if t == nil {
				t = &Task{TaskID: taskID, Workspace: workspace, CreatedAt: now, UpdatedAt: now}
				j.Tasks[taskID] = t
			}
			j.Requests[reqID] = &Request{RequestID: reqID, TaskID: taskID, SessionID: in.Session,
				Turn: turn, State: TaskPrepared, PayloadHash: hash, ExpectedAdmissionID: expected,
				CreatedAt: now, UpdatedAt: now}
			t.ActiveRequestID = reqID
			t.Turns = turn
			t.ClientRequestID = reqID
			t.Workspace = workspace
			t.UpdatedAt = now
			if in.Session != "" {
				t.SessionID, t.RuntimeSessionID = in.Session, in.Session
				j.Active[in.Session] = reqID
			}
			return nil
		})
		if e != nil {
			if strings.Contains(e.Error(), "different payload") || strings.Contains(e.Error(), "unresolved") {
				fail(w, 409, e.Error())
			} else {
				fail(w, 503, "task intent not persisted; nothing submitted: "+e.Error())
			}
			return
		}
		if hasExisting {
			sendJSON(w, 200, map[string]any{"taskID": existing.TaskID, "requestID": existing.RequestID, "session": existing.SessionID, "turn": existing.Turn, "admission": existing.AdmissionID, "delivery": existing.Delivery, "state": existing.State, "reused": true})
			return
		}
		ms, e := rt.models(ctx)
		if e != nil {
			if se := setTaskState(reqID, TaskFailed, "", "", e.Error()); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			fail(w, 502, e.Error())
			return
		}
		sticky := ""
		if st != nil {
			sticky = st.model
		}
		m := chooseTask(ms, sticky, in.Text, in.Intent)
		if m == nil {
			if se := setTaskState(reqID, TaskFailed, "", "", "no verified zero-price model"); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			fail(w, 503, "no verified zero-price OpenCode model in runtime catalog")
			return
		}
		id := in.Session
		if st == nil {
			id, e = rt.create(ctx, *m)
			if e != nil {
				if se := setTaskState(reqID, TaskFailed, "", "", e.Error()); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 502, e.Error())
				return
			}
			st = &session{model: m.key(), taskID: taskID, requestID: reqID, turn: turn}
			st.mu.Lock()
			defer st.mu.Unlock()
			mu.Lock()
			if sessions[id] != nil {
				mu.Unlock()
				if se := setTaskState(reqID, TaskFailed, "", "", "duplicate runtime session id"); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 502, "duplicate runtime session id")
				return
			}
			sessions[id] = st
			mu.Unlock()
		} else if st.model != m.key() {
			if e = rt.switchModel(ctx, id, *m); e != nil {
				if se := setTaskState(reqID, TaskFailed, "", "", e.Error()); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 502, e.Error())
				return
			}
			st.model = m.key()
		}
		e = store.update(func(j *Journal) error {
			r := j.Requests[reqID]
			if r == nil {
				return errors.New("request missing")
			}
			r.SessionID = id
			r.ProviderID, r.ModelID = m.Provider, m.ID
			if t := j.Tasks[r.TaskID]; t != nil {
				t.SessionID, t.RuntimeSessionID = id, id
				t.ProviderID, t.ModelID = m.Provider, m.ID
			}
			j.Active[id] = reqID
			return nil
		})
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": "session created but not persisted; no prompt sent: " + e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		if e = setTaskState(reqID, TaskSubmitting, "", "", ""); e != nil {
			sendJSON(w, 502, map[string]string{"error": "submit intent not persisted; no prompt sent: " + e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		prev, e := rt.messages(ctx, id)
		if e != nil {
			if se := setTaskState(reqID, TaskUnknown, "", "", e.Error()); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		st.before = ""
		if len(prev) > 0 {
			st.before = prev[len(prev)-1].ID
		}
		st.pending = true
		admission, e := rt.promptWithID(ctx, id, in.Text, expected)
		if e != nil {
			if se := setTaskState(reqID, TaskUnknown, "", "", e.Error()); se != nil {
				fail(w, 502, "admission result unknown and journal write failed: "+se.Error())
			} else {
				sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id, "state": TaskUnknown, "requestID": reqID, "expectedAdmission": expected})
			}
			return
		}
		if admission.ID != expected {
			if se := setTaskState(reqID, TaskUnknown, "", "", "runtime admission id mismatch: got "+admission.ID); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			sendJSON(w, 502, map[string]string{"error": "runtime admission id mismatch", "session": id, "state": TaskUnknown})
			return
		}
		st.admission = admission.ID
		st.taskID, st.requestID = taskID, reqID
		e = store.update(func(j *Journal) error {
			r := j.Requests[reqID]
			if r == nil {
				return errors.New("request missing")
			}
			if !validTransition(r.State, TaskAdmitted) {
				return fmt.Errorf("invalid transition %s -> %s", r.State, TaskAdmitted)
			}
			r.AdmissionID, r.Delivery, r.Checkpoint, r.State = admission.ID, admission.Delivery, st.before, TaskAdmitted
			r.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
			if t := j.Tasks[r.TaskID]; t != nil {
				t.AdmissionID, t.Delivery, t.Checkpoint, t.State = admission.ID, admission.Delivery, st.before, TaskAdmitted
				t.UpdatedAt = r.UpdatedAt
			}
			return nil
		})
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": "admitted but not persisted: " + e.Error(), "session": id, "admission": admission.ID, "state": TaskUnknown})
			return
		}
		sendJSON(w, 200, map[string]any{"taskID": taskID, "requestID": reqID, "session": id, "turn": turn, "admission": admission.ID, "delivery": admission.Delivery, "state": TaskAdmitted})
	})

	// reconcileAndPersist is shared by /messages and /resume so a confirmed
	// terminal result is never overwritten by a short or stale page.
	reconcileAndPersist := func(reqID string, ms []Message) (ReconcileResult, error) {
		snap := store.snapshot()
		req := snap.Requests[reqID]
		if req == nil {
			return ReconcileResult{}, errors.New("request missing")
		}
		rec := reconcileTimeline(ms, req)
		if req.Terminal && !isTerminalState(rec.State) {
			return ReconcileResult{State: req.State, Outcome: req.Outcome, Checkpoint: req.Checkpoint, Pending: false}, nil
		}
		if rec.State == "" || rec.State == req.State {
			return rec, nil
		}
		if err := setTaskState(reqID, rec.State, rec.Outcome, rec.Checkpoint, rec.Error); err != nil {
			return ReconcileResult{}, err
		}
		return rec, nil
	}

	mux.HandleFunc("GET /pocket/messages", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("session")
		st := lookupOrRestore(id)
		if rt == nil || st == nil || st.requestID == "" {
			fail(w, 404, "unknown session")
			return
		}
		if !st.mu.TryLock() {
			fail(w, 409, "session busy; read status later")
			return
		}
		defer st.mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		snap := store.snapshot()
		req := snap.Requests[st.requestID]
		if req == nil {
			fail(w, 404, "unknown request")
			return
		}
		ms, e := rt.messagesThrough(ctx, id, req.Checkpoint, req.AdmissionID, 12)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		// Admission recovery: the runtime may have accepted the prompt while the
		// bridge saw only a 502. Find the caller-supplied id in the real timeline.
		if req.AdmissionID == "" && req.ExpectedAdmissionID != "" {
			_, found, fe := rt.findAdmission(ctx, id, req.ExpectedAdmissionID, 12)
			if fe != nil {
				fail(w, 502, fe.Error())
				return
			}
			if found {
				e = store.update(func(j *Journal) error {
					r := j.Requests[reqIDOf(st)]
					if r == nil {
						return errors.New("request missing")
					}
					r.AdmissionID = req.ExpectedAdmissionID
					if t := j.Tasks[r.TaskID]; t != nil {
						t.AdmissionID = r.AdmissionID
					}
					return nil
				})
				if e != nil {
					fail(w, 502, "admission recovery not persisted: "+e.Error())
					return
				}
				ms, _ = rt.messagesThrough(ctx, id, req.Checkpoint, req.ExpectedAdmissionID, 12)
			}
		}
		perms, pe := pendingPerms(ctx, id)
		if pe != nil {
			fail(w, 502, "permission list failed: "+pe.Error())
			return
		}
		var rec ReconcileResult
		if len(perms) > 0 && !isTerminalState(req.State) {
			if req.State != TaskAwaitingPermission {
				if se := setTaskState(req.RequestID, TaskAwaitingPermission, "", "", ""); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
			}
			rec = ReconcileResult{State: TaskAwaitingPermission, Pending: false}
			refreshSession(st)
		} else {
			rec, e = reconcileAndPersist(reqIDOf(st), ms)
			if e != nil {
				fail(w, 502, "state not persisted: "+e.Error())
				return
			}
			// A previously awaiting task must leave that state as soon as the
			// runtime permission list is empty; a second manual query is not
			// required to make progress.
			if req.State == TaskAwaitingPermission && !isTerminalState(rec.State) {
				if se := setTaskState(req.RequestID, rec.State, rec.Outcome, rec.Checkpoint, rec.Error); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
			}
			refreshSession(st)
		}
		pending := st.pending && rec.Pending
		if rec.State == TaskSucceeded || rec.State == TaskFailed || rec.State == TaskInterrupted || rec.State == TaskAwaitingPermission {
			pending = false
			st.pending = false
		}
		outcome := rec.Outcome
		if outcome == "" {
			outcome = "unknown"
		}
		sendJSON(w, 200, map[string]any{"messages": ms, "pending": pending, "outcome": outcome,
			"task": map[string]any{"taskID": req.TaskID, "requestID": req.RequestID, "state": rec.State, "outcome": rec.Outcome, "turn": req.Turn, "awaitingPermission": rec.State == TaskAwaitingPermission}})
	})

	mux.HandleFunc("POST /pocket/resume", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil {
			fail(w, 503, "Preview mode: no runtime connected")
			return
		}
		if e := journalErr(); e != nil {
			fail(w, 503, "journal unavailable: "+e.Error())
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Session, TaskID, RequestID string }
		if e := decodeRequest(w, r, 4096, &in); e != nil {
			fail(w, 400, "invalid request")
			return
		}
		snap := store.snapshot()
		reqID := in.RequestID
		if reqID == "" && in.Session != "" {
			reqID = activeRequestForSession(snap, in.Session)
		}
		req := snap.Requests[reqID]
		if req == nil || req.SessionID == "" {
			fail(w, 404, "unknown task")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if e := rt.verifySessionLocation(ctx, req.SessionID); e != nil {
			fail(w, 502, e.Error())
			return
		}
		perms, pe := pendingPerms(ctx, req.SessionID)
		if pe != nil {
			fail(w, 502, "permission list failed: "+pe.Error())
			return
		}
		if len(perms) > 0 && !isTerminalState(req.State) {
			// Any unresolved runtime permission keeps the task awaiting, even
			// when it was already awaiting before this resume. Never fall
			// through to timeline reconciliation while approval is pending.
			if req.State != TaskAwaitingPermission {
				if e := setTaskState(reqID, TaskAwaitingPermission, "", "", ""); e != nil {
					fail(w, 502, "state not persisted: "+e.Error())
					return
				}
			}
			sendJSON(w, 200, map[string]any{"taskID": req.TaskID, "requestID": req.RequestID, "turn": req.Turn, "state": TaskAwaitingPermission, "outcome": "", "session": req.SessionID, "awaitingPermission": true})
			return
		}
		if req.AdmissionID == "" && req.ExpectedAdmissionID != "" {
			_, found, e := rt.findAdmission(ctx, req.SessionID, req.ExpectedAdmissionID, 12)
			if e != nil {
				fail(w, 502, e.Error())
				return
			}
			if found {
				e = store.update(func(j *Journal) error {
					r := j.Requests[reqID]
					if r == nil {
						return errors.New("request missing")
					}
					r.AdmissionID = req.ExpectedAdmissionID
					if t := j.Tasks[r.TaskID]; t != nil {
						t.AdmissionID = r.AdmissionID
					}
					return nil
				})
				if e != nil {
					fail(w, 502, "admission recovery not persisted: "+e.Error())
					return
				}
			}
		}
		req = store.snapshot().Requests[reqID]
		ms, e := rt.messagesThrough(ctx, req.SessionID, req.Checkpoint, req.AdmissionID, 12)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		rec, e := reconcileAndPersist(reqID, ms)
		if e != nil {
			fail(w, 502, "state not persisted: "+e.Error())
			return
		}
		if st := lookupOrRestore(req.SessionID); st != nil {
			refreshSessionLocked(st)
		}
		sendJSON(w, 200, map[string]any{"taskID": req.TaskID, "requestID": req.RequestID, "turn": req.Turn, "state": rec.State, "outcome": rec.Outcome, "session": req.SessionID})
	})

	mux.HandleFunc("GET /pocket/permissions", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil {
			fail(w, 503, "Preview mode: no runtime connected")
			return
		}
		id := r.URL.Query().Get("session")
		if !permissionSessionRegistered(id) {
			fail(w, 404, "session is not registered in this OpenPocket journal")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if e := rt.verifySessionLocation(ctx, id); e != nil {
			fail(w, 502, "runtime session location mismatch: "+e.Error())
			return
		}
		p, e := path(id, "/permission")
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
		var out struct {
			Data []map[string]any `json:"data"`
		}
		if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
			fail(w, 502, e.Error())
			return
		}
		if out.Data == nil {
			out.Data = []map[string]any{}
		}
		sendJSON(w, 200, map[string]any{"permissions": out.Data})
	})
	mux.HandleFunc("POST /pocket/permission/reply", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil {
			fail(w, 503, "Preview mode: no runtime connected")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct {
			Session, RequestID, Decision, Message string
		}
		if e := decodeRequest(w, r, 4096, &in); e != nil {
			fail(w, 400, "invalid request")
			return
		}
		decision := in.Decision
		switch decision {
		case "approve":
			decision = "once"
		case "deny":
			decision = "reject"
		case "once", "reject":
		default:
			fail(w, 400, "decision must be approve(once) or deny(reject); no implicit or permanent approval")
			return
		}
		if !validClientRequestID.MatchString(in.RequestID) {
			fail(w, 400, "invalid requestID")
			return
		}
		if !permissionSessionRegistered(in.Session) {
			fail(w, 404, "session is not registered in this OpenPocket journal")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if e := rt.verifySessionLocation(ctx, in.Session); e != nil {
			fail(w, 502, "runtime session location mismatch: "+e.Error())
			return
		}
		p, e := path(in.Session, "/permission/"+in.RequestID+"/reply")
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
		payload := map[string]string{"decision": decision}
		if in.Message != "" {
			payload["message"] = in.Message
		}
		perms, e := pendingPerms(ctx, in.Session)
		if e != nil {
			fail(w, 502, "permission list failed: "+e.Error())
			return
		}
		bound := false
		for _, perm := range perms {
			if perm["id"] == in.RequestID {
				bound = true
				break
			}
		}
		if !bound {
			fail(w, 404, "permission request does not belong to this session")
			return
		}
		if e = rt.call(ctx, "POST", p, payload, nil); e != nil {
			fail(w, 502, e.Error())
			return
		}
		// The reply has already been delivered; never resend it. Determine the
		// remaining permission set BEFORE any timeline reconciliation, so a
		// stale idle/succeeded event cannot persist a terminal state while
		// another approval is still pending.
		remaining, e := pendingPerms(ctx, in.Session)
		if e != nil {
			fail(w, 502, "permission list failed after reply; state uncertain: "+e.Error())
			return
		}
		snap := store.snapshot()
		reqID := activeRequestForSession(snap, in.Session)
		req := snap.Requests[reqID]
		if req == nil {
			sendJSON(w, 200, map[string]any{"state": "reply sent", "decision": decision})
			return
		}
		if len(remaining) > 0 && !isTerminalState(req.State) {
			if req.State != TaskAwaitingPermission {
				if se := setTaskState(reqID, TaskAwaitingPermission, "", "", ""); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
			}
			if st := lookupOrRestore(in.Session); st != nil {
				refreshSessionLocked(st)
			}
			sendJSON(w, 200, map[string]any{"state": TaskAwaitingPermission, "decision": decision, "requestID": reqID, "awaitingPermission": true})
			return
		}
		ms, e := rt.messagesThrough(ctx, req.SessionID, req.Checkpoint, req.AdmissionID, 12)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		rec, e := reconcileAndPersist(reqID, ms)
		if e != nil {
			fail(w, 502, "state not persisted: "+e.Error())
			return
		}
		if st := lookupOrRestore(in.Session); st != nil {
			refreshSessionLocked(st)
		}
		sendJSON(w, 200, map[string]any{"state": rec.State, "decision": decision, "requestID": reqID, "awaitingPermission": rec.State == TaskAwaitingPermission})
	})

	mux.HandleFunc("GET /pocket/providers", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		out := make([]map[string]any, 0, len(providers))
		for _, p := range providers {
			out = append(out, map[string]any{
				"id":        p.ID,
				"provider":  p.Provider,
				"endpoint":  p.Endpoint,
				"model":     p.Model,
				"hasAuth":   p.Auth != "",
				"createdAt": p.CreatedAt,
			})
		}
		mu.Unlock()
		sendJSON(w, 200, map[string]any{"providers": out})
	})

	mux.HandleFunc("POST /pocket/providers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
			Endpoint string `json:"endpoint"`
			Model    string `json:"model"`
			Auth     string `json:"auth"`
		}
		if decodeRequest(w, r, 4096, &in) != nil {
			fail(w, 400, "invalid request")
			return
		}
		if in.Provider == "" || in.Endpoint == "" {
			fail(w, 400, "provider and endpoint required")
			return
		}
		if !strings.HasPrefix(in.Endpoint, "https://") {
			fail(w, 400, "endpoint must use https")
			return
		}
		mu.Lock()
		id := ""
		for _, p := range providers {
			if p.Provider == in.Provider && p.Endpoint == in.Endpoint {
				id = p.ID
				break
			}
		}
		now := time.Now().UTC().Format(time.RFC3339)
		if id == "" {
			id = fmt.Sprintf("pv-%d", nextProviderID)
			nextProviderID++
		}
		providers[id] = &ProviderConfig{
			ID:        id,
			Provider:  in.Provider,
			Endpoint:  strings.TrimRight(in.Endpoint, "/"),
			Model:     in.Model,
			Auth:      in.Auth,
			CreatedAt: now,
		}
		mu.Unlock()
		if e := saveProviders(rt.Repo); e != nil {
			log.Printf("OpenPocket provider save failed: %v", e)
		}
		sendJSON(w, 200, map[string]any{"id": id})
	})

	mux.HandleFunc("DELETE /pocket/providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			fail(w, 400, "provider id required")
			return
		}
		mu.Lock()
		_, ok := providers[id]
		delete(providers, id)
		mu.Unlock()
		if !ok {
			fail(w, 404, "provider not found")
			return
		}
		if e := saveProviders(rt.Repo); e != nil {
			log.Printf("OpenPocket provider save failed: %v", e)
		}
		sendJSON(w, 200, map[string]any{"revoked": id})
	})

	mux.HandleFunc("GET /pocket/providers", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		out := make([]map[string]any, 0, len(providers))
		for _, p := range providers {
			out = append(out, map[string]any{
				"id":        p.ID,
				"provider":  p.Provider,
				"endpoint":  p.Endpoint,
				"model":     p.Model,
				"hasAuth":   p.Auth != "",
				"createdAt": p.CreatedAt,
			})
		}
		mu.Unlock()
		sendJSON(w, 200, map[string]any{"providers": out})
	})

	mux.HandleFunc("GET /pocket/providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			fail(w, 400, "provider id required")
			return
		}
		mu.Lock()
		p := providers[id]
		mu.Unlock()
		if p == nil {
			fail(w, 404, "provider not found")
			return
		}
		sendJSON(w, 200, map[string]any{
			"id":        p.ID,
			"provider":  p.Provider,
			"endpoint":  p.Endpoint,
			"model":     p.Model,
			"hasAuth":   p.Auth != "",
			"createdAt": p.CreatedAt,
		})
	})

	mux.HandleFunc("POST /pocket/providers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
			Endpoint string `json:"endpoint"`
			Model    string `json:"model"`
			Auth     string `json:"auth"`
		}
		if decodeRequest(w, r, 4096, &in) != nil {
			fail(w, 400, "invalid request")
			return
		}
		if in.Provider == "" || in.Endpoint == "" {
			fail(w, 400, "provider and endpoint required")
			return
		}
		if !strings.HasPrefix(in.Endpoint, "https://") {
			fail(w, 400, "endpoint must use https")
			return
		}
		mu.Lock()
		id := ""
		for _, p := range providers {
			if p.Provider == in.Provider && p.Endpoint == in.Endpoint {
				id = p.ID
				break
			}
		}
		now := time.Now().UTC().Format(time.RFC3339)
		if id == "" {
			id = fmt.Sprintf("pv-%d", nextProviderID)
			nextProviderID++
		}
		providers[id] = &ProviderConfig{
			ID:        id,
			Provider:  in.Provider,
			Endpoint:  strings.TrimRight(in.Endpoint, "/"),
			Model:     in.Model,
			Auth:      in.Auth,
			CreatedAt: now,
		}
		mu.Unlock()
		if e := saveProviders(rt.Repo); e != nil {
			log.Printf("OpenPocket provider save failed: %v", e)
		}
		sendJSON(w, 200, map[string]any{"id": id})
	})

	mux.HandleFunc("GET /pocket/providers/{id}/models", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			fail(w, 400, "provider id required")
			return
		}
		mu.Lock()
		p := providers[id]
		mu.Unlock()
		if p == nil {
			fail(w, 404, "provider not found")
			return
		}
		if p.Auth == "" || p.Endpoint == "" {
			sendJSON(w, 200, map[string]any{"models": []any{}})
			return
		}
		if rt == nil {
			sendJSON(w, 200, map[string]any{"models": []any{}})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		var out struct {
			Data []Model `json:"data"`
		}
		if e := rt.call(ctx, "GET", "/api/model", nil, &out); e != nil {
			sendJSON(w, 200, map[string]any{"models": []any{}})
			return
		}
		models := make([]map[string]any, 0, len(out.Data))
		for _, m := range out.Data {
			models = append(models, map[string]any{"id": m.ID, "provider": m.Provider, "name": m.Name, "enabled": m.Enabled, "status": m.Status})
		}
		sendJSON(w, 200, map[string]any{"models": models})
	})

	mux.HandleFunc("GET /pocket/settings", func(w http.ResponseWriter, r *http.Request) {
		endpoint := ""
		hasAuth := false
		journal := ""
		if rt != nil {
			endpoint = rt.Base
			hasAuth = rt.Auth != ""
			journal = rt.Journal
		}
		mu.Lock()
		provList := make([]map[string]any, 0, len(providers))
		for _, p := range providers {
			provList = append(provList, map[string]any{
				"id":        p.ID,
				"provider":  p.Provider,
				"endpoint":  p.Endpoint,
				"model":     p.Model,
				"hasAuth":   p.Auth != "",
				"createdAt": p.CreatedAt,
			})
		}
		mu.Unlock()
		sendJSON(w, 200, map[string]any{
			"live":       rt != nil,
			"provider":   map[string]any{"configured": rt != nil && rt.Base != "" && providerHasAuth(), "endpoint": endpoint, "hasAuth": hasAuth},
			"providers":  provList,
			"journal":    journal,
		})
	})

	mux.HandleFunc("POST /pocket/stop", func(w http.ResponseWriter, r *http.Request) {
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Session string }
		if decodeRequest(w, r, 4096, &in) != nil {
			fail(w, 400, "invalid request")
			return
		}
		st := lookupOrRestore(in.Session)
		if rt == nil || st == nil || st.requestID == "" {
			fail(w, 404, "unknown session")
			return
		}
		if !st.mu.TryLock() {
			fail(w, 409, "session busy; retry stop manually")
			return
		}
		defer st.mu.Unlock()
		if e := setTaskState(st.requestID, TaskStopRequested, "", "", ""); e != nil {
			fail(w, 503, "stop intent not persisted; no interrupt sent: "+e.Error())
			return
		}
		p, e := path(in.Session, "/interrupt")
		var ack struct {
			Interrupted *bool `json:"interrupted"`
		}
		if e == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			e = rt.call(ctx, "POST", p, map[string]any{}, &ack)
		}
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		if ack.Interrupted == nil {
			fail(w, 502, "runtime interrupt ack missing boolean interrupted")
			return
		}
		sendJSON(w, 200, map[string]any{"state": "stop requested", "interrupted": *ack.Interrupted, "requestID": st.requestID})
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		host, _, e := net.SplitHostPort(r.Host)
		if e != nil {
			host = r.Host
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			fail(w, 403, "loopback only")
			return
		}
		if origin := r.Header.Get("Origin"); (origin != "" && origin != "http://"+r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			fail(w, 403, "origin rejected")
			return
		}
		if r.URL.Path == "/pocket" || strings.HasPrefix(r.URL.Path, "/pocket/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		mux.ServeHTTP(w, r)
	})
}

func reqIDOf(st *session) string { return st.requestID }

// repairDanglingPrepared handles requests left in `prepared` by the earlier
// reserve-before-lookup bug. They were never submitted; they are explicitly
// marked failed and never replayed.
func repairDanglingPrepared(store *JournalStore) error {
	return store.update(func(j *Journal) error {
		changed := false
		now := time.Now().UTC().Format(time.RFC3339Nano)
		for _, r := range j.Requests {
			if r.State != TaskPrepared || r.SessionID != "" || r.AdmissionID != "" || r.ExpectedAdmissionID == "" {
				continue
			}
			r.State = TaskFailed
			r.Terminal = true
			r.Error = "prepared request was never submitted; marked failed, no automatic resend"
			r.UpdatedAt = now
			if t := j.Tasks[r.TaskID]; t != nil {
				t.State, t.Error, t.UpdatedAt = r.State, r.Error, now
			}
			changed = true
		}
		_ = changed
		return nil
	})
}

func providersPath(repo string) string {
	return filepath.Join(repo, ".gate-a1", "providers.json")
}

func loadProviders(repo string) {
	if repo == "" {
		return
	}
	p := providersPath(repo)
	data, e := os.ReadFile(p)
	if e != nil {
		return
	}
	var list []*ProviderConfig
	if e := json.Unmarshal(data, &list); e != nil {
		log.Printf("OpenPocket provider load failed: %v", e)
		return
	}
	providersMu.Lock()
	for _, p := range list {
		providers[p.ID] = p
		if p.ID != "" {
			n := 0
			fmt.Sscanf(p.ID, "pv-%d", &n)
			if n >= nextProviderID {
				nextProviderID = n + 1
			}
		}
	}
	providersMu.Unlock()
}

func saveProviders(repo string) error {
	if repo == "" {
		return nil
	}
	providersMu.Lock()
	list := make([]*ProviderConfig, 0, len(providers))
	for _, p := range providers {
		list = append(list, p)
	}
	providersMu.Unlock()
	data, e := json.MarshalIndent(list, "", "  ")
	if e != nil {
		return e
	}
	dir := filepath.Join(repo, ".gate-a1")
	if e := os.MkdirAll(dir, 0o700); e != nil {
		return e
	}
	return os.WriteFile(providersPath(repo), data, 0o600)
}

func providerHasAuth() bool {
	providersMu.Lock()
	defer providersMu.Unlock()
	for _, p := range providers {
		if p.Auth != "" {
			return true
		}
	}
	return false
}
