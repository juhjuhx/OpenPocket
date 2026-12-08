// health.go — R33.9 T05: single health snapshot SSOT for /pocket/status,
// /pocket/settings and /pocket/diagnostics.
//
// All fields are OBSERVED facts, not config presence. live/mode are kept
// for backward compatibility but never mean turn readiness.
//
// Each field permits UNKNOWN / NOT_MEASURED when the underlying observation
// could not be performed. The Go Bridge never guesses Android child-process
// liveness; the Android host owns its process observation.
package main

import (
	"context"
	"net/http"
	"time"
)

// healthFieldState is a tri-state observed field: reachable / rejected /
// not_measured / unknown.
type healthFieldState string

const (
	HealthReachable    healthFieldState = "reachable"
	HealthRejected     healthFieldState = "rejected"
	HealthNotMeasured  healthFieldState = "not_measured"
	HealthUnknown      healthFieldState = "unknown"
)

// HealthSnapshot is the single source of truth for runtime/bridge health.
// It is built once per request and consumed by status, settings and diagnostics.
type HealthSnapshot struct {
	SnapshotGeneration          int64
	LastProbeAt                 string
	BinaryPackagedSHA           string
	BinaryVersionObserved       string
	RuntimeProcessState         healthFieldState
	RuntimePID                  int
	RuntimePortState            healthFieldState
	RuntimeAuthState            healthFieldState
	BridgeProcessState          healthFieldState
	BridgePortState             healthFieldState
	BridgeAuthState             healthFieldState
	JournalState                string
	CatalogState                string
	CatalogModelCount           int
	EligibleModelCount          int
	ProviderAuthorizationState  healthFieldState
	LastTurnState               string
	LastErrorCode               string
	LastErrorStage              string
	ReadyForSubmission          bool
}

// buildHealthSnapshot observes bridge/runtime/process/port/auth/journal/catalog
// state and returns a single immutable snapshot. No field is guessed; fields
// that cannot be measured are NOT_MEASURED or UNKNOWN.
func buildHealthSnapshot(r *http.Request, rt *Runtime, store *JournalStore) HealthSnapshot {
	h := HealthSnapshot{
		SnapshotGeneration:          time.Now().UnixNano(),
		LastProbeAt:                 time.Now().UTC().Format(time.RFC3339Nano),
		BinaryPackagedSHA:           "",
		BinaryVersionObserved:       "",
		RuntimeProcessState:         HealthNotMeasured,
		RuntimePID:                  0,
		RuntimePortState:            HealthNotMeasured,
		RuntimeAuthState:            HealthNotMeasured,
		BridgeProcessState:          HealthReachable, // this handler is served by the live bridge
		BridgePortState:             HealthReachable, // the request reached this handler on the loopback port
		BridgeAuthState:             HealthReachable, // local-auth middleware admitted the request
		JournalState:                "off",
		CatalogState:                "not_probed",
		CatalogModelCount:           0,
		EligibleModelCount:          0,
		ProviderAuthorizationState:  HealthUnknown,
		LastTurnState:               "",
		LastErrorCode:               "",
		LastErrorStage:              "",
		ReadyForSubmission:          false,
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

	// Probe runtime auth + catalog once, reused by all consumers.
	authenticated, catalogCount, detail := probeRuntimeAuth(r.Context(), rt)
	h.RuntimeAuthState = HealthUnknown
	h.RuntimePortState = HealthUnknown
	if rt != nil && rt.Base != "" {
		if authenticated {
			h.RuntimeAuthState = HealthReachable
			h.RuntimePortState = HealthReachable
		} else {
			h.RuntimeAuthState = HealthRejected
			// 401 means port is reachable but auth rejected; never "unreachable"
			if detail != "" {
				h.LastErrorStage = "runtime_auth"
				h.LastErrorCode = detail
			}
		}
	}

	h.CatalogModelCount = catalogCount
	if catalogCount > 0 && authenticated {
		h.CatalogState = "available"
	} else if catalogCount == 0 && authenticated {
		h.CatalogState = "empty"
	} else {
		h.CatalogState = "not_probed"
	}

	eligibleCount := 0
	if h.CatalogState == "available" {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		if ms, e := rt.models(ctx); e == nil {
			for _, m := range ms {
				if eligible(m) {
					eligibleCount++
				}
			}
		}
		cancel()
	}
	h.EligibleModelCount = eligibleCount

	ready := rt != nil &&
		h.RuntimeAuthState == HealthReachable &&
		h.CatalogState == "available" &&
		eligibleCount > 0 &&
		h.JournalState == "ok"
	h.ReadyForSubmission = ready

	return h
}