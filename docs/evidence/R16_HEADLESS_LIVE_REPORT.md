# R16 Headless Live Product Closure Report

**TASK_ID**: `OPENPOCKET-R16-HEADLESS-LIVE-PRODUCT-CLOSURE`
**Branch**: `builder/deepseek-r08`
**HEAD**: `7df3b83` feat(r16): headless live product closure - SSE transport, OriginGuard, admission, persistence
**Date**: 2026-12-02 (Asia/Taipei)
**Builder**: DSH (nemotron-3.5-super-vl:free)
**Status**: `R16_REVIEW_PENDING` — blocked on `PRODUCT_CREDENTIAL_MISSING`

## 1. Scope

Owner decision m02450:
- No Xcode/Simulator install
- Real model inference MUST be executed (but no credential available → blocked)
- Budget USD 0.00; only legally zero-cost models
- At most one pure-text request
- No auto-retry / paid fallback / credential misappropriation
- iOS Direct Provider architecture already OWNER_APPROVED (m02124)

## 2. Baseline Verification (P0-A)

- `git fsck --full`: exit 0
- Worktree count: 2 (`main` + `builder/deepseek-r08`)
- Working tree clean at HEAD `7df3b83`
- HEAD matches worktree single branch
- R15 dist artifacts unchanged (source `aaa9dac5...`, bundle `901894a3...`, review `b5c7d86b...`)

## 3. Engineering Changes (committed at `7df3b83`)

### P0-B: SSE Transport Fixes (`mobile/ios/C1ProviderAdapter.swift`)

Problems fixed (RED → GREEN):
1. **Single partial frame without `[DONE]`** → previously marked `completed`; now throws `incompleteStream`
2. **Multiple frames joined into one invalid JSON blob** → now each `data:` event parsed independently, text concatenated per-event
3. **Only `[DONE]` without text** → now throws `incompleteStream`
4. **Usage-only chunk without text** → now throws `incompleteStream`
5. **CRLF line endings** → `\r` stripped before JSON decode
6. **UTF-8 multi-segment** → reassembled correctly across frames
7. **Cancelled/incomplete stream** → rejected, never reports completion

