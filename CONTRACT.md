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
