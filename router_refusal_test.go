package main

import (
	"testing"
)

// T07 MODEL_AND_PROVIDER_GATE: refusal reason classification for each model.
// Classifies why a model from the pinned OpenCode 2.4.2 catalog cannot be routed.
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

func TestModelRefusalReasonEligible(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Name: "Free", Enabled: true, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "" {
		t.Fatalf("eligible model should have empty refusal, got %q", got)
	}
}

func TestModelRefusalReasonDisabled(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: false, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "provider not supported" {
		t.Fatalf("disabled model should refuse 'provider not supported', got %q", got)
	}
}

func TestModelRefusalReasonWrongProvider(t *testing.T) {
	m := Model{ID: "free", Provider: "openrouter", Enabled: true, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "provider not supported" {
		t.Fatalf("wrong provider should refuse 'provider not supported', got %q", got)
	}
}

func TestModelRefusalReasonUnknownStatus(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "deprecated", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "unknown status" {
		t.Fatalf("unknown status should refuse 'unknown status', got %q", got)
	}
}

func TestModelRefusalReasonNoCost(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Cost: []Cost{}}
	if got := modelRefusalReason(m); got != "input/output unknown" {
		t.Fatalf("no cost should refuse 'input/output unknown', got %q", got)
	}
}

func TestModelRefusalReasonNonZeroCost(t *testing.T) {
	in := float64(0.001)
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Cost: []Cost{{Input: &in, Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "input/output non-zero" {
		t.Fatalf("non-zero input should refuse 'input/output non-zero', got %q", got)
	}
}

func TestModelRefusalReasonCacheMissing(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0)}}}}
	if got := modelRefusalReason(m); got != "cache unknown or non-zero" {
		t.Fatalf("missing cache write should refuse 'cache unknown or non-zero', got %q", got)
	}
}

func TestModelRefusalReasonEmptyID(t *testing.T) {
	m := Model{Provider: "opencode", Enabled: true, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := modelRefusalReason(m); got != "model id empty" {
		t.Fatalf("empty id should refuse 'model id empty', got %q", got)
	}
}
