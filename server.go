package main

import (
	"bytes"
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
	agent     string
	pending   bool
	before    string
	admission string
	taskID    string
	requestID string
	turn      int
	idleTimer *time.Timer
	idleGeneration int64
}

// ProviderConfig is the product-facing BYOK endpoint/model/credential store.
// Bridge->Runtime auth (rt.Auth) is separate and never exposed here.
type ProviderConfig struct {
	ID       string `json:"id"`
	Provider string `json:"provider"` // e.g. "openrouter"
	Endpoint string `json:"endpoint"` // base URL, https only
	Model    string `json:"model"`    // selected model id
	// Auth is held in memory only for the current process. It is intentionally
	// excluded from JSON persistence so bearer tokens are never written to
	// workspace .gate-a1/providers.json in plaintext.
	Auth      string `json:"-"` // bearer token, never persisted
	CreatedAt string `json:"createdAt"`
}

var validClientRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// M03 task lifecycle timeouts (R17 FINAL FIX §07-M03):
//   firstTokenTimeout 90s — ordinary chat first-token deadline
//   idleTimeout        60s — task-level idle deadline after TaskRunning
//   absoluteTimeout    300s — hard deadline for the whole request
const (
	firstTokenTimeout = 90 * time.Second
	idleTimeout       = 60 * time.Second
	absoluteTimeout   = 300 * time.Second
)

// providersMu guards the in-memory provider BYOK store.
var providersMu sync.Mutex
var providers map[string]*ProviderConfig
var nextProviderID int

// providerMigration records whether a legacy plaintext credential found on
// disk was actually rewritten. It is never set to complete until the atomic
// save succeeds; when it fails, provider data endpoints fail closed (503)
// instead of pretending the migration worked.
var providerMigrationMu sync.Mutex
var providerMigrationStatus = "not_run" // not_run | none | complete | failed
var providerMigrationDetail string

func setProviderMigration(status, detail string) {
	providerMigrationMu.Lock()
	providerMigrationStatus, providerMigrationDetail = status, detail
	providerMigrationMu.Unlock()
}

func providerMigration() (string, string) {
	providerMigrationMu.Lock()
	defer providerMigrationMu.Unlock()
	return providerMigrationStatus, providerMigrationDetail
}

func providerDataUsable() bool {
	status, _ := providerMigration()
	return status != "failed"
}

// legacyProviderConfig mirrors the on-disk shape used before RG-336-01,
// including the legacy plaintext "auth" field so it can be detected and
// scrubbed on load. ProviderConfig.Auth uses json:"-" so it would never
// be populated by json.Unmarshal alone.
type legacyProviderConfig struct {
	ID        string `json:"id"`
	Provider  string `json:"provider"`
	Endpoint  string `json:"endpoint"`
	Model     string `json:"model"`
	Auth      string `json:"auth"` // legacy plaintext bearer token
	CreatedAt string `json:"createdAt"`
}

func newClientRequestID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "task-" + hex.EncodeToString([]byte(time.Now().Format("20060102150405.000000000")))
	}
	return "task-" + hex.EncodeToString(b)
}

