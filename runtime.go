package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type Runtime struct {
	Base, Auth, Agent, Location string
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

// v2.4.2 real catalog is {"location":{...},"data":[Model...]}; other shapes are rejected.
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
func ref(m Model) map[string]string { return map[string]string{"id": m.ID, "providerID": m.Provider} }
func (rt Runtime) create(ctx context.Context, ms ...Model) (string, error) {
	var out struct {
		Data struct {
			ID string `json:"id"`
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
	return out.Data.ID, nil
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
	p, e := path(id, "/prompt")
	if e != nil {
		return nil, e
	}
	var out struct {
		Data Admission `json:"data"`
	}
	if e = rt.call(ctx, "POST", p, map[string]string{"text": text}, &out); e != nil {
		return nil, e
	}
	if out.Data.ID == "" {
		return nil, errors.New("runtime admission missing id")
	}
	if out.Data.SessionID != "" && out.Data.SessionID != id {
		return nil, errors.New("runtime admission session mismatch")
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

func (rt Runtime) messages(ctx context.Context, id string) ([]Message, error) {
	p, e := path(id, "/message?order=desc&limit=100")
	if e != nil {
		return nil, e
	}
	var out struct {
		Data []struct {
			Message
			Content []struct{ Type, Text string } `json:"content"`
			Error   json.RawMessage               `json:"error"`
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
	return res, nil
}