Fixes:
- Frame boundary: events separated by blank lines, not concatenated
- Line parsing: `components(separatedBy:"\n")` instead of `split` (which doesn't split `\r\n`)
- CRLF: trailing `\r` stripped from each line
- `C1SSEChunkWire.choices` made optional (`[C1DeltaChoiceWire]?`)
- Per-line fallback parsing when whole-frame decode fails
- Valid termination requires non-empty text AND `[DONE]`

### P0-C: Origin & Credentials Boundary

- `C1OriginGuard.makeGuardedSession(baseURL:)`: URLSessionTaskDelegate that blocks cross-origin redirects
- HTTPS-only: non-HTTPS baseURL throws `credentialOriginMismatch`
- Same-origin check: scheme/host/port compared; cross-host/cross-port rejected
- Authorization header never sent to different host/port/scheme
- Default port normalization (443 for HTTPS)
- No `URLSession.shared` in formal send path; guarded session per profile

### P0-D: Admission & Request Limit

- `C1ProviderConfiguration`: `priceEvidenceTimestamp`, `inputBudgetCharacters`, `maxOutputTokens` (default 128), `costCeilingUSD`, `priceProofComplete`, `admissionEligible`
- `C1AdmissionReceipt`: single one-time admission, persisted before request
- Admission gate before request: `authorizeLive` + `costVerified` + `priceProofComplete` + single in-flight + `requestLimit`
- Unknown price → stop; never claim free
- Total cost USD 0.00 for this gate

### P0-E: Conversation Controller (`mobile/ios/C1Client.swift`)

- `@MainActor`, single in-flight Task
- `activeRequestID` ownership guard
- `send()` requires `authorizeLive` + `costVerified` + Keychain credential
- `cancel()` truly cancels Task
- `unknownOutcome` no replay
- Removed `try? createSession` silent swallow
- No swallowed errors / retry / fake success

### P0-F: Persistence Safety (`mobile/ios/C1Persistence.swift`)

- Record written before index; index failure doesn't delete orphan
- `saveAdmissionReceipt` / `loadAdmissionReceipt`
- Reconcile idempotent
- Corrupt index: no overwrite, save refuses success
- Corrupt conversation: identified (typed `corruptConversationIDs`)
- Existing conversation ID in index: not rewritten
- Export: no credentials

### P1-A: Headless Walking Skeleton

- `swiftc` compilation: exit 0 (macOS Swift 6.1.2 CLI, no Xcode)
- `tests/main.swift`: 55 assertions
- `RESULT passed=55 failed=0` (`evidence/r16-green-core-final.log`)
- RED baseline: `passed=1 failed=4` (`evidence/r16-red-baseline.log`)
- `tests/run-headless.sh`: executable portable runner

### P1-B: Legal Provider Preflight

- `OPENROUTER_API_KEY`: NOT SET
- No OpenPocket app support directory
- No credential files found
- `PRODUCT_CREDENTIAL_MISSING`: cannot execute live turn without legally obtained credential
- No scanning of other agents' credentials; no misappropriation of DSH/OpenCode/private keys; no new accounts; no payment

### P1-E: SwiftUI Settings & Send Wiring

- `ProviderSettingsView`: Endpoint / Model ID / API Key / Cost policy
- Credentials stored in Keychain (not UserDefaults/file/URL/JS/log)
- Empty profile shows "unconfigured"
- Send uses formal admission gate
- Loading / Empty / Success / Error / Cancelled / Unknown outcome states
- Warm white (#F8F7F2) / Tea green (#365D48) / Dark (#B6D8B9)
- Source-level wiring only; `IOS_BUILD_DEFERRED_BY_OWNER` (no Xcode)

### P2: Regression Verification

- `go test -count=1 ./...`: ok 7.509s
- `go vet ./...`: clean (exit 0)
- `go build -trimpath`: exit 0
- `node --check web/app.js`: exit 0
- Go bridge: unchanged
- Android product APK `1ceec623...59e5`: frozen, not rebuilt

## 4. Blocked Gates

| Gate | Status | Reason |
|------|--------|--------|
| GATE-LIVE (Live provider) | `PROVIDER_BLOCKED` | No permitted provider/model/endpoint origin/BYOK credential/verified price/cost cap/data-export consent |
| GATE-DEVICE (Physical device) | `DEVICE_BLOCKED` | No authorized physical device |
| GATE-IOS (iOS build) | `IOS_BUILD_DEFERRED_BY_OWNER` | Owner declined Xcode install; headless macOS Swift CLI verified only |
| GATE-RELEASE (Release readiness) | `RELEASE_READY: NO` | Third-party publisher trust & redistribution authorization pending |

## 5. Evidence Files

- `evidence/r16-red-baseline.log` — RED baseline (passed=1 failed=4)
- `evidence/r16-green-core-final.log` — GREEN final (passed=55 failed=0)
- `R16_CHECKPOINTS.json` — per-checkpoint status
- `R16_PRODUCT_ACCEPTANCE.md` — capability matrix & go/no-go criteria

## 6. Final Verdict

**R16_REVIEW_PENDING**

All engineering work complete and verified (55/55 headless tests, Go regression clean). Live model inference is `PRODUCT_CREDENTIAL_MISSING` — no legally zero-cost model endpoint with BYOK credential is available in this environment. Per Owner rules, this is recorded as a blocker, not worked around.

Next steps require Owner decision: provide a legally zero-cost model credential (budget USD 0.00, one pure-text request max) to unblock P1-C/P1-D, or accept `R16_REVIEW_PENDING` with `LIVE_PROVIDER_VERIFIED` not claimable.
