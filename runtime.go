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
	Repo, Journal               string // canonical repo root and durable journal path (live only)
	Client                      *http.Client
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

// providerCall calls an arbitrary provider endpoint with the provider's own
// base URL and Authorization header, independent of rt.Base/rt.Auth. It enforces
// the same 8MiB response limit and no-retry policy as call.
func (rt Runtime) providerCall(ctx context.Context, baseURL, auth, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, e := json.Marshal(in)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, strings.TrimRight(baseURL, "/")+path, body)
	if e != nil {
		return e
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, e := rt.Client.Do(req)
	if e != nil {
		return errors.New("provider connection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("provider HTTP %d; no automatic retry", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	const maxResponse = 8 << 20
	data, e := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if e != nil || len(data) > maxResponse {
		return errors.New("invalid or oversized provider response")
	}
	if e = json.Unmarshal(data, out); e != nil {
		return errors.New("invalid provider JSON")
	}
	return nil
}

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

// providerModels queries the provider's own /api/model with its endpoint/auth.
func (rt Runtime) providerModels(ctx context.Context, baseURL, auth string) ([]Model, error) {
	var out struct {
		Data []Model `json:"data"`
	}
	if e := rt.providerCall(ctx, baseURL, auth, "GET", "/api/model", nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("unknown provider catalog schema; routing stopped")
	}
	return out.Data, nil
}

func ref(m Model) map[string]string { return map[string]string{"id": m.ID, "providerID": m.Provider} }

// canonicalDir compares directories after symlink resolution. Missing paths
// fall back to absolute+clean so fixture paths remain comparable; this is a
// path boundary check, not an OS sandbox claim.
func canonicalDir(p string) string {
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

func (rt Runtime) create(ctx context.Context, ms ...Model) (string, error) {
	var out struct {
		Data struct {
			ID       string `json:"id"`
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		} `json:"data"`
	}
	in := map[string]any{}
	if rt.Location != "" {
		in["location"] = map[string]string{"directory": rt.Location}
	}
	if len(ms) > 0 {
		in["model"] = ref(ms[0])
	}
	if rt.Agent != "" {
		in["agent"] = rt.Agent
	}
	if e := rt.call(ctx, "POST", "/api/session", in, &out); e != nil {
		return "", e
	}
	if !validSession.MatchString(out.Data.ID) {
		return "", errors.New("invalid runtime session response")
	}
	if rt.Location != "" {
		if out.Data.Location.Directory == "" {
			return "", errors.New("runtime session creation missing location")
		}
		if !sameDirectory(out.Data.Location.Directory, rt.Location) {
			return "", errors.New("runtime session creation location mismatch")
		}
	}
	return out.Data.ID, nil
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
