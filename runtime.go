package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

type Runtime struct {
	Base, Auth, Agent, Location string
	// APILocation is the operator-supplied workspace path in the exact form
	// OpenCode was configured with (e.g. /data/user/0 on Android). Location
	// stays canonical for containment checks; only APILocation is sent to the
	// runtime session API, which keys projects on the raw path string.
	APILocation   string
	Repo, Journal string // canonical repo root and durable journal path (live only)
	Client        *http.Client
}

var validSession = regexp.MustCompile(`^ses[a-zA-Z0-9_-]{1,200}$`)

func path(id, suffix string) (string, error) {
	if !validSession.MatchString(id) {
		return "", errors.New("invalid session")
	}
	return "/api/session/" + id + suffix, nil
}

// RuntimeHTTPError reports a non-2xx response from the pinned runtime. Callers
// branch on Code: 401/403 mean the bridge's credential was refused, while any
// other status means the runtime answered but is unhealthy.
type RuntimeHTTPError struct{ Code int }

func (e *RuntimeHTTPError) Error() string {
	return fmt.Sprintf("runtime HTTP %d; no automatic retry", e.Code)
}

// AuthRejected reports whether the runtime refused our credential, as opposed
// to being broken or unreachable.
func (e *RuntimeHTTPError) AuthRejected() bool { return e.Code == 401 || e.Code == 403 }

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
	if rt.Client == nil {
		return errors.New("runtime client not configured")
	}
	resp, e := rt.Client.Do(req)
	if e != nil {
		return errors.New("runtime connection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// F10: the HTTP status is carried structurally so callers can tell an
		// authentication rejection (401/403) apart from a server fault (5xx)
		// or a transport failure. Classification must not be re-derived by
		// string-matching the message.
		return &RuntimeHTTPError{Code: resp.StatusCode}
	}
	if out == nil {
		return nil
	}
	const maxResponse = 8 << 20
	data, e := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if e != nil || len(data) > maxResponse {
		return errors.New("invalid or oversized runtime response")
	}
	if e = json.Unmarshal(data, out); e != nil {
		return errors.New("invalid runtime JSON")
	}
	return nil
}

func ref(m Model) map[string]string { return map[string]string{"id": m.ID, "providerID": m.Provider} }

// models queries the pinned OpenCode runtime catalog via rt.Base/rt.Auth.
// OpenCode is the sole provider authority; this is the only catalog source.
func (rt Runtime) models(ctx context.Context) ([]Model, error) {
	var out struct {
		Data []Model `json:"data"`
	}
	if e := rt.call(ctx, "GET", "/api/model", nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("unknown catalog schema; routing stopped")
	}
	return out.Data, nil
}

// canonicalDir compares directories after symlink resolution. Missing paths
// fall back to absolute+clean so fixture paths remain comparable; this is a
// path boundary check, not an OS sandbox claim.
func canonicalDir(p string) string {
	// Android exposes app-private storage as both /data/user/<N>/<pkg> and
	// /data/data/<pkg>. Which form filepath.EvalSymlinks returns is device-
	// dependent; normalize both to one form before containment comparisons.
	// Only the primary Android user (user 0) aliases /data/user/0 to
	// /data/data. Other users keep their /data/user/<N>/ path; collapsing
	// them would conflate distinct workspaces.
	const user0Prefix = "/data/user/0/"
	if strings.HasPrefix(p, user0Prefix) {
		p = "/data/data/" + p[len(user0Prefix):]
	}
	real, e := filepath.EvalSymlinks(p)
	if e != nil {
		abs, ae := filepath.Abs(p)
		if ae != nil {
			return filepath.Clean(p)
		}
		return filepath.Clean(abs)
	}
	return filepath.Clean(real)
}
func sameDirectory(a, b string) bool { return canonicalDir(a) == canonicalDir(b) }
func (rt Runtime) locationMatches(dir string) bool {
	return rt.Location != "" && dir != "" && sameDirectory(dir, rt.Location)
}

func (rt Runtime) create(ctx context.Context, agent string, ms ...Model) (string, string, error) {
	var out struct {
		Data struct {
			ID       string `json:"id"`
			Agent    string `json:"agent"`
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		} `json:"data"`
	}
	in := map[string]any{}
	if rt.Location != "" {
		apiLocation := rt.APILocation
		if apiLocation == "" {
			apiLocation = rt.Location
		}
		in["location"] = map[string]string{"directory": apiLocation}
	}
	if len(ms) > 0 {
		in["model"] = ref(ms[0])
	}
	if agent != "" {
		in["agent"] = agent
	}
	if e := rt.call(ctx, "POST", "/api/session", in, &out); e != nil {
		return "", "", e
	}
	if !validSession.MatchString(out.Data.ID) {
		return "", "", errors.New("invalid runtime session response")
	}
	if rt.Location != "" {
		if out.Data.Location.Directory == "" {
			return "", "", errors.New("runtime session creation missing location")
		}
		if !sameDirectory(out.Data.Location.Directory, rt.Location) {
			return "", "", errors.New("runtime session creation location mismatch")
		}
	}
	return out.Data.ID, out.Data.Agent, nil
}

