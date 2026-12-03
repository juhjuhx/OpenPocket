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
