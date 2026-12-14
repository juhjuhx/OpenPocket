package main

import (
	"encoding/json"
	"strings"
)

type Cost struct {
	Input  *float64       `json:"input"`
	Output *float64       `json:"output"`
	Cache  map[string]any `json:"cache"`
}

type Capabilities struct {
	Tools  bool     `json:"tools"`
	Input  []string `json:"input"`
	Output []string `json:"output"`
}

type Model struct {
	ID           string       `json:"id"`
	Provider     string       `json:"providerID"`
	Name         string       `json:"name"`
	Type         *string      `json:"type,omitempty"`
	Enabled      bool         `json:"enabled"`
	Status       string       `json:"status"`
	Cost         []Cost       `json:"cost"`
	Capabilities Capabilities `json:"capabilities"`
}

// hasTextModality reports whether "text" appears in the capability list.
func hasTextModality(values []string) bool {
	for _, value := range values {
		if value == "text" {
			return true
		}
	}
	return false
}

// modelRefusalReason classifies why a catalog model cannot be routed.
// Returns "" when the model is eligible for routing.
// This is the canonical production classifier; eligible() is its boolean view.
func modelRefusalReason(m Model) string {
	if m.ID == "" {
		return "model id empty"
	}
	if !m.Enabled {
		return "provider not supported"
	}
	if m.Provider != "opencode" && m.Provider != "opencode-go" {
		return "provider not supported"
	}
	if m.Status != "active" && m.Status != "alpha" && m.Status != "beta" {
		return "unknown status"
	}
	if m.Type != nil && *m.Type != "chat" {
		return "not a chat model"
	}
	if len(m.Cost) == 0 {
		return "input/output unknown"
	}
	for _, c := range m.Cost {
		if c.Input == nil || c.Output == nil {
			return "input/output unknown"
		}
		if *c.Input != 0 || *c.Output != 0 {
			return "input/output non-zero"
		}
		if !zeroCache(c.Cache) {
			return "cache unknown or non-zero"
		}
	}
	if !hasTextModality(m.Capabilities.Input) || !hasTextModality(m.Capabilities.Output) {
		return "text input/output unsupported or unknown"
	}
	return ""
}

// routeRefusalReason is a task-specific wrapper around the canonical classifier.
func routeRefusalReason(m Model) string {
	return modelRefusalReason(m)
}

// eligible returns true only when the model passes every routing condition.
func eligible(m Model) bool {
	return modelRefusalReason(m) == ""
}

// refusalReasons evaluates every candidate model and returns per-model refusal
// reasons so diagnostics can show why each model was not selected.
func refusalReasons(models []Model) map[string]string {
	out := make(map[string]string, len(models))
	for _, m := range models {
		if r := modelRefusalReason(m); r != "" {
			out[m.key()] = r
		}
	}
	return out
}

func (m Model) key() string { return m.Provider + "/" + m.ID }
func numericZero(v any) bool {
	switch x := v.(type) {
	case float64:
		return x == 0
	case int:
		return x == 0
	case json.Number:
		f, e := x.Float64()
		return e == nil && f == 0
	default:
		return false
	}
}

// v2.4.2 requires both cache.read and cache.write to be present and zero.
// A missing side, null or unknown value is an unknown price -> stop routing.
func zeroCache(v any) bool {
	x, ok := v.(map[string]any)
	if !ok || len(x) < 2 {
		return false
	}
	read, hasRead := x["read"]
	write, hasWrite := x["write"]
	return hasRead && hasWrite && numericZero(read) && numericZero(write)
}

// pick applies the fixed selection strategy:
// 1. User explicitly specified + compliant model.
// 2. This session's last successful model, if still compliant.
// 3. Other compliant models from the upstream catalog.
// Unknown or failed models never fabricate a success record.
func pick(models []Model, sticky string, blocked map[string]bool, userRequested string) *Model {
	candidates := make([]Model, 0, len(models))
	for _, m := range models {
		if !eligible(m) || blocked[m.key()] {
			continue
		}
		candidates = append(candidates, m)
	}

	// Strategy 1: user explicitly specified and compliant.
	if userRequested != "" {
		for _, m := range candidates {
			if m.ID == userRequested || m.key() == userRequested {
				return &m
			}
		}
	}

	// Strategy 2: this session's last successful model, if still available.
	if sticky != "" {
		for _, m := range candidates {
			if m.key() == sticky {
				return &m
			}
		}
	}

	// Strategy 3: compliant models in catalog order (real success evidence
	// is tracked by the journal/caller, not re-derived here).
	for i := range candidates {
		return &candidates[i]
	}
	return nil
}

