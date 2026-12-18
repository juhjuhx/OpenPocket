package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// R34-07 registry projection oracle. 15 subcases covering the envelope,
// identity validation, status classification, whitelisting and the settings
// integration. No subcase may pass without asserting real behaviour.

type registryCase struct {
	name       string
	agentsBody string
	skillsBody string
	wsBody     string
	statusCode int

	wantAgents    int
	wantSkills    int
	wantWS        int
	wantAgentSt   RegistryStatus
	wantSkillSt   RegistryStatus
	wantWSSt      RegistryStatus
	wantNoErr     bool
	wantErrSubstr string
}

const locJSON = `"location":{"directory":"/repo/.gate-a1/workspace"}`

func registryServer(t *testing.T, c registryCase) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Every registry read must carry the nested location[directory] query.
		if q := r.URL.Query().Get("location[directory]"); q == "" {
			t.Errorf("%s called without location[directory] query", r.URL.Path)
		}
		if c.statusCode != 0 && c.statusCode != 200 {
			w.WriteHeader(c.statusCode)
			w.Write([]byte(`{"error":"nope"}`))
			return
		}
		switch r.URL.Path {
		case "/api/agent":
			w.Write([]byte(c.agentsBody))
		case "/api/skill":
			w.Write([]byte(c.skillsBody))
		case "/api/websearch/provider":
			w.Write([]byte(c.wsBody))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestR34RegistryProjection(t *testing.T) {
	okAgents := `{` + locJSON + `,"data":[{"id":"build","name":"Build","mode":"primary"},{"id":"hidden-x","name":"Hidden","mode":"subagent","hidden":true}]}`
	okSkills := `{` + locJSON + `,"data":[{"id":"pdf","name":"PDF"},{"id":"docx","name":"DOCX"}]}`
	okWS := `{` + locJSON + `,"data":[{"id":"brave","name":"Brave"}]}`
	empty := `{` + locJSON + `,"data":[]}`

	cases := []registryCase{
		{name: "all available", agentsBody: okAgents, skillsBody: okSkills, wsBody: okWS,
			wantAgents: 1, wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantNoErr: true},
		{name: "empty registries are success", agentsBody: empty, skillsBody: empty, wsBody: empty,
			wantAgentSt: RegistryEmpty, wantSkillSt: RegistryEmpty, wantWSSt: RegistryEmpty, wantNoErr: true},
		{name: "null data is invalid", agentsBody: `{` + locJSON + `,"data":null}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "no data array"},
		{name: "missing data is invalid", agentsBody: `{` + locJSON + `}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "no data array"},
		{name: "missing location is invalid", agentsBody: `{"data":[{"id":"build","name":"Build"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "missing location"},
		{name: "foreign location is refused", agentsBody: `{"location":{"directory":"/elsewhere"},"data":[{"id":"build","name":"Build"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "does not match"},
		{name: "entry without id is invalid", agentsBody: `{` + locJSON + `,"data":[{"name":"NoID"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "without valid id"},
		{name: "empty id is invalid", agentsBody: `{` + locJSON + `,"data":[{"id":"","name":"X"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "without valid id"},
		{name: "duplicate agent id is invalid", agentsBody: `{` + locJSON + `,"data":[{"id":"a","name":"A"},{"id":"a","name":"B"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantErrSubstr: "duplicate id"},
		{name: "duplicate skill id is invalid", agentsBody: okAgents, skillsBody: `{` + locJSON + `,"data":[{"id":"s","name":"S"},{"id":"s","name":"S2"}]}`, wsBody: okWS,
			wantAgents: 1, wantWS: 1,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryRejected, wantWSSt: RegistryAvailable, wantErrSubstr: "duplicate id"},
		{name: "duplicate websearch id is invalid", agentsBody: okAgents, skillsBody: okSkills, wsBody: `{` + locJSON + `,"data":[{"id":"w","name":"W"},{"id":"w","name":"W2"}]}`,
			wantAgents: 1, wantSkills: 2,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryAvailable, wantWSSt: RegistryRejected, wantErrSubstr: "duplicate id"},
		{name: "http error rejects all", agentsBody: okAgents, skillsBody: okSkills, wsBody: okWS, statusCode: 401,
			wantAgentSt: RegistryRejected, wantSkillSt: RegistryRejected, wantWSSt: RegistryRejected},
		{name: "name falls back to id", agentsBody: `{` + locJSON + `,"data":[{"id":"bare","mode":"primary"}]}`, skillsBody: okSkills, wsBody: okWS,
			wantAgents: 1, wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantNoErr: true},
		{name: "hidden agent filtered from projection", agentsBody: `{` + locJSON + `,"data":[{"id":"h","name":"H","hidden":true}]}`, skillsBody: okSkills, wsBody: okWS,
			wantAgents: 0, wantSkills: 2, wantWS: 1,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantNoErr: true},
		{name: "skill path and content not projected", agentsBody: okAgents,
			skillsBody: `{` + locJSON + `,"data":[{"id":"pdf","name":"PDF","path":"/secret/path","content":"SECRET BODY"}]}`, wsBody: okWS,
			wantAgents: 1, wantSkills: 1, wantWS: 1,
			wantAgentSt: RegistryAvailable, wantSkillSt: RegistryAvailable, wantWSSt: RegistryAvailable, wantNoErr: true},
	}

	if len(cases) != 15 {
		t.Fatalf("oracle must define 15 subcases, got %d", len(cases))
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := registryServer(t, c)
			defer s.Close()
			rt := Runtime{Base: s.URL, Client: s.Client(), Location: "/repo/.gate-a1/workspace"}
			proj, errs := rt.projectRegistries(context.Background())

			if got := proj.RegistryStatus["agents"]; got != c.wantAgentSt {
				t.Fatalf("agents status: want %s got %s (%v)", c.wantAgentSt, got, errs["agents"])
			}
			if got := proj.RegistryStatus["skills"]; got != c.wantSkillSt {
				t.Fatalf("skills status: want %s got %s (%v)", c.wantSkillSt, got, errs["skills"])
			}
			if got := proj.RegistryStatus["websearch"]; got != c.wantWSSt {
				t.Fatalf("websearch status: want %s got %s (%v)", c.wantWSSt, got, errs["websearch"])
			}
			if len(proj.Agents) != c.wantAgents {
				t.Fatalf("agents count: want %d got %d", c.wantAgents, len(proj.Agents))
			}
			if len(proj.Skills) != c.wantSkills {
				t.Fatalf("skills count: want %d got %d", c.wantSkills, len(proj.Skills))
			}
			if len(proj.WebsearchProviders) != c.wantWS {
				t.Fatalf("websearch count: want %d got %d", c.wantWS, len(proj.WebsearchProviders))
			}
			if c.wantNoErr && len(errs) != 0 {
				t.Fatalf("unexpected registry errors: %v", errs)
			}
			if c.wantErrSubstr != "" {
				found := false
				for _, msg := range errs {
					if strings.Contains(msg, c.wantErrSubstr) {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected error containing %q, got %v", c.wantErrSubstr, errs)
				}
			}
			// Skill projection must never carry path or content.
			for _, sk := range proj.Skills {
				blob, _ := json.Marshal(sk)
				if strings.Contains(string(blob), "SECRET") || strings.Contains(string(blob), "/secret/path") {
					t.Fatalf("skill projection leaked internal fields: %s", blob)
				}
			}
		})
	}
}

// The settings endpoint must expose the same projection, including per-registry
// status, and must not report "available" when the read failed.
func TestR34RegistrySettingsIntegration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/model":
			w.Write([]byte(`{"data":[{"id":"free","providerID":"opencode","enabled":true,"status":"active","cost":[{"input":0,"output":0,"cache":{"read":0,"write":0}}],"capabilities":{"input":["text"],"output":["text"]}}]}`))
		case "/api/agent":
			w.Write([]byte(`{` + locJSON + `,"data":[{"id":"build","name":"Build","mode":"primary"}]}`))
		case "/api/skill":
			w.WriteHeader(500)
		case "/api/websearch/provider":
			w.Write([]byte(`{` + locJSON + `,"data":[]}`))
		case "/api/integration":
			w.Write([]byte(`{"data":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rt := &Runtime{Base: srv.URL, Client: srv.Client(),
		Location: "/repo/.gate-a1/workspace", Journal: filepath.Join(t.TempDir(), "journal.json")}
	h := newHandler(rt)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/pocket/settings", nil))
	if w.Code != 200 {
		t.Fatalf("settings %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Agents             []AgentInfo               `json:"agents"`
		Skills             []SkillInfo               `json:"skills"`
		WebsearchProviders []WebSearchProvider       `json:"websearch_providers"`
		RegistryStatus     map[string]RegistryStatus `json:"registry_status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Agents) != 1 || out.Agents[0].ID != "build" {
		t.Fatalf("agents not projected: %+v", out.Agents)
	}
	if out.RegistryStatus["agents"] != RegistryAvailable {
		t.Fatalf("agents status: %v", out.RegistryStatus["agents"])
	}
	// A 500 must be rejected, never shown as an empty-but-healthy registry.
	if out.RegistryStatus["skills"] != RegistryRejected {
		t.Fatalf("failed skill registry must be rejected, got %v", out.RegistryStatus["skills"])
	}
	if len(out.Skills) != 0 {
		t.Fatalf("rejected registry must not project stale skills: %+v", out.Skills)
	}
	if out.RegistryStatus["websearch"] != RegistryEmpty {
		t.Fatalf("empty websearch status: %v", out.RegistryStatus["websearch"])
	}
	// Registry availability must not be reported as tool authorization.
	if strings.Contains(w.Body.String(), `"tools_authorized":true`) {
		t.Fatal("registry availability must not imply tool authorization")
	}
}
