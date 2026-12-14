// health.go — R33.9 T05 / R33.9 I04: single health snapshot SSOT for
// /pocket/status, /pocket/settings and /pocket/diagnostics.
//
// All fields are OBSERVED facts, not config presence. live/mode are kept
// for backward compatibility but never mean turn readiness.
//
// Each field permits UNKNOWN / NOT_MEASURED when the underlying observation
// could not be performed. The Go Bridge never guesses Android child-process
// liveness; the Android host owns its process observation.
//
// Network failure and auth rejection are distinct:
//   - 401/403 HTTP response  => port reachable, auth rejected
//   - connection refused/timeout => port reachability unknown, auth unknown
package main

import (
	"net/http"
	"time"
)

// healthFieldState is a tri-state observed field: reachable / rejected /
// not_measured / unknown.
type healthFieldState string

const (
	HealthReachable   healthFieldState = "reachable"
	HealthRejected    healthFieldState = "rejected"
	HealthNotMeasured healthFieldState = "not_measured"
	HealthUnknown     healthFieldState = "unknown"
)

// HealthSnapshot is the single source of truth for runtime/bridge health.
// It is built once per request and consumed by status, settings and diagnostics.
type HealthSnapshot struct {
	SnapshotGeneration         int64
	LastProbeAt                string
	BinaryPackagedSHA          string
	BinaryVersionObserved      string
	RuntimeProcessState        healthFieldState
	RuntimePID                 int
	RuntimePortState           healthFieldState
	RuntimeAuthState           healthFieldState
	BridgeProcessState         healthFieldState
	BridgePortState            healthFieldState
	BridgeAuthState            healthFieldState
	JournalState               string
	CatalogState               string
	CatalogModelCount          int
	EligibleModelCount         int
	EligibleModels             []string
	ProviderAuthorizationState healthFieldState
	ProviderConnectionPresent  bool
	Agents                     []AgentInfo
	Skills                     []SkillInfo
	WebsearchProviders         []WebSearchProvider
	RegistryStatus             map[string]RegistryStatus
	LastTurnState              string
	LastErrorCode              string
	LastErrorStage             string
	ReadyForSubmission         bool
	ReadinessReason            string
}

