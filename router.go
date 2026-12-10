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
type Model struct {
	ID           string `json:"id"`
	Provider     string `json:"providerID"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	Status       string `json:"status"`
	Cost         []Cost `json:"cost"`
	Capabilities struct {
		Tools  bool     `json:"tools"`
		Search bool     `json:"search"`
		Input  []string `json:"input"`
	} `json:"capabilities"`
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

// Explicit work intent requires tool support; normal text uses the existing router.
func chooseTask(models []Model, sticky, text, intent string) *Model {
	switch intent {
	case "", "chat", "write":
		return choose(models, sticky, text)
	case "research":
		// Research requires declared search capability; never route general text as research.
		var best *Model
		for _, m := range models {
			if !m.Capabilities.Search || !eligible(m) {
				continue
			}
			if sticky == "" || m.key() == sticky {
				return &m
			}
			if best == nil {
				copy := m
				best = &copy
			}
		}
		return best
	case "work", "document":
		var best *Model
		for _, m := range models {
			if !m.Capabilities.Tools || !eligible(m) {
				continue
			}
			if sticky == "" || m.key() == sticky {
				return &m
			}
			if best == nil {
				copy := m
				best = &copy
			}
		}
		return best
	default:
		// Unknown intent -> Unavailable, never fall through to chat routing.
		return nil
	}
}

// modelRefusalReason classifies why a catalog model cannot be routed (RG339-05).
// Shared production classifier: used by health/settings diagnostics; router
// gating itself remains eligible() so behavior is unchanged.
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
	return ""
}