// RouteRefusal is a typed, stable reason a request was not routed. It is safe
// to surface to the UI: no credential, prompt or tool payload is included.
type RouteRefusal string

const (
	RouteOK                   RouteRefusal = ""
	RouteUnknownIntent        RouteRefusal = "UNKNOWN_INTENT"
	RouteWebSearchUnavailable RouteRefusal = "WEB_SEARCH_UNAVAILABLE"
	RouteModelUnavailable     RouteRefusal = "MODEL_UNAVAILABLE"
)

// chooseTaskReason is the single selection entry point: it returns the chosen
// model and a typed refusal reason. chooseTask is its boolean-compatible view.
func chooseTaskReason(models []Model, sticky, intent, userRequested string, websearchAvailable bool) (*Model, RouteRefusal) {
	needsTools := false
	switch intent {
	case "", "chat", "write":
	case "work", "document", "research":
		needsTools = true
	default:
		return nil, RouteUnknownIntent
	}
	// Registration alone is never proof of authorization, zero cost or
	// reachability. Until those are observed, research refuses before any
	// session or prompt is created.
	if intent == "research" && !websearchAvailable {
		return nil, RouteWebSearchUnavailable
	}

	candidates := make([]Model, 0, len(models))
	for _, m := range models {
		if !eligible(m) {
			continue
		}
		if needsTools && !m.Capabilities.Tools {
			continue
		}
		candidates = append(candidates, m)
	}
	if userRequested != "" {
		for _, m := range candidates {
			if m.key() == userRequested {
				copy := m
				return &copy, RouteOK
			}
		}
		return nil, RouteModelUnavailable
	}
	if sticky != "" {
		for _, m := range candidates {
			if m.key() == sticky {
				copy := m
				return &copy, RouteOK
			}
		}
	}
	if len(candidates) == 0 {
		return nil, RouteModelUnavailable
	}
	copy := candidates[0]
	return &copy, RouteOK
}

// chooseTask routes by explicit intent with hard prohibitions:
//   - research requires real websearch Provider + tools + cost evidence;
//     otherwise WEB_SEARCH_UNAVAILABLE (never silently degrade).
//   - Unknown intent never falls through to chat routing.
//   - Model name containing "free" is never treated as proof of zero cost.
//   - No paid substitute is ever hidden.
//   - No automatic resubmission of a prompt.
//   - After Admission exists, no model switch to re-run the same task.
//
// chooseTask routes by explicit intent with hard prohibitions:
//   - research requires real websearch Provider + tools + cost evidence;
//     otherwise WEB_SEARCH_UNAVAILABLE (never silently degrade).
//   - Unknown intent never falls through to chat routing.
//   - Model name containing "free" is never treated as proof of zero cost.
//   - No paid substitute is ever hidden.
//   - No automatic resubmission of a prompt.
//   - After Admission exists, no model switch to re-run the same task.
//
// An explicit, canonical providerID/modelID is authoritative: if it is not a
// compliant candidate for this intent, selection fails. Only an *automatic*
// choice may fall back to the sticky model or catalog order.
func chooseTask(models []Model, sticky, text, intent string, userRequested string, websearchAvailable bool) *Model {
	needsTools := false
	switch intent {
	case "", "chat", "write":
	case "work", "document", "research":
		needsTools = true
	default:
		return nil // unknown intent is always refused
	}
	if intent == "research" && !websearchAvailable {
		return nil
	}

	candidates := make([]Model, 0, len(models))
	for _, m := range models {
		if !eligible(m) {
			continue
		}
		if needsTools && !m.Capabilities.Tools {
			continue
		}
		candidates = append(candidates, m)
	}

	// Explicit choice: canonical key only. No fallback, ever.
	if userRequested != "" {
		for _, m := range candidates {
			if m.key() == userRequested {
				copy := m
				return &copy
			}
		}
		return nil
	}

	// Automatic: the session's last compliant model, then catalog order.
	if sticky != "" {
		for _, m := range candidates {
			if m.key() == sticky {
				copy := m
				return &copy
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	copy := candidates[0]
	return &copy
}

// stringsContainsAny reports whether lower contains any of the given terms.
func stringsContainsAny(lower string, terms []string) bool {
	for _, t := range terms {
		if strings.Contains(lower, t) {
			return true
		}
	}
	return false
}
