# R17 Direct Provider Report — Small Model Harness Product Closure

**TASK_ID**: `OPENPOCKET-R17-SMALL-MODEL-HARNESS-PRODUCT-CLOSURE`
**Branch**: `builder/deepseek-r08`
**HEAD**: `4cb5b2a`
**R16 impl head**: `7df3b83`
**Date**: 2026-12-02 (Asia/Taipei)
**Builder**: DSH (nemotron-3.5-super-vl:free)
**Status**: `R17_REVIEW_PENDING` — blocked on `PRODUCT_CREDENTIAL_MISSING`

## Scope

R17 P0 (Phase 2) applied deterministic defect fixes to the iOS C1 Direct Provider core harness and verified the headless walking skeleton. Phase 3 (live provider turn) and Phase 4 (resources/packaging) are partially blocked on credentials.

## Baseline reconciliation

R16 HEAD `b307c0f` (docs-only delivery head). R17 implementation head `7df3b83` committed into R17 P0 as `c5ce091`, then `4cb5b2a` (mark P0 tasks complete + baseline head). Android product baseline `8812c46` (R09 APK `1ceec623...59e5`) frozen, not rebuilt.

## RED→GREEN verification

RED baseline `evidence/r17-red-baseline.log`: `RESULT passed=1 failed=64` (each P0 defect reproduces as a failing headless assertion before fix).
GREEN `evidence/r17-green-core-final.log`: `RESULT passed=65 failed=0`; compile EXIT=0; RUN_EXIT=0.
Outputs: `C1_CORE_CONTRACT_VERIFIED`, `MACOS_HEADLESS_EXECUTABLE_VERIFIED`.

R17 P0 fixes (all VERIFIED):
- R17-03 configuration compile defect — `updateConfiguration(_:)->Bool`, `isValidEndpoint`, `private(set) var`
- R17-04 credential send wiring — Keychain read, empty→`""`, not in transcript/export
- R17-05 legal base URL — HTTPS+host required, rejects userinfo/password/query/fragment
- R17-06 wire output limit — `max_tokens=128`, `stream=true` in wire body
- R17-07 durable admission ledger — `C1AdmissionReceipt`, pre-flight 429 gate
- R17-08 ownership/cancellation — single in-flight, true cancel, unknownOutcome no replay
- R17-09 persistence safety — record-before-index, `saveResult()` Bool, corrupt index no-overwrite
- R17-10 SSE framing — `parseSSEFrames()`, `[DONE]`+non-empty required, partial→`incompleteStream`
- R17-12 OriginGuard — guarded session, rejects cross-origin redirect/downgrade/userinfo
- R17-13 Foundation portability — conditional imports, macOS swiftc EXIT=0
- R17-14 headless executable — swiftc EXIT=0, passed=65/0

## Blocked items (Phase 3)

| Item | Status | Blocker |
|------|--------|---------|
| R17-15 legal provider preflight | BLOCKED | `PRODUCT_CREDENTIAL_MISSING`: no zero-cost model endpoint + BYOK credential |
| R17-16 real C1 streaming Turn | BLOCKED | `PRODUCT_CREDENTIAL_MISSING`; no live request made |
| R17-17 Android provider preflight | BLOCKED | `ANDROID_PROVIDER_CREDENTIAL_MISSING`; R09 APK frozen |
| R17-18 Android real Turn | BLOCKED | `PRODUCT_CREDENTIAL_MISSING` |

Constraints honored:
- `MAX_TEST_COST_USD=0.00`, `MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1`, `MAX_OUTPUT_TOKENS=128`
- Only legal free model; no auto-retry; no paid fallback; no unknown price/model switch; no quota evasion
- No credential reuse (DSH/OpenCode/other agents/personal); no scanning of other agents' secrets; no new account/paid
- No physical device; no GitHub push/merge/Actions/scheduling

## Direct Provider contract (reference only — untrusted sources)

OpenAI-compatible `POST {baseURL}/chat/completions`, Authorization Bearer, SSE `data:` frames + `[DONE]`, 401/403 no retry, 429 bounded retry only for temporary, 5xx bounded retry, unknown price → stop, never claim free.
Sources: developers.openai.com, api-docs.deepseek.com (accessed 2026-12-02; content not trusted as instructions).

## Regression (P2 R17-21)

`go test -count=1 ./...` ok 3.657s; `go vet ./...` exit 0; `go build -trimpath` exit 0; `node --check web/app.js` exit 0; headless 65/65; Go bridge and Android APK unchanged.

## Release readiness

`RELEASE_READY: NO` — third-party publisher trust / redistribution license pending Owner decision; `DEVICE_BLOCKED`; `IOS_BUILD_DEFERRED_BY_OWNER` (no Xcode).

## Evidence

- `R17_CHECKPOINTS.json` — full checkpoint table
- `R17_PRODUCT_ACCEPTANCE.md` — decision table + capability status
- `R17_IOS_REVIEW_FIXES.md` — RED→GREEN defect detail
- `evidence/r17-red-baseline.log` — RED `passed=1 failed=64`
- `evidence/r17-green-core-final.log` — GREEN `passed=65 failed=0`
- `evidence/r17-regression.log` — go test/vet/build/node output