// payloadHash binds a submission to its request, task, target session and turn.
// A second turn with a new request ID therefore never collides with the first.
func payloadHash(reqID, text, intent, workspace, taskID, targetSession string, turn int, requested string) string {
	// An empty requested key preserves the legacy hash semantics; a canonical
	// providerID/modelID choice is bound to the idempotency identity so a
	// reused requestID cannot silently change the routed model.
	parts := []string{reqID, taskID, targetSession, fmt.Sprintf("%d", turn), text, intent, workspace}
	if requested != "" {
		parts = append(parts, requested)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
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

	// Persist provider configs across restarts. A failed legacy-credential
	// rewrite is recorded, never reported as complete; provider data endpoints
	// below fail closed while the on-disk plaintext remains.
	if rt != nil && rt.Repo != "" {
		if e := loadProviders(rt.Repo); e != nil {
			log.Printf("OpenPocket provider data disabled until legacy credential migration succeeds: %v", e)
		}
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
			agent:     req.AgentID,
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
			// R34-09: the terminal outcome is recorded once, from the durable
			// journal transition, so a later stale timeline cannot rewrite it.
			if r.Terminal {
				RecordIdentity(EventTaskTerminal, reqID, r.TaskID, r.SessionID, r.Turn, 1, 0, "",
					"JOURNAL", "terminal "+state, r.ProviderID, r.ModelID, r.AgentID, r.AdmissionID, outcome)
			}
			if t := j.Tasks[r.TaskID]; t != nil {
				t.State, t.Outcome, t.Error, t.Checkpoint = state, outcome, errText, r.Checkpoint
				t.UpdatedAt = r.UpdatedAt
			}
			return nil
		})
	}


	refreshIdleTimer := func(st *session) {
		if st == nil { return }
		// Caller must hold st.mu (see /pocket/send which holds the session lock).
		// Capture an immutable generation + requestID/taskID at creation time so a
		// stale callback from a previous timer cannot mark a newer request as
		// TaskFailed (R181 timer identity race).
		if st.idleTimer != nil {
			st.idleTimer.Stop()
			st.idleTimer = nil
		}
		st.idleGeneration++
		gen := st.idleGeneration
		reqID := st.requestID
		taskID := st.taskID
		st.idleTimer = time.AfterFunc(idleTimeout, func() {
			if store == nil { return }
			st.mu.Lock()
			curGen := st.idleGeneration
			curReqID := st.requestID
			curTaskID := st.taskID
			st.mu.Unlock()
			if gen != curGen || reqID != curReqID || taskID != curTaskID { return }
			if curReqID == "" { return }
			if e := setTaskState(curReqID, TaskFailed, "", "", "idle timeout: no terminal runtime message within "+idleTimeout.String()); e != nil {
				log.Printf("OpenPocket idle timer failed to persist TaskFailed for %s: %v", curReqID, e)
				return
			}
			RecordIdentity(EventTaskTerminal, curReqID, curTaskID, "", 0, 1, 0, "", "JOURNAL", "task failed: idle timeout", "", "", "", "", "")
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
		// R33.8 UAT: report OBSERVED health, not config presence. live/mode are
		// kept for backward compatibility but never mean turn readiness.

		h := buildHealthSnapshot(r, rt, store)
		sendJSON(w, 200, map[string]any{
			"live":                         rt != nil,
			"mode":                         map[bool]string{true: "runtime", false: "demo"}[rt != nil],
			"journal":                      jmode,
			"tasks":                        tasks,
			"requests":                     requests,
			"snapshot_generation":          h.SnapshotGeneration,
			"last_probe_at":                h.LastProbeAt,
			"binary_packaged_sha":          h.BinaryPackagedSHA,
			"binary_version_observed":      h.BinaryVersionObserved,
			"runtime_process_state":        string(h.RuntimeProcessState),
			"runtime_pid":                  h.RuntimePID,
			"runtime_port_state":           string(h.RuntimePortState),
			"runtime_auth_state":           string(h.RuntimeAuthState),
			"bridge_process_state":         string(h.BridgeProcessState),
			"bridge_port_state":            string(h.BridgePortState),
			"bridge_auth_state":            string(h.BridgeAuthState),
			"journal_state":                h.JournalState,
			"catalog_state":                h.CatalogState,
			"catalog_model_count":          h.CatalogModelCount,
			"eligible_model_count":         h.EligibleModelCount,
			"provider_authorization_state": string(h.ProviderAuthorizationState),
			"last_turn_state":              h.LastTurnState,
			"last_error_code":              h.LastErrorCode,
			"last_error_stage":             h.LastErrorStage,
			"ready_for_submission":         h.ReadyForSubmission,
		})
	})

	// R33.8 P0-10: redacted diagnostic bundle export. The Android host reads
	// this loopback-authenticated endpoint and shares the resulting bytes via
	// SAF to a user-chosen location. Content is identity/error-codes only.
	mux.HandleFunc("GET /pocket/diagnostics", func(w http.ResponseWriter, r *http.Request) {
		authenticated, probedModels, detail := probeRuntimeAuth(r.Context(), rt)
		catalogCount := len(probedModels)
		catalogAvailable := authenticated && catalogCount > 0
		health := map[string]any{
			"live":                  rt != nil,
			"runtime_authenticated": authenticated,
			"catalog_model_count":   catalogCount,
			"catalog_available":     catalogAvailable,
			"runtime_status_detail": redactDetail(detail),
			"last_probe_at":         time.Now().UTC().Format(time.RFC3339Nano),
			"provider_authorized":   false,
			"model_turn_verified":   false,
		}
		files := buildDiagnosticBundle(rt, health, store)
		var buf bytes.Buffer
		sha, e := writeDiagnosticZip(&buf, files)
		if e != nil {
			fail(w, 500, "diagnostic bundle failed: "+e.Error())
			return
		}
		name := "OpenPocket-Diagnostics-" + time.Now().UTC().Format("20060102-150405") + ".zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename="+name)
		w.Header().Set("X-Diagnostic-SHA256", sha)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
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
			RequestedModel                                 string `json:"requestedModel"`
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
		Record(EventBridgeReceived, reqID, taskID, in.Session, turn, 1, 0, "", "BRIDGE", "send accepted for routing")
		hash := payloadHash(reqID, in.Text, in.Intent, workspace, taskID, in.Session, turn, in.RequestedModel)
		expected := "msg_a3_" + hash[:32]

		// Idempotent replay is handled before any reservation or session lookup.
		if old := snap.Requests[reqID]; old != nil {
			if old.PayloadHash != "" && old.PayloadHash != hash {
				fail(w, 409, "clientRequestID reused for a different payload")
				return
			}
			sendJSON(w, 200, map[string]any{"taskID": old.TaskID, "requestID": old.RequestID, "session": old.SessionID, "turn": old.Turn, "admission": old.AdmissionID, "delivery": old.Delivery, "state": old.State, "providerID": old.ProviderID, "modelID": old.ModelID, "reused": true})
			return
		}

		// Bounded request lifecycle per R17 FINAL FIX:
		//   - first-token deadline 90s (ordinary chat)
		//   - absolute deadline 300s
		// No automatic resend; terminal failure/cancel visible and durable.
		ctx, cancel := context.WithTimeout(r.Context(), 300*time.Second)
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
			sendJSON(w, 200, map[string]any{"taskID": existing.TaskID, "requestID": existing.RequestID, "session": existing.SessionID, "turn": existing.Turn, "admission": existing.AdmissionID, "delivery": existing.Delivery, "state": existing.State, "providerID": existing.ProviderID, "modelID": existing.ModelID, "reused": true})
			return
		}
		ms, e := rt.models(ctx)
		if e != nil {
			Record(EventRouterRejected, reqID, taskID, in.Session, turn, 1, 0, "catalog_unavailable", "ROUTER", "runtime catalog read failed")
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
		// An explicit canonical model key is authoritative. An empty key keeps
		// automatic routing. A non-compliant explicit choice refuses here — no
		// session and no prompt are created.
		m, refusal := chooseTaskReason(ms, sticky, in.Intent, in.RequestedModel, false)
		if m == nil {
			code := string(refusal)
			if code == "" {
				code = "no_eligible_model"
			}
			detail := "no verified zero-price model in catalog"
			if refusal == RouteWebSearchUnavailable {
				detail = "web search is not authorized for this workspace; no search provider, cost proof or reachability was observed"
			} else if refusal == RouteUnknownIntent {
				detail = "unknown work intent"
			} else if in.RequestedModel != "" {
				detail = "requested model is not an eligible, intent-compatible model"
			}
			Record(EventRouterRejected, reqID, taskID, in.Session, turn, 1, 0, code, "ROUTER", detail)
			if se := setTaskState(reqID, TaskFailed, "", "", code); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			fail(w, 503, detail)
			return
		}
		agent := agentForIntent(in.Intent)
		RecordIdentity(EventRouterAccepted, reqID, taskID, in.Session, turn, 1, 0, "", "ROUTER",
			"selected "+m.Provider+"/"+m.ID+" agent="+agent, m.Provider, m.ID, agent, "", "")
		// Verify the required agent is registered with the runtime before
		// creating any session. An unregistered agent means this intent cannot
		// be fulfilled — refuse before any session or prompt is created.
		// No 404 fallback: registry must expose an exact visible primary
		// agent matching the required intent agent; hidden/subagent/unknown
		// are all rejected.
		if st != nil && (st.agent == "" || st.agent != agent) {
			if se := setTaskState(reqID, TaskFailed, "", "", "session agent mismatch"); se != nil {
				fail(w, 502, "state not persisted: "+se.Error())
				return
			}
			fail(w, 409, "session agent mismatch; start a new session")
			return
		}
		if st == nil {
			agentRows, _, registryErr := rt.agents(ctx)
			allowed := false
			if registryErr == nil {
				for _, a := range agentRows {
					if a.ID == agent && !a.Hidden && a.Mode == "primary" {
						allowed = true
						break
					}
				}
			}
			if !allowed {
				if se := setTaskState(reqID, TaskFailed, "", "", "agent unavailable"); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 503, "agent unavailable")
				return
			}
		}
		if err := store.update(func(j *Journal) error {
			r := j.Requests[reqID]
			if r == nil {
				return errors.New("routing request missing")
			}
			r.ProviderID, r.ModelID, r.AgentID = m.Provider, m.ID, agent
			return nil
		}); err != nil {
			fail(w, 502, "routing identity not persisted")
			return
		}
		var selectedAgent string
		id := in.Session
		if st == nil {
			id, selectedAgent, e = rt.create(ctx, agent, *m)
			if e != nil {
				if se := setTaskState(reqID, TaskFailed, "", "", e.Error()); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 502, e.Error())
				return
			}
			if selectedAgent != "" && selectedAgent != agent {
				if se := setTaskState(reqID, TaskFailed, "", "", "runtime selected different agent "+selectedAgent); se != nil {
					fail(w, 502, "state not persisted: "+se.Error())
					return
				}
				fail(w, 502, "runtime selected different agent")
				return
			}
			Record(EventSessionCreated, reqID, taskID, id, turn, 1, 0, "", "RUNTIME", "session created")
			st = &session{model: m.key(), agent: agent, taskID: taskID, requestID: reqID, turn: turn}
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
		Record(EventTurnSubmitted, reqID, taskID, id, turn, 1, 0, "", "RUNTIME", "prompt submitted")
		// First-token deadline: 90s for the admission/submission phase;
		// absolute handler deadline is 300s. If the runtime does not answer
		// within 90s, report terminal failure instead of hanging forever.
		firstTokenCtx, cancelFirstToken := context.WithTimeout(ctx, 90*time.Second)
		defer cancelFirstToken()
		admission, e := rt.promptWithID(firstTokenCtx, id, in.Text, expected)
		if e != nil {
			Record(EventRuntimeFailure, reqID, taskID, id, turn, 1, 0, "admission_failed", "RUNTIME", redactDetail(e.Error()))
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
		// M03: admit → running transition. Start the idle timer so a task that
		// never receives a terminal runtime message is not left pending forever.
		if e = setTaskState(reqID, TaskRunning, "", st.before, ""); e != nil {
			sendJSON(w, 502, map[string]string{"error": "running state not persisted: " + e.Error(), "session": id, "admission": admission.ID, "state": TaskUnknown})
			return
		}
		refreshIdleTimer(st)
		RecordIdentity(EventRuntimeAdmission, reqID, taskID, id, turn, 1, 200, "", "RUNTIME",
			"admission "+admission.ID, m.Provider, m.ID, agent, admission.ID, "")
		Record(EventJournalUpdated, reqID, taskID, id, turn, 1, 0, "", "JOURNAL", "task admitted and persisted")
		sendJSON(w, 200, map[string]any{"taskID": taskID, "requestID": reqID, "session": id, "turn": turn, "admission": admission.ID, "delivery": admission.Delivery, "state": TaskRunning, "providerID": m.Provider, "modelID": m.ID})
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
		// R34-06 F06A: a confirmed terminal result is durable truth. Any stale or
		// contradictory runtime timeline is ignored rather than allowed to move
		// one terminal state to another (which would also 502 on an invalid
		// transition). The observation is discarded, not persisted.
		if req.Terminal {
			return ReconcileResult{State: req.State, Outcome: req.Outcome, Checkpoint: req.Checkpoint, Error: req.Error, Pending: false}, nil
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
		// NOTE: do NOT refresh idle timer on /pocket/messages poll — only actual task
		// activity (/pocket/send) resets the idle timer. Polling for status must not
		// keep a stalled task alive indefinitely.
		_ = pending
		outcome := rec.Outcome
		if outcome == "" {
			outcome = "unknown"
		}
		sendJSON(w, 200, map[string]any{"messages": ms, "pending": pending, "outcome": outcome,
			"task": map[string]any{"taskID": req.TaskID, "requestID": req.RequestID, "state": rec.State, "outcome": rec.Outcome, "turn": req.Turn, "providerID": req.ProviderID, "modelID": req.ModelID, "awaitingPermission": rec.State == TaskAwaitingPermission}})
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
		sendJSON(w, 200, map[string]any{"taskID": req.TaskID, "requestID": req.RequestID, "turn": req.Turn, "state": rec.State, "outcome": rec.Outcome, "session": req.SessionID, "providerID": req.ProviderID, "modelID": req.ModelID})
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
		if !providerDataUsable() {
			_, detail := providerMigration()
			fail(w, 503, "provider data unavailable: "+detail)
			return
		}
		providersMu.Lock()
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
		providersMu.Unlock()
		sendJSON(w, 200, map[string]any{"providers": out})
	})

	// POST /pocket/providers is intentionally disabled: OpenCode is the sole
	// provider authority; arbitrary BYOK endpoint/credential registration is not
	// supported. See RG-335-01.
	mux.HandleFunc("POST /pocket/providers", func(w http.ResponseWriter, r *http.Request) {
		fail(w, 403, "provider registration disabled: OpenCode is the sole provider authority")
	})

	// DELETE /pocket/providers/{id} is intentionally disabled for the same reason.
	mux.HandleFunc("DELETE /pocket/providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		fail(w, 403, "provider revocation disabled: OpenCode is the sole provider authority")
	})

	mux.HandleFunc("GET /pocket/providers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !providerDataUsable() {
			_, detail := providerMigration()
			fail(w, 503, "provider data unavailable: "+detail)
			return
		}
		id := r.PathValue("id")
		if id == "" {
			fail(w, 400, "provider id required")
			return
		}
		providersMu.Lock()
		p := providers[id]
		providersMu.Unlock()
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

	mux.HandleFunc("GET /pocket/providers/{id}/models", func(w http.ResponseWriter, r *http.Request) {
		if !providerDataUsable() {
			_, detail := providerMigration()
			fail(w, 503, "provider data unavailable: "+detail)
			return
		}
		id := r.PathValue("id")
		if id == "" {
			fail(w, 400, "provider id required")
			return
		}
		providersMu.Lock()
		p := providers[id]
		providersMu.Unlock()
		if p == nil {
			fail(w, 404, "provider not found")
			return
		}
		if rt == nil || rt.Client == nil {
			sendJSON(w, 200, map[string]any{"models": []any{}, "configured": false, "available": false, "reason": "runtime not live"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		models, e := rt.models(ctx)
		if e != nil {
			fail(w, 502, "runtime catalog unavailable: "+e.Error())
			return
		}
		// A legacy record is only a filter over the native catalog: both the
		// provider ID and the model ID must match, so the same model ID served
		// by two providers is never conflated.
		filtered := make([]map[string]any, 0, len(models))
		for _, m := range models {
			if m.ID != p.Model || m.Provider != p.Provider {
				continue
			}
			filtered = append(filtered, map[string]any{"id": m.ID, "provider": m.Provider, "name": m.Name, "enabled": m.Enabled, "status": m.Status})
		}
		if len(filtered) == 0 {
			sendJSON(w, 200, map[string]any{"models": []any{}, "configured": true, "available": false, "catalog_count": len(models), "reason": "provider/model not in runtime catalog"})
			return
		}
		sendJSON(w, 200, map[string]any{"models": filtered, "configured": true, "available": true, "catalog_count": len(models)})
	})

	// R34-03: OpenCode native Device Authorization flow. These endpoints wrap the
	// pinned runtime's native OAuth integration API. The bridge never sees or
	// stores raw credential values.

	mux.HandleFunc("POST /pocket/provider/opencode/connect", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil || rt.Client == nil {
			fail(w, 503, "runtime not live")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct {
			MethodID string `json:"methodID"`
		}
		if decodeRequest(w, r, 4096, &in) != nil || in.MethodID != "device" {
			fail(w, 400, "methodID must be device")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		type timeInfo struct {
			Created int64 `json:"created"`
			Expires int64 `json:"expires"`
		}
		var out struct {
			Data struct {
				AttemptID   string `json:"attemptID"`
				URL         string `json:"url"`
				Instructions string `json:"instructions"`
				Mode        string `json:"mode"`
				Paste       bool   `json:"paste"`
				Time        timeInfo `json:"time"`
			} `json:"data"`
		}
		if e := rt.call(ctx, "POST", "/api/integration/opencode/connect/oauth", map[string]any{"methodID": "device", "answer": map[string]string{"server": "https://opencode.ai/console"}}, &out); e != nil {
			fail(w, 502, "runtime connect failed: "+e.Error())
			return
		}
		sendJSON(w, 200, map[string]any{"attemptID": out.Data.AttemptID, "url": out.Data.URL, "instructions": out.Data.Instructions, "mode": out.Data.Mode, "paste": out.Data.Paste, "expires": out.Data.Time.Expires, "created": out.Data.Time.Created})
	})

	mux.HandleFunc("GET /pocket/provider/opencode/connect/status", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil || rt.Client == nil {
			fail(w, 503, "runtime not live")
			return
		}
		attemptID := r.URL.Query().Get("attemptID")
		if attemptID == "" {
			fail(w, 400, "attemptID required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		var out struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if e := rt.call(ctx, "GET", "/api/integration/opencode/connect/oauth/"+attemptID, nil, &out); e != nil {
			fail(w, 502, "runtime status check failed: "+e.Error())
			return
		}
		sendJSON(w, 200, map[string]any{"attemptID": attemptID, "status": out.Data.Status})
	})

	mux.HandleFunc("POST /pocket/provider/opencode/connect/cancel", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil || rt.Client == nil {
			fail(w, 503, "runtime not live")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct {
			AttemptID string `json:"attemptID"`
		}
		if decodeRequest(w, r, 4096, &in) != nil || in.AttemptID == "" {
			fail(w, 400, "attemptID required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if e := rt.call(ctx, "DELETE", "/api/integration/opencode/connect/oauth/"+in.AttemptID, nil, nil); e != nil {
			fail(w, 502, "runtime connect cancel failed: "+e.Error())
			return
		}
		sendJSON(w, 200, map[string]any{"attemptID": in.AttemptID, "status": "cancelled"})
	})

	// R34-03: finish the device flow. The bridge only relays the attempt id; the
	// credential itself stays inside the runtime's private HOME and is never
	// read, logged or exported here.
	mux.HandleFunc("POST /pocket/provider/opencode/connect/complete", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil || rt.Client == nil {
			fail(w, 503, "runtime not live")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct {
			AttemptID string `json:"attemptID"`
		}
		if decodeRequest(w, r, 4096, &in) != nil || in.AttemptID == "" {
			fail(w, 400, "attemptID required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		var out struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if e := rt.call(ctx, "POST", "/api/integration/opencode/connect/oauth/"+in.AttemptID+"/complete", map[string]any{}, &out); e != nil {
			fail(w, 502, "runtime connect complete failed: "+e.Error())
			return
		}
		// After a completed authorization, re-read the native registries so the
		// UI reports the observed post-login state instead of a cached one.
		integrations, integErr := rt.integrations(ctx)
		models, modelErr := rt.models(ctx)
		connectionPresent := false
		for _, it := range integrations {
			if it.ConnectionPresent {
				connectionPresent = true
				break
			}
		}
		eligibleCount := 0
		for _, m := range models {
			if eligible(m) {
				eligibleCount++
			}
		}
		resp := map[string]any{
			"attemptID":                   in.AttemptID,
			"status":                      out.Data.Status,
			"provider_connection_present": connectionPresent,
			"catalog_model_count":         len(models),
			"eligible_model_count":        eligibleCount,
			// Login success and inference success are separate observations.
			"model_turn_verified": false,
		}
		if integErr != nil {
			resp["integrations_error"] = integErr.Error()
		}
		if modelErr != nil {
			resp["catalog_error"] = modelErr.Error()
		}
		sendJSON(w, 200, resp)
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
		providersMu.Lock()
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
		providersMu.Unlock()
		// These flags are observations, not configuration echoes:
		// runtime_configured only says Bridge->Runtime settings exist.
		// runtime_authenticated only becomes true after an authenticated
		// /api/model read actually succeeds.
		// catalog_available additionally requires at least one model.
		runtimeConfigured := rt != nil && rt.Base != "" && rt.Auth != ""
		h := buildHealthSnapshot(r, rt, store)
		migrationStatus, migrationDetail := providerMigration()
		sendJSON(w, 200, map[string]any{
			"live":                  rt != nil,
			"runtime_configured":    runtimeConfigured,
			"runtime_auth_state":    string(h.RuntimeAuthState),
			"runtime_port_state":    string(h.RuntimePortState),
			"runtime_authenticated": h.RuntimeAuthState == HealthReachable,
			"runtime_status_detail": h.LastErrorCode,
			"provider_authorized":   string(h.ProviderAuthorizationState),
			"catalog_state":         h.CatalogState,
			"catalog_available":     h.CatalogState == "available",
			"catalog_model_count":   h.CatalogModelCount,
			"eligible_model_count":  h.EligibleModelCount,
			"eligible_models":       h.EligibleModels,
			"model_turn_verified":   false,
			"ready_for_submission":  h.ReadyForSubmission,
			// F12: the settings view renders these as observed state. Without
			// them every row read "未觀測" even while /pocket/status reported
			// reachable, so the same snapshot is exposed on both endpoints.
			"binary_version_observed":     h.BinaryVersionObserved,
			"binary_packaged_sha":         h.BinaryPackagedSHA,
			"last_probe_at":               h.LastProbeAt,
			"bridge_process_state":        string(h.BridgeProcessState),
			"bridge_port_state":           string(h.BridgePortState),
			"bridge_auth_state":           string(h.BridgeAuthState),
			"journal_state":               h.JournalState,
			"last_error_code":             h.LastErrorCode,
			"last_error_stage":            h.LastErrorStage,
			"credential_migration":        migrationStatus,
			"credential_migration_detail": migrationDetail,
			"provider": map[string]any{
				"configured":          string(h.ProviderAuthorizationState),
				"endpoint":            endpoint,
				"hasAuth":             hasAuth,
				"connection_present":  h.ProviderConnectionPresent,
				"provider_authorized": string(h.ProviderAuthorizationState),
			},
			"agents":              h.Agents,
			"skills":              h.Skills,
			"websearch_providers": h.WebsearchProviders,
			// Per-registry observation state. "available" means a non-empty
			// directory was read; it never means the tools are authorized.
			"registry_status":             h.RegistryStatus,
			"provider_connection_present": h.ProviderConnectionPresent,
			"readiness_reason":            h.ReadinessReason,
			"providers":                   provList,
			"journal":                     journal,
		})
	})

	mux.HandleFunc("POST /pocket/stop", func(w http.ResponseWriter, r *http.Request) {
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Session, RequestID string }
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
		// R34-06 F06C: bind the stop to the active request under the session lock
		// BEFORE any interrupt. A stale or foreign requestID must not reach the
		// runtime, and a terminal request must return its durable result instead
		// of interrupting something else.
		req := store.snapshot().Requests[st.requestID]
		if req == nil || req.SessionID != in.Session {
			fail(w, 404, "unknown request")
			return
		}
		if in.RequestID != "" && req.RequestID != in.RequestID {
			fail(w, 409, "request is not the active turn")
			return
		}
		if req.Terminal {
			sendJSON(w, 200, map[string]any{"state": req.State, "requestID": req.RequestID, "outcome": req.Outcome, "reused": true})
			return
		}
		if req.State == TaskStopRequested {
			sendJSON(w, 200, map[string]any{"state": "stop requested", "requestID": req.RequestID, "reused": true})
			return
		}
		// M03: stop the idle timer — user initiated stop, no longer waiting
		// for a terminal runtime message. Prevents a spurious TaskFailed if
		// the timer fires while the stop/interrupt is in flight.
		if st.idleTimer != nil {
			st.idleTimer.Stop()
			st.idleTimer = nil
		}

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

// loadProviders loads provider metadata and removes any legacy plaintext
// credential from disk. It returns an error when a legacy credential was found
// but the sanitized file could not be written: the caller must not report the
// migration as complete in that case. In-memory Auth is never populated from
// the legacy field, so a failed save cannot cause a credential to be used.
func loadProviders(repo string) error {
	if repo == "" {
		setProviderMigration("none", "")
		return nil
	}
	p := providersPath(repo)
	data, e := os.ReadFile(p)
	if e != nil {
		if os.IsNotExist(e) {
			setProviderMigration("none", "")
			return nil
		}
		setProviderMigration("failed", "providers.json unreadable: "+e.Error())
		return e
	}
	var list []*legacyProviderConfig
	if e := json.Unmarshal(data, &list); e != nil {
		setProviderMigration("failed", "providers.json invalid: "+e.Error())
		return e
	}
	providersMu.Lock()
	legacyAuthPresent := false
	for _, lp := range list {
		if lp.Auth != "" {
			legacyAuthPresent = true
		}
		providers[lp.ID] = &ProviderConfig{
			ID:        lp.ID,
			Provider:  lp.Provider,
			Endpoint:  lp.Endpoint,
			Model:     lp.Model,
			CreatedAt: lp.CreatedAt,
		}
		if lp.ID != "" {
			n := 0
			fmt.Sscanf(lp.ID, "pv-%d", &n)
			if n >= nextProviderID {
				nextProviderID = n + 1
			}
		}
	}
	providersMu.Unlock()
	if !legacyAuthPresent {
		setProviderMigration("none", "")
		return nil
	}
	// Persist the scrubbed file atomically so legacy plaintext never persists on disk.
	if e := saveProviders(repo); e != nil {
		setProviderMigration("failed", "legacy credential scrub not persisted: "+e.Error())
		log.Printf("OpenPocket legacy credential migration save failed: %v", e)
		return e
	}
	setProviderMigration("complete", "legacy auth field removed from providers.json")
	return nil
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
	// Atomic write: temp file then rename, so a crash never leaves a partial providers.json.
	tmp := filepath.Join(dir, ".providers.json.tmp")
	if e := os.WriteFile(tmp, data, 0o600); e != nil {
		return e
	}
	return os.Rename(tmp, providersPath(repo))
}

// probeRuntimeAuth verifies Bridge->OpenCode authentication by reading the
// native catalog. A configured URL is not treated as authenticated: only a
// successful authenticated catalog read, and a non-empty catalog, are facts.
// probeRuntimeAuth performs ONE bounded authenticated catalog read and returns
// the models it observed so callers do not re-probe (RG339-05).
func probeRuntimeAuth(ctx context.Context, rt *Runtime) (authenticated bool, models []Model, detail string) {
	authenticated, models, detail, _ = probeRuntime(ctx, rt)
	return authenticated, models, detail
}

// probeRuntime is the full-fidelity probe: alongside the human-readable detail
// it reports whether the runtime ANSWERED AT ALL and whether the answer was an
// authentication refusal. F10: a 5xx or a timeout must never be reported as an
// auth rejection, and only an auth rejection should point the user at the
// credential.
func probeRuntime(ctx context.Context, rt *Runtime) (authenticated bool, models []Model, detail string, outcome ProbeOutcome) {
	if rt == nil || rt.Base == "" || rt.Client == nil {
		return false, nil, "runtime not configured", ProbeUnconfigured
	}
	probeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	ms, e := rt.models(probeCtx)
	if e != nil {
		var he *RuntimeHTTPError
		if errors.As(e, &he) {
			if he.AuthRejected() {
				return false, nil, e.Error(), ProbeAuthRejected
			}
			return false, nil, e.Error(), ProbeServerError
		}
		return false, nil, e.Error(), ProbeUnreachable
	}
	if len(ms) == 0 {
		return true, nil, "runtime catalog is empty", ProbeOK
	}
	return true, ms, "", ProbeOK
}

// ProbeOutcome classifies a bridge->runtime health probe. The zero value is
// ProbeUnknown so a caller that forgets to classify cannot claim success.
type ProbeOutcome int

const (
	ProbeUnknown ProbeOutcome = iota
	ProbeOK
	ProbeAuthRejected // 401/403: the credential was refused
	ProbeServerError  // 5xx/4xx-other: the runtime answered but is unhealthy
	ProbeUnreachable  // no HTTP answer at all: connection refused/timeout
	ProbeUnconfigured
)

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