// verifySessionLocation re-reads session.get and requires the runtime's real
// location to match the configured workspace. Fail-closed on missing or
// mismatched location; when no workspace is configured there is nothing to
// compare (demo/fixture mode only).
func (rt Runtime) verifySessionLocation(ctx context.Context, id string) error {
	p, e := path(id, "")
	if e != nil {
		return e
	}
	var out struct {
		Data struct {
			ID       string `json:"id"`
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		} `json:"data"`
	}
	if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
		return e
	}
	if out.Data.ID != "" && out.Data.ID != id {
		return errors.New("runtime session.get id mismatch")
	}
	if rt.Location == "" {
		return nil
	}
	if out.Data.Location.Directory == "" {
		return errors.New("runtime session.get missing location")
	}
	if !sameDirectory(out.Data.Location.Directory, rt.Location) {
		return errors.New("runtime session.get location mismatch")
	}
	return nil
}

func (rt Runtime) switchModel(ctx context.Context, id string, m Model) error {
	p, e := path(id, "/model")
	if e != nil {
		return e
	}
	return rt.call(ctx, "POST", p, map[string]any{"model": ref(m)}, nil)
}

// Admission is the real v2.4.2 prompt acknowledgement. It proves the message
// was queued; it does NOT prove the agent ran or completed.
type Admission struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionID"`
	Type      string `json:"type"`
	Delivery  string `json:"delivery"`
}

func (rt Runtime) prompt(ctx context.Context, id, text string) (*Admission, error) {
	return rt.promptWithID(ctx, id, text, "")
}

// promptWithID uses the pinned v2.4.2 caller-supplied message id: repeating the
// same id in the same session returns the original item instead of queuing a
// second prompt. Reusing it in another session fails with 409 (verified live).
func (rt Runtime) promptWithID(ctx context.Context, id, text, clientMsgID string) (*Admission, error) {
	p, e := path(id, "/prompt")
	if e != nil {
		return nil, e
	}
	payload := map[string]string{"text": text}
	if clientMsgID != "" {
		payload["id"] = clientMsgID
	}
	var out struct {
		Data Admission `json:"data"`
	}
	if e = rt.call(ctx, "POST", p, payload, &out); e != nil {
		return nil, e
	}
	if out.Data.ID == "" {
		return nil, errors.New("runtime admission missing id")
	}
	if out.Data.SessionID == "" {
		return nil, errors.New("runtime admission missing sessionID")
	}
	if out.Data.SessionID != id {
		return nil, errors.New("runtime admission session mismatch")
	}
	if out.Data.Delivery == "" {
		return nil, errors.New("runtime admission missing delivery")
	}
	return &out.Data, nil
}

type Message struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Text      string `json:"text"`
	Outcome   string `json:"outcome,omitempty"`
	Finish    string `json:"finish,omitempty"`
	ErrorText string `json:"error,omitempty"`
}

type rawMessage struct {
	Message
	Content []struct{ Type, Text string } `json:"content"`
	Error   json.RawMessage               `json:"error"`
}

// convertMessages turns newest-first runtime messages into chronological order
// and flattens assistant text parts.
func convertMessages(raw []rawMessage) []Message {
	res := []Message{}
	for i := len(raw) - 1; i >= 0; i-- {
		x := raw[i]
		m := x.Message
		if len(x.Error) > 0 {
			var detail struct {
				Message string `json:"message"`
			}
			if json.Unmarshal(x.Error, &detail) == nil && detail.Message != "" {
				m.ErrorText = detail.Message
			} else {
				m.ErrorText = strings.Trim(string(x.Error), `"`)
			}
		}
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
	return res
}

func (rt Runtime) messages(ctx context.Context, id string) ([]Message, error) {
	p, e := path(id, "/message?order=desc&limit=100")
	if e != nil {
		return nil, e
	}
	var out struct {
		Data []rawMessage `json:"data"`
	}
	if e = rt.call(ctx, "GET", p, nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("unknown message schema")
	}
	return convertMessages(out.Data), nil
}
