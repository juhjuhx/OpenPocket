# CONTRACT.md — OPENPOCKET-LITE contracts (R31 active)

This file records cross-module contracts used by R31 Lite. It does NOT invent new contracts.
Authoritative sources: `RUNTIME_LOCK.json`, `docs/product/DECISIONS.md` (D-001..D-007). C1 Direct Provider contracts (R17) moved to historical evidence only per R31-07 — `docs/product/DECISIONS.md` D-002; C1 source removed from working tree (commit `9d15957`); C1 ADRs `C1_DIRECT_PROVIDER_ADR.md`/`C1_MVP_ACCEPTANCE.md`/`C1_NEXT_BUILDER.md` retained as archived history only, not active dispatch.

## Provider (Direct Provider — iOS C1 — SUPERSEDED per R31-07; historical evidence only)
- C1 Direct Provider source removed from active build per R31-07 (commit `9d15957`). `C1ProviderConfiguration`, `C1OriginGuard`, `C1AdmissionReceipt`, `C1Client`, `C1Persistence` no longer exist in Lite product source. Do not reference as active contracts.

## Turn / Admission / Ownership (C1 — SUPERSEDED per R31-07; historical evidence only)
- C1Client/C1Persistence removed per R31-07. No auto-resend / unknown-as-success logic carried into Lite active path. Lite four-state/outcome path to be defined under R31-14.

## Context (C1 — SUPERSEDED per R31-07; historical evidence only)
- C1 canonical `serializedPayload` retired per R31-07. Lite context budget/TBD under R31-10/R31-14.

## Android Standalone (R09 baseline, frozen APK `1ceec623…59e5`)
- Separate product path; Go Bridge `POCKET_LOCAL_AUTH=required`, `/pocket*` Basic realm `OpenPocket local`; OpenCode 2.4.2; PRoot/Alpine musl; minSdk 26/targetSdk 35.
- NOT shared with C1 Direct Provider; no cross-platform contract changes in R31.

## Connected Remote
- Independent opt-in; no contract changes in R31.

## Prohibited in R31
- Second Agent engine, second Runtime, SQLite persistence, new third-party packages, lockfile upgrades, hardcoded provider/model, curl-as-product-turn, fixture-as-success, Direct Provider / C1 reintroduction.

