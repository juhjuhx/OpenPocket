package main

// TASK-R34-02 / R34-07: real Runtime capability snapshot.
//
// Every query goes through Runtime.call() against the pinned OpenCode v2.4.2
// runtime, scoped to this product's workspace with the same location[directory]
// query the session API uses. The response envelope is {location:{directory},
// data:[...]}; a reply whose location does not match this workspace is refused
// rather than projected onto the current UI.
//
// Only whitelisted identity fields leave this file. Agent request headers,
// system prompts, permission resources, skill paths/content and any credential
// material are never returned, logged or exported.

import (
	"context"
	"errors"
	"net/url"
)

// RegistryStatus is the observed state of one runtime registry.
// "available" means a non-empty directory was read successfully. It never
// means the corresponding tools are authorized or will succeed.
type RegistryStatus string

const (
	RegistryNotProbed RegistryStatus = "not_probed"
	RegistryAvailable RegistryStatus = "available"
	RegistryEmpty     RegistryStatus = "empty"
	RegistryRejected  RegistryStatus = "rejected"
	RegistryUnknown   RegistryStatus = "unknown"
)

// AgentInfo is a whitelisted observation of a registered OpenCode agent.
type AgentInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Mode   string `json:"mode"`
	Hidden bool   `json:"hidden,omitempty"`
}

// SkillInfo is a whitelisted observation of a skill. Only identity is exposed:
// the raw path and content are deliberately absent.
type SkillInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WebSearchProvider is a whitelisted observation of a registered websearch
// provider. Registration is not availability.
type WebSearchProvider struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// registryEnvelope is the shared runtime envelope for registry reads.
type registryEnvelope struct {
	Location struct {
		Directory string `json:"directory"`
	} `json:"location"`
	Data []map[string]any `json:"data"`
}

// registryLocation returns the workspace path to send as location[directory].
func (rt Runtime) registryLocation() string {
	if rt.APILocation != "" {
		return rt.APILocation
	}
	return rt.Location
}

// readRegistry performs one location-scoped registry read and validates the
// envelope. A missing/null data array is an invalid reply; an empty array is a
// successful empty directory.
func (rt Runtime) readRegistry(ctx context.Context, path string) ([]map[string]any, error) {
	p := path
	if loc := rt.registryLocation(); loc != "" {
		// The pinned runtime expects the nested query form location[directory]=…
		// A flat ?location=… is rejected with InvalidRequestError.
		p += "?location%5Bdirectory%5D=" + url.QueryEscape(loc)
	}
	// Data is decoded as a pointer-to-slice so "data": null is distinguishable
	// from an omitted field and from an empty array.
	var out struct {
		Location struct {
			Directory string `json:"directory"`
		} `json:"location"`
		Data *[]map[string]any `json:"data"`
	}
	if e := rt.call(ctx, "GET", p, nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("registry reply has no data array")
	}
	if rt.Location != "" {
		if out.Location.Directory == "" {
			return nil, errors.New("registry reply missing location")
		}
		if !rt.locationMatches(out.Location.Directory) {
			return nil, errors.New("registry reply location does not match this workspace")
		}
	}
	return *out.Data, nil
}

// identityOf extracts and validates a registry identity. A missing or
// non-string id makes the whole reply invalid: it cannot be projected.
func identityOf(m map[string]any, idKey, nameKey string) (id, name string, ok bool) {
	rawID, has := m[idKey]
	if !has {
		return "", "", false
	}
	id, isString := rawID.(string)
	if !isString || id == "" {
		return "", "", false
	}
	if rawName, hasName := m[nameKey]; hasName {
		if s, isString := rawName.(string); isString {
			name = s
		}
	}
	if name == "" {
		name = id
	}
	return id, name, true
}

// agents returns the agent registry, its observed status, and any error.
func (rt Runtime) agents(ctx context.Context) ([]AgentInfo, RegistryStatus, error) {
	rows, e := rt.readRegistry(ctx, "/api/agent")
	if e != nil {
		return nil, RegistryRejected, e
	}
	out := make([]AgentInfo, 0, len(rows))
	seen := map[string]bool{}
	for _, m := range rows {
		id, name, ok := identityOf(m, "id", "name")
		if !ok {
			return nil, RegistryRejected, errors.New("agent registry entry without valid id")
		}
		if seen[id] {
			return nil, RegistryRejected, errors.New("agent registry contains duplicate id")
		}
		seen[id] = true
		info := AgentInfo{ID: id, Name: name}
		if s, ok := m["mode"].(string); ok {
			info.Mode = s
		}
		if b, ok := m["hidden"].(bool); ok {
			info.Hidden = b
		}
		out = append(out, info)
	}
	if len(out) == 0 {
		return out, RegistryEmpty, nil
	}
	return out, RegistryAvailable, nil
}

