package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"regexp"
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
}

var validClientRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func newClientRequestID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "task-" + hex.EncodeToString([]byte(time.Now().Format("20060102150405.000000000")))
	}
	return "task-" + hex.EncodeToString(b)
}
func payloadHash(reqID, text, intent, workspace string) string {
	sum := sha256.Sum256([]byte(reqID + "\x00" + text + "\x00" + intent + "\x00" + workspace))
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

	var store *JournalStore
	if rt != nil && rt.Journal != "" {
		s, e := openJournal(rt.Journal)
		store = s
		if e != nil {
			log.Printf("OpenPocket journal unavailable: %v", e)
		}
	}
	journalErr := func() error {
		if store == nil {
			return errors.New("journal not configured")
		}
		return store.Broken()
	}
	lookupOrRestore := func(id string) *session {
		mu.Lock()
		defer mu.Unlock()
		if st := sessions[id]; st != nil {
			return st
		}
		if store == nil || store.Broken() != nil {
			return nil
		}
		for _, t := range store.snapshot().Tasks {
			if t.RuntimeSessionID != id {
				continue
			}
			st := &session{
				model:     t.ProviderID + "/" + t.ModelID,
				pending:   t.State == TaskPrepared || t.State == TaskSubmitting || t.State == TaskAdmitted || t.State == TaskRunning || t.State == TaskAwaitingPermission || t.State == TaskStopRequested,
				before:    t.Checkpoint,
				admission: t.AdmissionID,
				taskID:    t.TaskID,
			}
			sessions[id] = st
			return st
		}
		return nil
	}
	taskForSession := func(id string) *Task {
		if store == nil || store.Broken() != nil {
			return nil
		}
		for _, t := range store.snapshot().Tasks {
			if t.RuntimeSessionID == id {
				return t
			}
		}
		return nil
	}
	setTaskState := func(reqID, state, outcome, checkpoint, errText string) {
		if store == nil || reqID == "" {
			return
		}
		_ = store.update(func(j *Journal) error {
			t := j.Tasks[reqID]
			if t == nil || t.State == state {
				return errors.New("no state change")
			}
			t.State = state
			if outcome != "" {
				t.Outcome = outcome
			}
			if checkpoint != "" {
				t.Checkpoint = checkpoint
			}
			t.Error = errText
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
		jmode := "off"
		tasks := 0
		if store != nil {
			jmode = "ok"
			if store.Broken() != nil {
				jmode = "unavailable"
			} else {
				tasks = len(store.snapshot().Tasks)
			}
		}
		sendJSON(w, 200, map[string]any{"live": rt != nil, "mode": map[bool]string{true: "runtime", false: "demo"}[rt != nil], "journal": jmode, "tasks": tasks})
	})
	mux.HandleFunc("GET /pocket/tasks", func(w http.ResponseWriter, r *http.Request) {
		if e := journalErr(); e != nil {
			fail(w, 503, "journal unavailable: "+e.Error())
			return
		}
		type view struct {
			TaskID             string `json:"taskID"`
			Session            string `json:"session"`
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
		items := []view{}
		for _, t := range store.snapshot().Tasks {
			items = append(items, view{TaskID: t.TaskID, Session: t.RuntimeSessionID, State: t.State, Outcome: t.Outcome, AdmissionID: t.AdmissionID, ProviderID: t.ProviderID, ModelID: t.ModelID, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt, Error: t.Error, AwaitingPermission: t.State == TaskAwaitingPermission})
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
			Text, Session, Intent, ClientRequestID string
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
		workspace := rt.Location
		hash := payloadHash(reqID, in.Text, in.Intent, workspace)
		var existing *Task
		e := store.update(func(j *Journal) error {
			if t := j.Tasks[reqID]; t != nil {
				if t.PayloadHash != "" && t.PayloadHash != hash {
					return errors.New("clientRequestID reused for a different payload")
				}
				existing = t
				return nil
			}
			now := time.Now().UTC().Format(time.RFC3339Nano)
			j.Tasks[reqID] = &Task{TaskID: reqID, ClientRequestID: reqID, State: TaskPrepared, CreatedAt: now, UpdatedAt: now, PayloadHash: hash, Workspace: workspace}
			return nil
		})
		if e != nil {
			if strings.Contains(e.Error(), "different payload") {
				fail(w, 409, e.Error())
			} else {
				fail(w, 503, "task intent not persisted; nothing submitted: "+e.Error())
			}
			return
		}
		if existing != nil {
			sendJSON(w, 200, map[string]any{"taskID": existing.TaskID, "session": existing.RuntimeSessionID, "admission": existing.AdmissionID, "delivery": existing.Delivery, "state": existing.State, "reused": true})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		var st *session
		if in.Session != "" {
			st = lookupOrRestore(in.Session)
			if st == nil || !st.mu.TryLock() {
				fail(w, 409, "session unavailable or busy; no duplicate send")
				return
			}
			defer st.mu.Unlock()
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
		ms, e := rt.models(ctx)
		if e != nil {
			setTaskState(reqID, TaskFailed, "", "", e.Error())
			fail(w, 502, e.Error())
			return
		}
		sticky := ""
		if st != nil {
			sticky = st.model
		}
		m := chooseTask(ms, sticky, in.Text, in.Intent)
		if m == nil {
			setTaskState(reqID, TaskFailed, "", "", "no verified zero-price OpenCode model in runtime catalog")
			fail(w, 503, "no verified zero-price OpenCode model in runtime catalog")
			return
		}
		id := in.Session
		if st == nil {
			id, e = rt.create(ctx, *m)
			if e != nil {
				setTaskState(reqID, TaskFailed, "", "", e.Error())
				fail(w, 502, e.Error())
				return
			}
			st = &session{model: m.key(), taskID: reqID}
			st.mu.Lock()
			defer st.mu.Unlock()
			mu.Lock()
			if sessions[id] != nil {
				mu.Unlock()
				setTaskState(reqID, TaskFailed, "", "", "duplicate runtime session id")
				fail(w, 502, "duplicate runtime session id")
				return
			}
			sessions[id] = st
			mu.Unlock()
		} else if st.model != m.key() {
			if e = rt.switchModel(ctx, id, *m); e != nil {
				setTaskState(reqID, TaskFailed, "", "", e.Error())
				fail(w, 502, e.Error())
				return
			}
			st.model = m.key()
		}
		// Session mapping is durable before any prompt side effect.
		e = store.update(func(j *Journal) error {
			t := j.Tasks[reqID]
			if t == nil {
				return errors.New("task missing")
			}
			t.RuntimeSessionID = id
			t.ProviderID, t.ModelID = m.Provider, m.ID
			return nil
		})
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": "session created but not persisted; no prompt sent: " + e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		prev, e := rt.messages(ctx, id)
		if e != nil {
			setTaskState(reqID, TaskUnknown, "", "", e.Error())
			sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		st.before = ""
		if len(prev) > 0 {
			st.before = prev[len(prev)-1].ID
		}
		st.pending = true
		admission, e := rt.promptWithID(ctx, id, in.Text, "msg_a3_"+hash[:32])
		if e != nil {
			setTaskState(reqID, TaskUnknown, "", "", e.Error())
			sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id, "state": TaskUnknown})
			return
		}
		st.admission = admission.ID
		st.taskID = reqID
		e = store.update(func(j *Journal) error {
			t := j.Tasks[reqID]
			if t == nil {
				return errors.New("task missing")
			}
			t.AdmissionID = admission.ID
			t.Delivery = admission.Delivery
			t.Checkpoint = st.before
			t.State = TaskAdmitted
			return nil
		})
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": "admitted but not persisted: " + e.Error(), "session": id, "admission": admission.ID, "state": TaskUnknown})
			return
		}
		sendJSON(w, 200, map[string]any{"taskID": reqID, "session": id, "admission": admission.ID, "delivery": admission.Delivery, "state": TaskAdmitted})
	})
	mux.HandleFunc("GET /pocket/messages", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("session")
		st := lookupOrRestore(id)
		if rt == nil || st == nil {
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
		task := taskForSession(id)
		checkpoint, admID := "", ""
		if task != nil {
			checkpoint, admID = task.Checkpoint, task.AdmissionID
		}
		ms, e := rt.messagesThrough(ctx, id, checkpoint, admID, 12)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		if st.pending {
			seen := st.before == ""
			userSeen := false
			for _, m := range ms {
				if m.ID == st.before && st.before != "" {
					seen = true
					continue
				}
				if seen && m.Type == "user" {
					userSeen = true
				}
				if seen && userSeen && m.Type == "idle" {
					st.pending = false
				}
			}
		}
		rec := reconcileTimeline(ms, task)
		pending := st.pending
		if task != nil {
			pending = pending && rec.Pending
			if rec.State != "" && rec.State != task.State {
				setTaskState(task.ClientRequestID, rec.State, rec.Outcome, rec.Checkpoint, rec.Error)
			}
		}
		outcome := rec.Outcome
		if outcome == "" {
			outcome = "unknown"
			for _, m := range ms {
				if m.Type == "idle" {
					outcome = m.Outcome
					if outcome == "" {
						outcome = "unknown"
					}
				}
			}
		}
		resp := map[string]any{"messages": ms, "pending": pending, "outcome": outcome}
		if task != nil {
			resp["task"] = map[string]string{"taskID": task.TaskID, "state": rec.State, "outcome": rec.Outcome}
		}
		sendJSON(w, 200, resp)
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
		var in struct{ Session, TaskID string }
		if e := decodeRequest(w, r, 4096, &in); e != nil {
			fail(w, 400, "invalid request")
			return
		}
		var task *Task
		for _, t := range store.snapshot().Tasks {
			if (in.TaskID != "" && t.TaskID == in.TaskID) || (in.Session != "" && t.RuntimeSessionID == in.Session) {
				task = t
				break
			}
		}
		if task == nil || task.RuntimeSessionID == "" {
			fail(w, 404, "unknown task")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if e := rt.verifySessionLocation(ctx, task.RuntimeSessionID); e != nil {
			fail(w, 502, e.Error())
			return
		}
		ms, e := rt.messagesThrough(ctx, task.RuntimeSessionID, task.Checkpoint, task.AdmissionID, 12)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		rec := reconcileTimeline(ms, task)
		if rec.State != "" && rec.State != task.State {
			setTaskState(task.TaskID, rec.State, rec.Outcome, rec.Checkpoint, rec.Error)
		}
		sendJSON(w, 200, map[string]any{"taskID": task.TaskID, "state": rec.State, "outcome": rec.Outcome, "session": task.RuntimeSessionID})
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
		if rt == nil || st == nil {
			fail(w, 404, "unknown session")
			return
		}
		if !st.mu.TryLock() {
			fail(w, 409, "session busy; retry stop manually")
			return
		}
		defer st.mu.Unlock()
		if store != nil && st.taskID != "" {
			e := store.update(func(j *Journal) error {
				t := j.Tasks[st.taskID]
				if t == nil {
					return errors.New("task missing")
				}
				t.State = TaskStopRequested
				return nil
			})
			if e != nil {
				fail(w, 503, "stop intent not persisted; no interrupt sent: "+e.Error())
				return
			}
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
		// acknowledged interrupt is not a confirmed stop; final state comes from messages.
		sendJSON(w, 200, map[string]any{"state": "stop requested", "interrupted": *ack.Interrupted})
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