## Lite service-router contract (R31 active)
- Lite is a thin service router: no second Agent engine, no second Runtime, no SQLite, no new third-party packages, no lockfile upgrades, no hardcoded provider/model, no curl-as-product-turn, no fixture-as-success.
- Thin routing only: forward requests/responses between client UI and upstream OpenCode Core / official Mobile public contract. No Agent loop rebuilt.
- Upstream permission requirements presented & returned correctly; no forged assistant response.
- Single Go bridge binary + embedded Web UI; loopback 127.0.0.1 only; no LAN/public exposure.
- Runtime URL must be loopback HTTP or HTTPS; no userinfo/query/fragment; live mode requires explicit POCKET_ENABLE_LIVE=yes + POCKET_RUNTIME_AGENT + POCKET_REPO_ROOT; never falls back to cwd.
- /pocket/* endpoints require loopback host + origin check; Cache-Control: no-store; CSP hardening applied.
- No credentials logged; no credentials in URL/query/localStorage/sessionStorage/public Intent/exported provider/logcat/RELEASE.txt/git.
- Frozen R09 Android standalone APK path preserved (`1ceec623…59e5`); POCKET_LOCAL_AUTH=required; app-private SecureRandom bridge credential separate from OpenCode password; extractNativeLibs=true; arm64 abiFilter; network_security_config 127.0.0.1 only.
- iOS: Connected Remote path only (SFSafariViewController to private remote host); no Xcode per Owner; no iOS build; Direct Provider retired per R30-09/R30-10/R31-07.
- Zero-cost budget: MAX_TEST_COST_USD=0.00; MAX_OUTPUT_TOKENS=512; MAX_REQUEST_WALL_TIME_SECONDS=120; MAX_NEW_TOTAL_INFERENCE_REQUESTS=0; no paid fallback; no auto-retry; no credential reuse; no live model Turn.
- RELEASE_READY=NO until live provider turn verified; target OPENPOCKET_LITE_REVIEW_PENDING.

## R31-10 CANONICAL_CONTRACT — OpenPocket Lite minimal contract (R31 active)
Contract types defined per OWNER_INTENT/PRODUCT_PLAN hierarchy (Owner intent → PRODUCT_PLAN.md → ARCHITECTURE.md → CONTRACT.md → DECISIONS.md → ROADMAP.md → PRODUCT_LITE.md). OWNER_INTENT.md and PRODUCT_PLAN.md not present on disk; contract confirmed against existing docs and DECISIONS.md D-001..D-007.

### ServiceProfile
ServiceProfile { profileID, baseEndpoint, modelID, credentialAccount, maxContextCharacters, requestLimit, capabilities, costVerified, priceEvidenceTimestamp?, inputBudgetCharacters, maxOutputTokens, costCeilingUSD?, enabled }
- priceProofComplete = costVerified && priceEvidenceTimestamp != nil
- admissionEligible = costVerified && priceProofComplete && maxOutputTokens > 0 && requestLimit == 1 && maxOutputTokens <= 512 && (costCeilingUSD ?? 0) <= 0
- No hardcoded provider/model ID; profile set via formal App settings UI only (Owner); never in git/config defaults.

### ServiceCapability
ServiceCapability { supportsStreaming, supportsUsage, verifiedPrice }
- Streaming always required; usage reporting optional; verifiedPrice false unless price proof present.

### ServiceSession
ServiceSession { id, title, messages[], turns[], createdAt, updatedAt }
- Durable JSON file per session under isolated data dir; no SQLite; no second Agent/session database.

### ServiceMessage
ServiceMessage { id, role, text, createdAt }
- role ∈ {user, assistant, system}; text sourced from upstream runtime events only, never fabricated.

### ServiceTask
ServiceTask { id, sessionID, state, localRequestID, providerRequestID?, outcome?, createdAt, updatedAt }
- state ∈ {idle, submitting, streaming, completed, failed, cancelled, interrupted, unknownOutcome}
- Terminal state persisted before returning to caller; restart reads durable state, not process memory.

### BackendSessionRef
BackendSessionRef { backendID, sessionID, createdAt, active }
- Reference to upstream backend session (OpenCode Core / official Mobile contract); not a second Agent session database.

### Availability
Availability { reachable, loopbackOnly, httpsOnly, credentialRequired, liveOptIn }

### ExecutionLocation
ExecutionLocation { local, remote, hybrid }
- local = Go bridge loopback + upstream runtime loopback; remote = private HTTPS/VPN; hybrid = mixed (Lite supports local primarily).

### CostPolicy
CostPolicy { maxTestCostUSD, maxOutputTokens, maxRequestWallTimeSeconds, maxNewTotalInferenceRequests, paidFallbackAllowed, autoRetryAllowed, credentialReuseAllowed }
- Fixed: MAX_TEST_COST_USD=0.00; MAX_OUTPUT_TOKENS=512; MAX_REQUEST_WALL_TIME_SECONDS=120; MAX_NEW_TOTAL_INFERENCE_REQUESTS=0; paidFallbackAllowed=false; autoRetryAllowed=false; credentialReuseAllowed=false.

### PermissionRequest
PermissionRequest { id, scope, requestedAt, decision, decidedAt }
- scope ∈ {runtime_access, data_export, file_access, credential_input}; decision ∈ {pending, granted, denied}.

### AttachmentReference
AttachmentReference { id, filename, mimeType, sizeBytes, localPath, egressConsent }
- egressConsent required before any file leaves local device.

### Contract invariants (H1–H10 preserved)
H1: Single Builder (DSH); H2: ≤150 lines/slice; H3: zero-cost budget; H4: no Xcode/simulator/new toolchain; H5: no physical device; H6: no second Agent/Runtime/SQLite/packages/lockfile/hardcoded provider/curl/fixture; H7: UI <100 KiB; H8: loopback/private HTTPS/VPN only; H9: Gate A/D task ID/journal/event cursor/permission card/actual artifact; H10: Go stdlib/Journal v2/vanilla HTML/CSS/JS/Material Design 1 invariants.

### Mode B gate
Cross-layer major changes (second database, new runtime, hardcoded provider/model, lockfile upgrade) require Mode B — Owner review + ADR before implementation. Not permitted in R31 lite active path.

## R31-11 OpenCode API Trace (R31 active)
Trace of the OpenCode Core API path used by Lite thin router:

### runtime.go — Runtime client (single Go bridge → OpenCode loopback)
- `Runtime{Base, Auth, Agent, Location, Repo, Journal, Client}` — Base must be loopback HTTP/HTTPS (127.0.0.1); Auth is Basic realm "OpenPocket local"; Agent/Runtime agent ID; Location = canonical repo root.
- `call(ctx, method, path, in, out)` — `http.NewRequestWithContext` to `Base + path`; sets Authorization header if Auth non-empty; `Content-Type: application/json`; **no automatic retry** on non-2xx; response limited to 8 MiB; JSON unmarshal into `out`.
- `models(ctx)` — `GET /api/model`; expects `{"location":{...},"data":[Model...]}`; rejects unknown catalog schema (fail-closed).
- `create(ctx, models...)` — `POST /api/session` with `{"location":{"directory":...},"model":{"id":...,"providerID":...},"agent":...}`; validates session ID matches `^ses[a-zA-Z0-9_-]{1,200}$`; validates `location.directory` matches configured `rt.Location` (fail-closed on mismatch).
- `verifySessionLocation(ctx, id)` — `GET /api/session/{id}`; re-reads session location and requires match with `rt.Location`.
- `canonicalDir(p)` / `sameDirectory(a, b)` — symlink-resolved directory comparison; path boundary check (not OS sandbox).

### router.go — Model selection / routing (thin router, no Agent loop)
- `Model{ID, Provider, Name, Enabled, Status, Cost, Capabilities{Tools, Search, Input}}` — `key() = Provider + "/" + ID`.
- `zeroCache(v)` — v2.4.2 requires both `cache.read` and `cache.write` present and zero; missing/null/unknown = unknown price → stop routing.
- `eligible(m)` — enabled, non-empty ID, provider ∈ {opencode, opencode-go}, status ∈ {active, alpha, beta}, non-empty Cost, all costs zero (input/output), zeroCache true.
- `pick(models, sticky, blocked)` — sticky session preference; first eligible non-blocked model.
- `choose(models, sticky, text)` — detects tool-task keywords (run tests/edit code/write code); filters to `Capabilities.Tools == true`; then `pick`.
- `chooseTask(models, sticky, text, intent)` — "" / "chat" / "write" → `choose`; "research" → requires `Capabilities.Search && eligible` (never route general text as research); "work"/"document" → requires `Capabilities.Tools && eligible`; default → **nil (Unavailable, never fall through to chat)**.

### server.go — Go bridge HTTP handlers (loopback 127.0.0.1 only)
- `newHandler(rt *Runtime)` — embeds `web/*` via `http.FileServer`; session map `map[string]*session` (max 128); JournalStore from `rt.Journal` (open + `repairDanglingPrepared`).
- `lookupOrRestore(id)` — explicit Active mapping; no task chosen by iterating map; restores from journal snapshot via `activeRequestForSession`.
- `refreshSession(st)` — journal request is single source of truth for in-memory pending state (after resume/Bridge restart).
- `permissionSessionRegistered(sid)` — ownership gate: permission routes only accept sessions OpenPocket registered in journal, at expected workspace (`task.Workspace == rt.Location`).
- `pendingPerms(ctx, sid)` — `GET /api/session/{id}/permission`; 404 = no pending permissions (not failure).
- `setTaskState(reqID, state, outcome, checkpoint, errText)` — journal transaction with `validTransition` guard; terminal states marked.
- Routes:
  - `GET /pocket/status` — bridge + runtime status (loopback host + origin check)
  - `GET /pocket/tasks` — task list from journal
  - `POST /pocket/send` — submit task/request (journal first, then runtime call)
  - `GET /pocket/messages` — message history
  - `POST /pocket/resume` — resume suspended task
  - `GET /pocket/permissions` — pending permissions
  - `POST /pocket/permission/reply` — permission decision (ownership gate)
  - `POST /pocket/stop` — stop task/request
- All `/pocket/*` require loopback host + origin check; `Cache-Control: no-store`; CSP: `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`.

### Session ownership & journal (Gate A/D)
- `session{mu, model, pending, before, admission, taskID, requestID, turn}` — in-memory per-session state, restored from JournalStore on lookup.
- Task ID, persistent journal, event cursor, permission card, actual artifact — all preserved per H9; unknown never claimed as success.
- No automatic retry on runtime failure; terminal states persisted before returning to caller.
