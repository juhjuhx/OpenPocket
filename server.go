package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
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
	admission string // A3 correlation seed only; no durable journal in A2.1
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
	lookup := func(id string) *session { mu.Lock(); defer mu.Unlock(); return sessions[id] }
	sendJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, status int, e string) { sendJSON(w, status, map[string]string{"error": e}) }
	mux.HandleFunc("GET /pocket/status", func(w http.ResponseWriter, r *http.Request) {
		sendJSON(w, 200, map[string]any{"live": rt != nil, "mode": map[bool]string{true: "runtime", false: "demo"}[rt != nil]})
	})
	mux.HandleFunc("POST /pocket/send", func(w http.ResponseWriter, r *http.Request) {
		if rt == nil {
			fail(w, 503, "Preview mode: no runtime connected")
			return
		}
		if typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || typ != "application/json" {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Text, Session, Intent string }
		if e := decodeRequest(w, r, 64<<10, &in); e != nil || strings.TrimSpace(in.Text) == "" || len(in.Text) > 16000 {
			fail(w, 400, "invalid prompt")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		var st *session
		if in.Session != "" {
			st = lookup(in.Session)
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
			fail(w, 502, e.Error())
			return
		}
		sticky := ""
		if st != nil {
			sticky = st.model
		}
		m := chooseTask(ms, sticky, in.Text, in.Intent)
		if m == nil {
			fail(w, 503, "no verified zero-price OpenCode model in runtime catalog")
			return
		}
		id := in.Session
		if st == nil {
			id, e = rt.create(ctx, *m)
			if e != nil {
				fail(w, 502, e.Error())
				return
			}
			st = &session{model: m.key()}
			st.mu.Lock()
			defer st.mu.Unlock()
			mu.Lock()
			if sessions[id] != nil {
				mu.Unlock()
				fail(w, 502, "duplicate runtime session id")
				return
			}
			sessions[id] = st
			mu.Unlock()
		} else if st.model != m.key() {
			if e = rt.switchModel(ctx, id, *m); e != nil {
				fail(w, 502, e.Error())
				return
			}
			st.model = m.key()
		}
		prev, e := rt.messages(ctx, id)
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		st.before = ""
		if len(prev) > 0 {
			st.before = prev[len(prev)-1].ID
		}
		st.pending = true
		admission, e := rt.prompt(ctx, id, in.Text)
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id, "state": "unknown"})
			return
		}
		st.admission = admission.ID
		sendJSON(w, 200, map[string]string{"session": id, "admission": admission.ID, "delivery": admission.Delivery, "state": "admitted"})
	})
	mux.HandleFunc("GET /pocket/messages", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("session")
		st := lookup(id)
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
		ms, e := rt.messages(ctx, id)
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
		outcome := "unknown"
		for _, m := range ms {
			if m.Type == "idle" {
				outcome = m.Outcome
				if outcome == "" {
					outcome = "unknown"
				}
			}
		}
		sendJSON(w, 200, map[string]any{"messages": ms, "pending": st.pending, "outcome": outcome})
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
		st := lookup(in.Session)
		if rt == nil || st == nil {
			fail(w, 404, "unknown session")
			return
		}
		if !st.mu.TryLock() {
			fail(w, 409, "session busy; retry stop manually")
			return
		}
		defer st.mu.Unlock()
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
		sendJSON(w, 200, map[string]any{"state": "interrupt requested", "interrupted": *ack.Interrupted})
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
