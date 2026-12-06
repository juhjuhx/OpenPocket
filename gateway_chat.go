package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// gatewayChatSessions tracks cancelable adapter streams per task. It is
// bounded and keyed by taskID; entries are removed on completion/cancel.
var (
	gatewayChatMu       sync.Mutex
	gatewayChatCancel   = map[string]context.CancelFunc{}
	gatewayChatMax      = 64
)

func gatewayChatRegister(taskID string, cancel context.CancelFunc) error {
	gatewayChatMu.Lock()
	defer gatewayChatMu.Unlock()
	if len(gatewayChatCancel) >= gatewayChatMax {
		return errors.New("gateway chat session limit reached")
	}
	gatewayChatCancel[taskID] = cancel
	return nil
}

func gatewayChatUnregister(taskID string) {
	gatewayChatMu.Lock()
	delete(gatewayChatCancel, taskID)
	gatewayChatMu.Unlock()
}

func gatewayChatCancelTask(taskID string) bool {
	gatewayChatMu.Lock()
	cancel := gatewayChatCancel[taskID]
	gatewayChatMu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}

// registerGatewayChatRoutes adds streaming chat and cancel endpoints. These are
// deliberately separate from /pocket/send: they do not create or mutate the
// OpenCode-backed task journal, so there is no second agent loop or session DB.
func registerGatewayChatRoutes(mux *http.ServeMux, sendJSON func(http.ResponseWriter, int, any), fail func(http.ResponseWriter, int, string)) {
	mux.HandleFunc("POST /pocket/gateways/{id}/chat", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		gatewayMu.Lock()
		p := gatewayProfiles[id]
		gatewayMu.Unlock()
		if p == nil {
			fail(w, 404, "gateway not found")
			return
		}
		key, err := GatewayKey()
		if err != nil {
			fail(w, 503, err.Error())
			return
		}
		var in struct {
			Model   string `json:"model"`
			Prompt  string `json:"prompt"`
			System  string `json:"system"`
			TaskID  string `json:"taskID"`
		}
		if err := decodeRequest(w, r, 64<<10, &in); err != nil {
			fail(w, 400, "invalid chat request")
			return
		}
		if strings.TrimSpace(in.Model) == "" || strings.TrimSpace(in.Prompt) == "" {
			fail(w, 400, "model and prompt required")
			return
		}
		if in.TaskID == "" {
			fail(w, 400, "taskID required for cancellation ownership")
			return
		}
		if err := gatewayChatRegister(in.TaskID, func() {}); err != nil {
			fail(w, 429, err.Error())
			return
		}
		// Register a real cancel func bound to the request context.
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		if err := gatewayChatRegister(in.TaskID, cancel); err != nil {
			fail(w, 429, err.Error())
			return
		}
		defer gatewayChatUnregister(in.TaskID)

		flusher, ok := w.(http.Flusher)
		if !ok {
			fail(w, 500, "streaming unsupported")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(200)

		a := NewMagpieAdapter(p.BaseURL, key, 10*time.Second)
		sendEvent := func(name string, value any) {
			b, _ := json.Marshal(value)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, string(b))
			flusher.Flush()
		}
		sendEvent("status", map[string]string{"state": "running", "model": in.Model})
		var parts []string
		streamErr := a.Stream(ctx, in.Model, in.Prompt, in.System, 120*time.Second, func(delta string) {
			parts = append(parts, delta)
			sendEvent("delta", map[string]string{"text": delta})
		})
		if streamErr != nil {
			state := "error"
			if ctx.Err() != nil {
				state = "cancelled"
			}
			sendEvent("result", map[string]any{"state": state, "error": streamErr.Error(), "partial": strings.Join(parts, "")})
			return
		}
		sendEvent("result", map[string]any{"state": "completed", "text": strings.Join(parts, "")})
	})

	mux.HandleFunc("POST /pocket/gateways/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		gatewayMu.Lock()
		p := gatewayProfiles[id]
		gatewayMu.Unlock()
		if p == nil {
			fail(w, 404, "gateway not found")
			return
		}
		var in struct{ TaskID string `json:"taskID"` }
		if err := decodeRequest(w, r, 4096, &in); err != nil || in.TaskID == "" {
			fail(w, 400, "taskID required")
			return
		}
		if !gatewayChatCancelTask(in.TaskID) {
			sendJSON(w, 200, map[string]any{"cancelled": false, "reason": "no active gateway chat for taskID"})
			return
		}
		sendJSON(w, 200, map[string]any{"cancelled": true})
	})
}

var _ = bufio.NewScanner
