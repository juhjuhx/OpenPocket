package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type Cost struct {
	Input  *float64       `json:"input"`
	Output *float64       `json:"output"`
	Cache  map[string]any `json:"cache"`
}
type Model struct {
	ID           string `json:"id"`
	Provider     string `json:"providerID"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	Status       string `json:"status"`
	Cost         []Cost `json:"cost"`
	Capabilities struct {
		Tools bool     `json:"tools"`
		Input []string `json:"input"`
	} `json:"capabilities"`
}

func (m Model) key() string { return m.Provider + "/" + m.ID }
func zeroCache(v any) bool {
	switch x := v.(type) {
	case float64:
		return x == 0
	case map[string]any:
		if len(x) == 0 {
			return false
		}
		for _, v := range x {
			if !zeroCache(v) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
func eligible(m Model) bool {
	if !m.Enabled || m.ID == "" || (m.Provider != "opencode" && m.Provider != "opencode-go") || (m.Status != "active" && m.Status != "alpha" && m.Status != "beta") || len(m.Cost) == 0 {
		return false
	}
	for _, c := range m.Cost {
		if c.Input == nil || c.Output == nil || *c.Input != 0 || *c.Output != 0 || !zeroCache(c.Cache) {
			return false
		}
	}
	return true
}
func pick(models []Model, sticky string, blocked map[string]bool) *Model {
	var best *Model
	for _, m := range models {
		if !eligible(m) || blocked[m.key()] {
			continue
		}
		if m.key() == sticky {
			return &m
		}
		if best == nil {
			copy := m
			best = &copy
		}
	}
	return best
}

// Route only on declared capabilities; never guess availability from a model name.
func choose(models []Model, sticky, text string) *Model {
	lower := strings.ToLower(text)
	toolTask := false
	for _, term := range []string{"執行測試", "修改程式", "程式開發", "修改檔案", "run tests", "edit code", "write code"} {
		if strings.Contains(lower, term) {
			toolTask = true
			break
		}
	}
	if toolTask {
		filtered := []Model{}
		for _, m := range models {
			if m.Capabilities.Tools {
				filtered = append(filtered, m)
			}
		}
		models = filtered
	}
	return pick(models, sticky, nil)
}

type Runtime struct {
	Base, Auth, Agent string
	Client            *http.Client
}

var validSession = regexp.MustCompile(`^ses[a-zA-Z0-9_-]{1,200}$`)

func path(id, suffix string) (string, error) {
	if !validSession.MatchString(id) {
		return "", errors.New("invalid session")
	}
	return "/api/session/" + id + suffix, nil
}
func (rt Runtime) call(ctx context.Context, method, p string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, e := json.Marshal(in)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, strings.TrimRight(rt.Base, "/")+p, body)
	if e != nil {
		return e
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if rt.Auth != "" {
		req.Header.Set("Authorization", rt.Auth)
	}
	resp, e := rt.Client.Do(req)
	if e != nil {
		return errors.New("runtime connection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("runtime HTTP %d; no automatic retry", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}
func (rt Runtime) models(ctx context.Context) ([]Model, error) {
	var raw json.RawMessage
	if e := rt.call(ctx, "GET", "/api/model", nil, &raw); e != nil {
		return nil, e
	}
	var direct []Model
	if json.Unmarshal(raw, &direct) == nil && direct != nil {
		return direct, nil
	}
	var wrap struct {
		Data   json.RawMessage `json:"data"`
		Models []Model         `json:"models"`
	}
	if e := json.Unmarshal(raw, &wrap); e != nil {
		return nil, e
	}
	if wrap.Models != nil {
		return wrap.Models, nil
	}
	if json.Unmarshal(wrap.Data, &direct) == nil && direct != nil {
		return direct, nil
	}
	var nested struct {
		Models []Model `json:"models"`
	}
	if json.Unmarshal(wrap.Data, &nested) == nil && nested.Models != nil {
		return nested.Models, nil
	}
	return nil, errors.New("unknown catalog schema; routing stopped")
}
func ref(m Model) map[string]string { return map[string]string{"id": m.ID, "providerID": m.Provider} }
func (rt Runtime) create(ctx context.Context, ms ...Model) (string, error) {
	var out struct {
		ID   string `json:"id"`
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	in := map[string]any{"title": "OpenPocket"}
	if len(ms) > 0 {
		in["model"] = ref(ms[0])
	}
	if rt.Agent != "" {
		in["agent"] = rt.Agent
	}
	if e := rt.call(ctx, "POST", "/api/session", in, &out); e != nil {
		return "", e
	}
	if out.ID == "" {
		out.ID = out.Data.ID
	}
	if !validSession.MatchString(out.ID) {
		return "", errors.New("invalid runtime session response")
	}
	return out.ID, nil
}
func (rt Runtime) switchModel(ctx context.Context, id string, m Model) error {
	p, e := path(id, "/model")
	if e != nil {
		return e
	}
	return rt.call(ctx, "POST", p, map[string]any{"model": ref(m)}, nil)
}
func (rt Runtime) prompt(ctx context.Context, id, text string) error {
	p, e := path(id, "/prompt")
	if e != nil {
		return e
	}
	return rt.call(ctx, "POST", p, map[string]string{"text": text}, nil)
}

type Message struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Text    string `json:"text"`
	Outcome string `json:"outcome,omitempty"`
}

func (rt Runtime) messages(ctx context.Context, id string) ([]Message, error) {
	p, e := path(id, "/message?order=desc&limit=100")
	if e != nil {
		return nil, e
	}
	var out struct {
		Data []struct {
			Message
			Content []struct{ Type, Text string } `json:"content"`
		} `json:"data"`
	}
	if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("unknown message schema")
	}
	res := []Message{}
	for i := len(out.Data) - 1; i >= 0; i-- {
		x := out.Data[i]
		m := x.Message
		if m.Type == "assistant" {
			for _, c := range x.Content {
				if c.Type == "text" {
					if m.Text != "" {
						m.Text += "\n"
					}
					m.Text += c.Text
				}
			}
		}
		if m.Type == "user" || m.Type == "assistant" || m.Type == "idle" {
			res = append(res, m)
		}
	}
	return res, nil
}

type session struct {
	model   string
	pending bool
	before  string
}

func newHandler(rt *Runtime) http.Handler {
	mux := http.NewServeMux()
	web, _ := fs.Sub(assets, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))
	var mu sync.Mutex
	sessions := map[string]*session{}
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
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Text, Session, Intent string }
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); e != nil || strings.TrimSpace(in.Text) == "" || len(in.Text) > 16000 {
			fail(w, 400, "invalid prompt")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		var st *session
		if in.Session != "" {
			st = sessions[in.Session]
			if st == nil || st.pending {
				fail(w, 409, "session unavailable or pending; no duplicate send")
				return
			}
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
			sessions[id] = st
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
		e = rt.prompt(ctx, id, in.Text)
		if e != nil {
			sendJSON(w, 502, map[string]string{"error": e.Error(), "session": id})
			return
		}
		sendJSON(w, 200, map[string]string{"session": id, "state": "admitted"})
	})
	mux.HandleFunc("GET /pocket/messages", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("session")
		mu.Lock()
		defer mu.Unlock()
		st := sessions[id]
		if rt == nil || st == nil {
			fail(w, 404, "unknown session")
			return
		}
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
		sendJSON(w, 200, map[string]any{"messages": ms, "pending": st.pending})
	})
	mux.HandleFunc("POST /pocket/stop", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(w, 415, "JSON required")
			return
		}
		var in struct{ Session string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			fail(w, 400, "invalid request")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if rt == nil || sessions[in.Session] == nil {
			fail(w, 404, "unknown session")
			return
		}
		p, e := path(in.Session, "/interrupt")
		if e == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			e = rt.call(ctx, "POST", p, map[string]any{}, nil)
		}
		if e != nil {
			fail(w, 502, e.Error())
			return
		}
		sendJSON(w, 200, map[string]string{"state": "interrupt requested"})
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
func main() {
	port := os.Getenv("POCKET_PORT")
	if port == "" {
		port = "8787"
	}
	var rt *Runtime
	if base := os.Getenv("POCKET_RUNTIME_URL"); base != "" {
		u, e := url.Parse(base)
		if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
			log.Fatal("runtime must be loopback HTTP or HTTPS")
		}
		if os.Getenv("POCKET_ENABLE_LIVE") != "yes" || os.Getenv("POCKET_RUNTIME_AGENT") == "" {
			log.Fatal("live mode requires explicit opt-in and preconfigured restricted agent")
		}
		rt = &Runtime{Base: base, Auth: os.Getenv("POCKET_RUNTIME_AUTH"), Agent: os.Getenv("POCKET_RUNTIME_AGENT"), Client: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	}
	if origin := os.Getenv("POCKET_PRIVATE_ORIGIN"); origin != "" {
		password := os.Getenv("POCKET_PRIVATE_PASSWORD")
		cert, key := os.Getenv("POCKET_TLS_CERT"), os.Getenv("POCKET_TLS_KEY")
		bind := os.Getenv("POCKET_PRIVATE_BIND")
		if !validPrivateOrigin(origin) || len(password) < 24 || cert == "" || key == "" || bind == "" {
			log.Fatal("private mode requires exact HTTPS origin, private bind address, TLS cert/key and 24+ character password")
		}
		host, _, err := net.SplitHostPort(bind)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || (ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1] >= 64 && ip.To4()[1] <= 127)) {
			log.Fatal("private bind must be a private/VPN or loopback IP")
		}
		log.Printf("OpenPocket private single-user HTTPS: %s", origin)
		log.Fatal((&http.Server{Addr: bind, Handler: protectRemote(newHandler(rt), origin, password), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}).ListenAndServeTLS(cert, key))
	}
	addr := net.JoinHostPort("127.0.0.1", port)
	log.Printf("OpenPocket: http://%s (live=%v)", addr, rt != nil)
	log.Fatal((&http.Server{Addr: addr, Handler: newHandler(rt), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
