# CONTRACT.md — OPENPOCKET-R17 Direct Provider contracts (references approved ADRs only)

This file records cross-module contracts used by R17. It does NOT invent new contracts.
Authoritative sources: `C1_DIRECT_PROVIDER_ADR.md` (OWNER_APPROVED), `C1_MVP_ACCEPTANCE.md`, `C1_NEXT_BUILDER.md`, `RUNTIME_LOCK.json`.

## Provider (Direct Provider — iOS C1)
- Endpoint/model/credential come exclusively from `C1ProviderConfiguration`. No hardcoded OpenRouter model ID in product code (profile only).
- HTTPS-only; no URL userinfo/fragment/query downgrade; no bearer forwarding across origin/port/scheme (`C1OriginGuard`).
- Live turn requires: `authorizeLive == true`, `costVerified == true`, `priceProofComplete == true` (backed by `priceEvidenceTimestamp`), Keychain credential bound to profile, no other request in flight (`requestLimit == 1`), `maxOutputTokens == 128`.
- Admission receipt (`C1AdmissionReceipt`) persisted BEFORE any network request; single-use ledger; no replay after restart.
- HTTP 401/403/429/5xx are classified as `serverRejected`/`rateLimited`/`transportFailed`, never `unknownOutcome` when the server clearly rejected. Network-delivery-uncertain → `unknownOutcome`, no auto-resend.
- SSE: incremental parser; per-event boundaries; text delta emitted per complete event; valid termination requires non-empty text + `[DONE]`; incomplete stream → `incompleteStream`; no uncanceled per-line fallback silently discarding malformed JSON.

## Turn / Admission / Ownership (C1Client + C1Persistence)
- One in-flight Task per `C1Client`; `activeRequestID` ties conversation ID / turn ID / request ID / Task identity.
- `cancel()` truly cancels the Task; stale callbacks (old `localRequestID`) are ignored; cancelled Turn is not re-marked completed by old callback.
- Pending Turn persisted BEFORE memory sync; terminal Turn persisted; `unknownOutcome` not auto-resent on relaunch.
- Persistence: record-first, index-second; corrupt index is a hard error (no overwrite); export contains no credential; delete removes actual conversation file.

## Context
- Canonical `serializedPayload` (JSON → Swift Character count) is the single source for API body and character count; oldest-first truncation; current prompt injected once; budget exceeded → typed `.contextBudgetExceeded`, never silent user-text deletion.

## Android Standalone (R09 baseline, frozen APK `1ceec623…59e5`)
- Separate product path; Go Bridge `POCKET_LOCAL_AUTH=required`, `/pocket*` Basic realm `OpenPocket local`; OpenCode 2.4.2; PRoot/Alpine musl; minSdk 26/targetSdk 35.
- NOT shared with C1 Direct Provider; no cross-platform contract changes in R17.

## Connected Remote
- Independent opt-in; no contract changes in R17.

## Prohibited in R17
- Second Agent engine, second Runtime, SQLite persistence, new third-party packages, lockfile upgrades, hardcoded provider/model, curl-as-product-turn, fixture-as-success.

## Headless Product CLI (R20-01 / R20-02)
- Single product executable `openpocket-cli` compiled with `swiftc` (macOS Swift CLI toolchain; no Xcode, no iOS simulator, not an iOS app).
- Reuses the shared C1 core only: `C1Client`, `C1Persistence`, `C1ContextHarness`, `C1ProviderAdapter`, `C1ProviderConfiguration`, `C1Keychain`. No second adapter, context store, conversation store, or admission ledger.
- Commands: `status` (profile + admission eligibility), `new <title>` (create conversation), `send <prompt>` (live turn, admission-gated), `list` (conversation list), `show <id>` (transcript), `export <id>` (JSON export, no credentials), `cancel` (cancel in-flight task).
- `--help` available; empty/unconfigured profile reports `unconfigured`, not success; missing credential rejected explicitly; no approved POST is ever sent without `authorizeLive && costVerified && priceProofComplete`.
- All persisted conversation data lives under an isolated `--data-dir` (default `./.openpocket-cli-data` relative to the current working directory; no hardcoded absolute path or username in product code); never overwrites existing user conversations.
- Zero-cost budget: `MAX_TEST_COST_USD=0.00`, `MAX_OUTPUT_TOKENS=128`, `MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1`; enforced in `C1ProviderConfiguration` admission eligibility.

## Headless Product CLI — R21 activation contract (additions)
- `send` requires explicit `--conversation <id>`; no conversation selected → rejected before any POST (not a SUCCESS exit code).
- `provider status` (configured endpoint/model + price-proof validity), `provider configure` (profile entry; no secret in CLI args), `provider validate` (HTTPS-only endpoint check + price-proof digest) are the authorized entry points; none of them sends a live request.
- `costVerified` / `priceProofComplete` are verification results, not user-toggled switches; unknown price → `PRICE_PROOF_UNVERIFIED`, admission rejected.
- Active conversation ID is persisted to disk (`active-conversation.json`) and restored on restart; a restarted CLI resumes from durable state, not prior-process memory.
- Terminal results are distinguishable: `REJECTED_BEFORE_SEND` / `COMPLETED_AND_PERSISTED` / `CANCELLED` / `UNKNOWN_OUTCOME` / `PERSISTENCE_FAILED` / `PROVIDER_REJECTED`; stdout/stderr/exit code reliably judged by downstream scripts.
- Stale callbacks (old `localRequestID`) never overwrite a newer Turn's terminal state; cancellation only affects the actually-owned Turn.

## Lite service-router contract (R24–R28)
- Lite is a thin service router: no second Agent engine, no second Runtime, no SQLite, no new third-party packages, no lockfile upgrades, no hardcoded provider/model, no curl-as-product-turn, no fixture-as-success.
- Thin routing only: forward requests/responses between client UI and upstream OpenCode Core / official Mobile public contract. No Agent loop rebuilt.
- Upstream permission requirements presented & returned correctly; no forged assistant response.
- Single Go bridge binary + embedded Web UI; loopback 127.0.0.1 only; no LAN/public exposure.
- Runtime URL must be loopback HTTP or HTTPS; no userinfo/query/fragment; live mode requires explicit POCKET_ENABLE_LIVE=yes + POCKET_RUNTIME_AGENT + POCKET_REPO_ROOT; never falls back to cwd.
- /pocket/* endpoints require loopback host + origin check; Cache-Control: no-store; CSP hardening applied.
- No credentials logged; no credentials in URL/query/localStorage/sessionStorage/public Intent/exported provider/logcat/RELEASE.txt/git.
- Frozen R09 Android standalone APK path preserved (`1ceec623…59e5`); POCKET_LOCAL_AUTH=required; app-private SecureRandom bridge credential separate from OpenCode password; extractNativeLibs=true; arm64 abiFilter; network_security_config 127.0.0.1 only.
- iOS source-only (no Xcode per Owner); C1 Direct Provider retained as candidate, not Lite runtime.
- Headless CLI: openpocket-cli via swiftc (no Xcode/simulator); reuses shared C1 core only; no second adapter/context-store/conversation-store/admission-ledger; --data-dir default ./.openpocket-cli-data relative to cwd; terminal states distinguishable.
- Zero-cost budget: MAX_TEST_COST_USD=0.00; MAX_OUTPUT_TOKENS=512; MAX_REQUEST_WALL_TIME_SECONDS=120; MAX_NEW_TOTAL_INFERENCE_REQUESTS=2; no paid fallback; no auto-retry; no credential reuse.
- RELEASE_READY=NO until live provider turn verified; target OPENPOCKET_LITE_REVIEW_PENDING.
