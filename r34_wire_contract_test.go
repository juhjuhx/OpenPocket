package main

import (
	"encoding/json"
	"testing"
)

// Real v2.4.2 wire shape, not model() or another fixture helper. Keep absent type absent.
func TestR34WireEligibility(t *testing.T) {
	const valid = `{"id":"free","providerID":"opencode","enabled":true,"status":"active","capabilities":{"tools":true,"input":["text","image"],"output":["text"]},"cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}]}`
	type object = map[string]any
	cases := []struct {
		name   string
		change func(object)
		want   bool
	}{
		{"omitted type", func(m object) {}, true},
		{"explicit chat", func(m object) { m["type"] = "chat" }, true},
		{"image", func(m object) { m["type"] = "image" }, false},
		{"video", func(m object) { m["type"] = "video" }, false},
		{"decision", func(m object) { m["type"] = "decision" }, false},
		{"future type", func(m object) { m["type"] = "unknown-future" }, false},
		{"explicit empty type", func(m object) { m["type"] = "" }, false},
		{"missing input", func(m object) { delete(m["capabilities"].(object), "input") }, false},
		{"missing output", func(m object) { delete(m["capabilities"].(object), "output") }, false},
		{"nontext input", func(m object) { m["capabilities"].(object)["input"] = []string{"image"} }, false},
		{"nontext output", func(m object) { m["capabilities"].(object)["output"] = []string{"image"} }, false},
		{"no tools chat", func(m object) { m["capabilities"].(object)["tools"] = false }, true},
		{"disabled", func(m object) { m["enabled"] = false }, false},
		{"unknown status", func(m object) { m["status"] = "deprecated" }, false},
		{"unapproved provider", func(m object) { m["providerID"] = "other" }, false},
		{"empty id", func(m object) { m["id"] = "" }, false},
		{"empty cost", func(m object) { m["cost"] = []object{} }, false},
		{"missing input price", func(m object) { delete(m["cost"].([]any)[0].(object), "input") }, false},
		{"null output price", func(m object) { m["cost"].([]any)[0].(object)["output"] = nil }, false},
		{"paid input", func(m object) { m["cost"].([]any)[0].(object)["input"] = 0.001 }, false},
		{"negative output", func(m object) { m["cost"].([]any)[0].(object)["output"] = -1 }, false},
		{"missing cache write", func(m object) { delete(m["cost"].([]any)[0].(object)["cache"].(object), "write") }, false},
		{"null cache read", func(m object) { m["cost"].([]any)[0].(object)["cache"].(object)["read"] = nil }, false},
		{"paid cache", func(m object) { m["cost"].([]any)[0].(object)["cache"].(object)["write"] = 1 }, false},
		{"unknown cache string", func(m object) { m["cost"].([]any)[0].(object)["cache"].(object)["read"] = "0" }, false},
		{"paid second tier", func(m object) {
			m["cost"] = append(m["cost"].([]any), object{"tier": object{"type": "context", "size": 100000}, "input": 1, "output": 0, "cache": object{"read": 0, "write": 0}})
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw object
			if err := json.Unmarshal([]byte(valid), &raw); err != nil {
				t.Fatal(err)
			}
			tc.change(raw)
			wire, err := json.Marshal(raw)
			if err != nil {
				t.Fatal(err)
			}
			var m Model
			if err = json.Unmarshal(wire, &m); err != nil {
				t.Fatal(err)
			}
			if got := eligible(m); got != tc.want {
				t.Errorf("eligible=%v want %v", got, tc.want)
			}
			if got := modelRefusalReason(m); (got == "") != tc.want {
				t.Errorf("refusal=%q want eligible=%v", got, tc.want)
			}
		})
	}
}
