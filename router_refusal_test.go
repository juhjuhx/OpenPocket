package main

import (
	"testing"
)

// T07 MODEL_AND_PROVIDER_GATE: refusal reason classification for each model.
// Classifies why a model from the pinned OpenCode 2.4.2 catalog cannot be routed.
var chatType = "chat"

func TestModelRefusalReasonEligible(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Name: "Free", Enabled: true, Status: "active", Type: &chatType,
		Cost:         []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "" {
		t.Fatalf("eligible model should have empty refusal, got %q", got)
	}
}

func TestModelRefusalReasonDisabled(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: false, Status: "active", Type: &chatType,
		Cost:         []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "provider not supported" {
		t.Fatalf("disabled model should refuse 'provider not supported', got %q", got)
	}
}

func TestModelRefusalReasonWrongProvider(t *testing.T) {
	m := Model{ID: "free", Provider: "openrouter", Enabled: true, Status: "active", Type: &chatType,
		Cost:         []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "provider not supported" {
		t.Fatalf("wrong provider should refuse 'provider not supported', got %q", got)
	}
}

func TestModelRefusalReasonUnknownStatus(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "deprecated", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := routeRefusalReason(m); got != "unknown status" {
		t.Fatalf("unknown status should refuse 'unknown status', got %q", got)
	}
}

func TestModelRefusalReasonNoCost(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Type: &chatType, Cost: []Cost{}}
	if got := routeRefusalReason(m); got != "input/output unknown" {
		t.Fatalf("no cost should refuse 'input/output unknown', got %q", got)
	}
}

func TestModelRefusalReasonNonZeroCost(t *testing.T) {
	in := float64(0.001)
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Type: &chatType,
		Cost:         []Cost{{Input: &in, Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "input/output non-zero" {
		t.Fatalf("non-zero input should refuse 'input/output non-zero', got %q", got)
	}
}

func TestModelRefusalReasonCacheMissing(t *testing.T) {
	m := Model{ID: "free", Provider: "opencode", Enabled: true, Status: "active", Type: &chatType,
		Cost:         []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "cache unknown or non-zero" {
		t.Fatalf("missing cache write should refuse 'cache unknown or non-zero', got %q", got)
	}
}

func TestModelRefusalReasonEmptyID(t *testing.T) {
	m := Model{Provider: "opencode", Enabled: true, Status: "active", Cost: []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}}}
	if got := routeRefusalReason(m); got != "model id empty" {
		t.Fatalf("empty id should refuse 'model id empty', got %q", got)
	}
}

func TestModelRefusalReasonNotChat(t *testing.T) {
	embedType := "embed"
	m := Model{ID: "embed", Provider: "opencode", Enabled: true, Status: "active", Type: &embedType,
		Cost:         []Cost{{Input: new(float64), Output: new(float64), Cache: map[string]any{"read": float64(0), "write": float64(0)}}},
		Capabilities: Capabilities{Input: []string{"text"}, Output: []string{"text"}}}
	if got := routeRefusalReason(m); got != "not a chat model" {
		t.Fatalf("non-chat type should refuse 'not a chat model', got %q", got)
	}
}
