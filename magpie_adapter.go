package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MagpieAdapter talks to a real Magpie gateway over its documented contract.
// The gateway is the only model router; this adapter never calls an LLM
// provider directly and never starts a second agent loop.
type MagpieAdapter struct {
	baseURL string
	keyName string // e.g. magpie-openpocket — names the app in Magpie Usage
	client  *http.Client
}

type MagpieIdentity struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type MagpieModel struct {
	ID             string `json:"id"`
	OwnedBy        string `json:"owned_by"`
	Kind           string `json:"kind"`
	ContextWindow  int    `json:"context_window"`
	DisplayName    string `json:"display_name"`
	Reasoning      bool   `json:"reasoning"`
	MaxOutputTokens int   `json:"max_output_tokens"`
}

func (m MagpieModel) IsGroup() bool { return strings.HasPrefix(m.ID, "group/") }

type MagpieOpenCodeProvider struct {
	BaseURL   string
	NPM       string
	APIKeyEnv string
	Models    map[string]MagpieModel
}

// MagpieOpenCodeProviderContract maps the gateway into OpenCode's native
// custom-provider shape. The key is read by OpenCode from the environment;
// this adapter never writes a credential into config, JSON, URL or log.
func MagpieOpenCodeProviderContract(gatewayBase string) MagpieOpenCodeProvider {
	base := strings.TrimRight(gatewayBase, "/")
	return MagpieOpenCodeProvider{
		BaseURL:   base + "/v1",
		NPM:       "openai-compatible",
		APIKeyEnv: "MAGPIE_GATEWAY_KEY",
		Models:    map[string]MagpieModel{},
	}
}

func NewMagpieAdapter(baseURL, keyName string, timeout time.Duration) *MagpieAdapter {
	return &MagpieAdapter{
		baseURL: strings.TrimRight(baseURL, "/"),
		keyName: keyName,
		client:  &http.Client{Timeout: timeout},
	}
}

func (a *MagpieAdapter) do(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	u := a.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	if a.keyName != "" {
		req.Header.Set("Authorization", "Bearer "+a.keyName)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return a.client.Do(req)
}

// Hello identifies a real Magpie gateway. Any other identity is rejected.
func (a *MagpieAdapter) Hello(ctx context.Context) (MagpieIdentity, error) {
	var id MagpieIdentity
	resp, err := a.do(ctx, http.MethodGet, "/api/hello", nil)
	if err != nil {
		return id, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return id, fmt.Errorf("magpie hello HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&id); err != nil {
		return id, err
	}
	if id.Name != "magpie" || id.Version == "" {
		return id, errors.New("not a magpie gateway")
	}
	return id, nil
}

// Catalog reads the live model list from the gateway. Groups are sent as-is.
func (a *MagpieAdapter) Catalog(ctx context.Context) ([]MagpieModel, error) {
	resp, err := a.do(ctx, http.MethodGet, "/v1/models", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("magpie catalog HTTP %d", resp.StatusCode)
	}
	var out struct {
		Data []MagpieModel `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
		return nil, err
	}
	if out.Data == nil {
		return nil, errors.New("magpie catalog schema unknown")
	}
	chat := out.Data[:0]
	for _, m := range out.Data {
		if m.ID == "" {
			continue
		}
		if m.Kind != "" && m.Kind != "chat" {
			continue
		}
		chat = append(chat, m)
	}
	return chat, nil
}

// Stream sends one OpenAI-compatible chat request through the gateway and
// delivers text deltas. The gateway handles routing/tool translation; this
// method only parses SSE text deltas and honors context cancellation.
func (a *MagpieAdapter) Stream(ctx context.Context, model, prompt, system string, maxWait time.Duration, onDelta func(string)) error {
	if model == "" || prompt == "" {
		return errors.New("model and prompt required")
	}
	if onDelta == nil {
		return errors.New("delta callback required")
	}
	if maxWait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, maxWait)
		defer cancel()
	}
	msgs := []map[string]string{}
	if system != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": system})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": prompt})
	payload, _ := json.Marshal(map[string]any{
		"model":    model,
		"messages": msgs,
		"stream":   true,
	})
	resp, err := a.do(ctx, http.MethodPost, "/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("magpie stream HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return fmt.Errorf("magpie SSE parse: %w", err)
		}
		for _, c := range chunk.Choices {
			if c.Delta.Content != "" {
				onDelta(c.Delta.Content)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return errors.New("magpie stream ended without [DONE]")
}

// ParseGatewayBase reads the configured gateway port from a Magpie
// settings.json string without writing to it. Absent config → default 3425.
func ParseGatewayBase(settingsJSON []byte) string {
	var s struct {
		Port int `json:"port"`
	}
	if len(settingsJSON) > 0 {
		_ = json.Unmarshal(settingsJSON, &s)
	}
	port := s.Port
	if port <= 0 || port > 65535 {
		port = 3425
	}
	u := url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", port)}
	return u.String()
}
