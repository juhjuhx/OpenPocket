package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
)

// registerGatewayRoutes registers product endpoints for real Magpie gateway
// metadata and catalog. The key is never accepted via JSON or URL; it comes
// from MAGPIE_GATEWAY_KEY in the environment (GatewayKey).
func registerGatewayRoutes(mux *http.ServeMux, sendJSON func(http.ResponseWriter, int, any), fail func(http.ResponseWriter, int, string)) {
	mux.HandleFunc("GET /pocket/gateways", func(w http.ResponseWriter, r *http.Request) {
		gatewayMu.Lock()
		list := make([]GatewayProfile, 0, len(gatewayProfiles))
		for _, p := range gatewayProfiles {
			list = append(list, *p)
		}
		gatewayMu.Unlock()
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		sendJSON(w, 200, map[string]any{
			"gateways":   list,
			"keyEnv":    GatewayKeyEnv,
			"keyPresent": func() bool { _, err := GatewayKey(); return err == nil }(),
		})
	})

	mux.HandleFunc("POST /pocket/gateways", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID      string `json:"id"`
			Label   string `json:"label"`
			BaseURL string `json:"baseURL"`
			KeyName string `json:"keyName"`
		}
		if err := decodeRequest(w, r, 4096, &in); err != nil {
			fail(w, 400, "invalid gateway profile")
			return
		}
		p, err := AddGatewayProfile(in.ID, in.Label, in.BaseURL, in.KeyName)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		sendJSON(w, 200, map[string]any{"gateway": p})
	})

	mux.HandleFunc("GET /pocket/gateways/{id}/catalog", func(w http.ResponseWriter, r *http.Request) {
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
			sendJSON(w, 200, map[string]any{
				"state": "unavailable", "reason": err.Error(),
				"models": []any{}, "groups": []any{},
			})
			return
		}
		a := NewMagpieAdapter(p.BaseURL, key, 3*time.Second)
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		models, err := a.Catalog(ctx)
		if err != nil {
			sendJSON(w, 200, map[string]any{
				"state": "unavailable", "reason": "catalog unavailable: " + err.Error(),
				"models": []any{}, "groups": []any{},
			})
			return
		}
		groupList := []MagpieModel{}
		chatList := []MagpieModel{}
		for _, m := range models {
			if m.IsGroup() {
				groupList = append(groupList, m)
			} else {
				chatList = append(chatList, m)
			}
		}
		sendJSON(w, 200, map[string]any{
			"state": "available",
			"models": chatList,
			"groups": groupList,
			"count": len(models),
			"keyEnv": GatewayKeyEnv,
		})
	})
}

// GatewayCatalogState returns a four-state label for UI binding.
func GatewayCatalogState(err error, count int) string {
	if err != nil {
		return "error"
	}
	if count == 0 {
		return "empty"
	}
	return "success"
}

// GatewayKeyNameOrDefault normalizes the app-named key for Usage accounting.
func GatewayKeyNameOrDefault(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return "magpie-openpocket"
	}
	if strings.HasPrefix(key, "magpie-") {
		return key
	}
	return "magpie-" + key
}

var errNoGateway = errors.New("no gateway profile")

// Ensure JSON encoding is referenced so vet does not flag dead import in
// builds where handlers are inlined by the linker.
var _ = json.Marshal