// buildHealthSnapshot observes bridge/runtime/process/port/auth/journal/catalog
// state and returns a single immutable snapshot. No field is guessed; fields
// that cannot be measured are NOT_MEASURED or UNKNOWN.
func buildHealthSnapshot(r *http.Request, rt *Runtime, store *JournalStore) HealthSnapshot {
	digest, version := observedBinaryIdentity()
	h := HealthSnapshot{
		BinaryPackagedSHA:          digest,
		BinaryVersionObserved:      version,
		SnapshotGeneration:         time.Now().UnixNano(),
		LastProbeAt:                time.Now().UTC().Format(time.RFC3339Nano),
		RuntimeProcessState:        HealthNotMeasured,
		RuntimePID:                 0,
		RuntimePortState:           HealthNotMeasured,
		RuntimeAuthState:           HealthNotMeasured,
		BridgeProcessState:         HealthReachable, // this handler is served by the live bridge
		BridgePortState:            HealthReachable, // the request reached this handler on the loopback port
		BridgeAuthState:            HealthReachable, // local-auth middleware admitted the request
		JournalState:               "off",
		CatalogState:               "not_probed",
		CatalogModelCount:          0,
		EligibleModelCount:         0,
		ProviderAuthorizationState: HealthUnknown,
		LastTurnState:              "",
		LastErrorCode:              "",
		LastErrorStage:             "",
		ReadyForSubmission:         false,
	}

	if store != nil {
		if store.Broken() != nil {
			h.JournalState = "unavailable"
		} else {
			h.JournalState = "ok"
			snap := store.snapshot()
			_ = snap // journal counts consumed by caller if needed
		}
	}

	// Probe runtime auth + catalog ONCE, reused by all consumers (RG339-05:
	// the previous version probed twice — once here and again for eligibility).
	// Network failure and auth rejection are distinct states:
	//   HTTP 401/403 response   => port reachable, auth rejected
	//   connection refused/timeout => port reachability unknown, auth unknown
	authenticated, probedModels, detail, outcome := probeRuntime(r.Context(), rt)
	catalogCount := len(probedModels)
	h.RuntimeAuthState = HealthUnknown
	h.RuntimePortState = HealthUnknown
	switch outcome {
	case ProbeOK:
		h.RuntimeAuthState = HealthReachable
		h.RuntimePortState = HealthReachable
	case ProbeAuthRejected:
		// The runtime answered 401/403: the port is up, the credential is wrong.
		h.RuntimePortState = HealthReachable
		h.RuntimeAuthState = HealthRejected
		h.LastErrorStage = "runtime_auth"
		h.LastErrorCode = detail
	case ProbeServerError:
		// F10: the runtime answered, but with a fault. The port is reachable and
		// the credential was not refused — reporting this as "auth rejected"
		// sends the user chasing a credential problem that does not exist.
		h.RuntimePortState = HealthReachable
		h.RuntimeAuthState = HealthUnknown
		h.LastErrorStage = "runtime_error"
		h.LastErrorCode = detail
	case ProbeUnreachable:
		h.RuntimePortState = HealthUnknown
		h.RuntimeAuthState = HealthUnknown
		h.LastErrorStage = "network"
		h.LastErrorCode = detail
	case ProbeUnconfigured:
		h.LastErrorStage = "config"
		h.LastErrorCode = detail
	}

	h.CatalogModelCount = catalogCount
	if catalogCount > 0 && authenticated {
		h.CatalogState = "available"
	} else if catalogCount == 0 && authenticated {
		h.CatalogState = "empty"
	} else {
		h.CatalogState = "not_probed"
	}

	// Eligibility is computed from the SAME single probe result — no second
	// catalog read, no context to leak.
	eligibleCount := 0
	h.EligibleModels = []string{}
	for _, m := range probedModels {
		if eligible(m) {
			eligibleCount++
			h.EligibleModels = append(h.EligibleModels, m.key())
		}
	}
	h.EligibleModelCount = eligibleCount

	ready := rt != nil &&
		h.RuntimeAuthState == HealthReachable &&
		h.CatalogState == "available" &&
		eligibleCount > 0 &&
		h.JournalState == "ok"
	h.ReadyForSubmission = ready

	// Populate capability snapshot fields when the runtime is reachable.
	// These come from the same single probe result context; if the runtime
	// is not reachable they remain empty/false (unknown).
	if authenticated && rt != nil {
		ctx := r.Context()
		// One registry projection feeds both the settings snapshot and the Tools
		// page. A registry that fails is reported as rejected with an empty list;
		// a previous success is never kept as if it were current.
		proj, _ := rt.projectRegistries(ctx)
		h.Agents = proj.Agents
		h.Skills = proj.Skills
		h.WebsearchProviders = proj.WebsearchProviders
		h.RegistryStatus = proj.RegistryStatus
		if ints, e := rt.integrations(ctx); e == nil {
			for _, it := range ints {
				if it.ConnectionPresent {
					h.ProviderConnectionPresent = true
					break
				}
			}
		}
	} else {
		h.RegistryStatus = map[string]RegistryStatus{
			"agents": RegistryNotProbed, "skills": RegistryNotProbed, "websearch": RegistryNotProbed,
		}
	}

	h.ReadinessReason = readinessReason(h, ready, catalogCount, authenticated)

	return h
}

// readinessReason explains why ready_for_submission is true or false, using
// only observed facts. It never invents an explanation when the bridge cannot
// observe the runtime.
func readinessReason(h HealthSnapshot, ready bool, catalogCount int, authenticated bool) string {
	if ready {
		return "runtime reachable, catalog available, eligible model present, journal ok"
	}
	if rtNotConfigured := h.RuntimeAuthState == HealthUnknown && h.RuntimePortState == HealthUnknown && h.LastErrorStage == "config"; rtNotConfigured {
		return "runtime not configured"
	}
	if h.RuntimeAuthState == HealthRejected {
		return "runtime authentication rejected"
	}
	if h.RuntimeAuthState == HealthUnknown && h.LastErrorStage == "network" {
		return "runtime unreachable"
	}
	if h.RuntimeAuthState == HealthUnknown && h.LastErrorStage == "runtime_error" {
		return "runtime server error"
	}
	if !authenticated {
		return "runtime not authenticated"
	}
	if catalogCount == 0 {
		return "runtime catalog empty"
	}
	if h.JournalState != "ok" {
		return "journal unavailable"
	}
	return "no eligible zero-price model in catalog"
}