// skills returns the skill registry. Only id/name are projected.
func (rt Runtime) skills(ctx context.Context) ([]SkillInfo, RegistryStatus, error) {
	rows, e := rt.readRegistry(ctx, "/api/skill")
	if e != nil {
		return nil, RegistryRejected, e
	}
	out := make([]SkillInfo, 0, len(rows))
	seen := map[string]bool{}
	for _, m := range rows {
		id, name, ok := identityOf(m, "id", "name")
		if !ok {
			return nil, RegistryRejected, errors.New("skill registry entry without valid id")
		}
		if seen[id] {
			return nil, RegistryRejected, errors.New("skill registry contains duplicate id")
		}
		seen[id] = true
		out = append(out, SkillInfo{ID: id, Name: name})
	}
	if len(out) == 0 {
		return out, RegistryEmpty, nil
	}
	return out, RegistryAvailable, nil
}

// websearchProviders returns the registered websearch providers. A non-empty
// registry proves registration only, never availability or authorization.
func (rt Runtime) websearchProviders(ctx context.Context) ([]WebSearchProvider, RegistryStatus, error) {
	rows, e := rt.readRegistry(ctx, "/api/websearch/provider")
	if e != nil {
		return nil, RegistryRejected, e
	}
	out := make([]WebSearchProvider, 0, len(rows))
	seen := map[string]bool{}
	for _, m := range rows {
		id, name, ok := identityOf(m, "id", "name")
		if !ok {
			return nil, RegistryRejected, errors.New("websearch registry entry without valid id")
		}
		if seen[id] {
			return nil, RegistryRejected, errors.New("websearch registry contains duplicate id")
		}
		seen[id] = true
		out = append(out, WebSearchProvider{ID: id, Name: name})
	}
	if len(out) == 0 {
		return out, RegistryEmpty, nil
	}
	return out, RegistryAvailable, nil
}

// RegistryProjection is the single object the settings snapshot and the Tools
// page consume. No second registry or parallel state machine exists.
type RegistryProjection struct {
	Agents             []AgentInfo               `json:"agents"`
	Skills             []SkillInfo               `json:"skills"`
	WebsearchProviders []WebSearchProvider       `json:"websearch_providers"`
	RegistryStatus     map[string]RegistryStatus `json:"registry_status"`
}

// visibleAgents filters hidden agents out of the general UI projection.
func visibleAgents(in []AgentInfo) []AgentInfo {
	out := make([]AgentInfo, 0, len(in))
	for _, a := range in {
		if a.Hidden {
			continue
		}
		out = append(out, a)
	}
	return out
}

// projectRegistries reads all three registries once. A failing registry is
// reported as rejected with an empty list; it never keeps a stale success.
func (rt Runtime) projectRegistries(ctx context.Context) (RegistryProjection, map[string]string) {
	p := RegistryProjection{
		Agents:             []AgentInfo{},
		Skills:             []SkillInfo{},
		WebsearchProviders: []WebSearchProvider{},
		RegistryStatus:     map[string]RegistryStatus{},
	}
	errs := map[string]string{}

	ags, st, e := rt.agents(ctx)
	p.RegistryStatus["agents"] = st
	if e != nil {
		errs["agents"] = e.Error()
	}
	p.Agents = visibleAgents(ags)

	sks, st, e := rt.skills(ctx)
	p.RegistryStatus["skills"] = st
	if e != nil {
		errs["skills"] = e.Error()
	}
	p.Skills = sks

	ws, st, e := rt.websearchProviders(ctx)
	p.RegistryStatus["websearch"] = st
	if e != nil {
		errs["websearch"] = e.Error()
	}
	p.WebsearchProviders = ws

	return p, errs
}

// ProviderInfo is a whitelisted observation of a runtime provider.
type ProviderInfo struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Activation    string `json:"activation"`
	IntegrationID string `json:"integrationID"`
}

// IntegrationMethod is a whitelisted observation of an integration method.
type IntegrationMethod struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Label string `json:"label"`
}

// IntegrationInfo is a whitelisted observation of an integration. The presence
// of a connection is an observation; it is not proof that inference works.
type IntegrationInfo struct {
	ID                string              `json:"id"`
	Name              string              `json:"name"`
	Methods           []IntegrationMethod `json:"methods"`
	ConnectionPresent bool                `json:"connection_present"`
	NeedsAuth         bool                `json:"needs_auth"`
}

// providers queries the provider registry via GET /api/provider.
func (rt Runtime) providers(ctx context.Context) ([]ProviderInfo, error) {
	var out struct {
		Data []ProviderInfo `json:"data"`
	}
	if e := rt.call(ctx, "GET", "/api/provider", nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("provider reply has no data array")
	}
	return out.Data, nil
}

// integrations queries the integration registry via GET /api/integration.
func (rt Runtime) integrations(ctx context.Context) ([]IntegrationInfo, error) {
	var out struct {
		Data []IntegrationInfo `json:"data"`
	}
	if e := rt.call(ctx, "GET", "/api/integration", nil, &out); e != nil {
		return nil, e
	}
	if out.Data == nil {
		return nil, errors.New("integration reply has no data array")
	}
	return out.Data, nil
}
