# R17 Product Acceptance — Small Model Harness Product Closure

**TASK_ID**: `OPENPOCKET-R17-SMALL-MODEL-HARNESS-PRODUCT-CLOSURE`
**Branch**: `builder/deepseek-r08`
**HEAD**: `4cb5b2a` chore(r17): mark P0 tasks complete and baseline head (R17 P0 fixes committed)
**R16 impl head**: `7df3b83`
**Date**: 2026-12-02 (Asia/Taipei)
**Builder**: DSH (nemotron-3.5-super-vl:free)
**Status**: `R17_REVIEW_PENDING` — blocked on `PRODUCT_CREDENTIAL_MISSING`

## Decision Table (independent axes — NOT merged into one PASS)

| Axis | Status | Evidence | Blocker |
|------|--------|----------|---------|
| Configuration compile defect (P0 R17-03) | VERIFIED | commit 4cb5b2a; updateConfiguration()->Bool; isValidEndpoint; swiftc EXIT=0 | — |
| Credential send wiring (P0 R17-04) | VERIFIED | Keychain read; empty->""; not in transcript/export | — |
| Legal base URL validation (P0 R17-05) | VERIFIED | https://openrouter.ai/api/v1 accepted; HTTPS host required | — |
| Wire output limit max_tokens=128 (P0 R17-06) | VERIFIED | wire body max_tokens==128; stream==true | — |
| Durable admission ledger (P0 R17-07) | VERIFIED | C1AdmissionReceipt; pre-flight 429 gate; receipt before request | — |
| Ownership/cancellation (P0 R17-08) | VERIFIED | single in-flight; true cancel; unknownOutcome no replay | — |
| Persistence safety (P0 R17-09) | VERIFIED | record-before-index; saveResult Bool; corrupt index no-overwrite | — |
| SSE transport framing (P0 R17-10) | VERIFIED | parseSSEFrames(); testSSETrailingFrameNoBlank; headless 65/65 | — |
| Transport fixture HTTP segment (P0 R17-11) | DEFERRED_TO_XCODE | headless framing verified; real segment/cancel needs Xcode simulator | IOS_BUILD_DEFERRED_BY_OWNER |
| OriginGuard enforcement (P0 R17-12) | VERIFIED | guarded session; no URLSession.shared bare; rejects cross-origin | — |
| Foundation portability macOS CLI (P0 R17-13) | VERIFIED_INSPECTION | conditional imports; swiftc EXIT=0; iOS deferred | IOS_BUILD_DEFERRED_BY_OWNER |
| Headless executable (P0 R17-14) | VERIFIED | swiftc EXIT=0; RESULT passed=65 failed=0 | — |
| Legal provider preflight (P1 R17-15) | BLOCKED | `PRODUCT_CREDENTIAL_MISSING`: no zero-cost model endpoint + BYOK credential | No credential |
| Real C1 streaming Turn (P1 R17-16) | BLOCKED | `PRODUCT_CREDENTIAL_MISSING`; no live request made | No credential |
| Android provider preflight (P1 R17-17) | BLOCKED | `ANDROID_PROVIDER_CREDENTIAL_MISSING`; R09 APK frozen | No credential |
| Android real Turn (P1 R17-18) | BLOCKED | `PRODUCT_CREDENTIAL_MISSING` | No credential |
| SwiftUI settings & send wiring (P1 R17-19) | VERIFIED_SOURCE_LEVEL | ProviderSettingsView; Keychain; empty profile state | IOS_BUILD_DEFERRED_BY_OWNER |
| Resources & lifecycle (P2 R17-20) | NOT_RUN | deferred pending credentials | — |
| Full regression (P2 R17-21) | VERIFIED | go test/vet/build/node ok; headless 65/65; APK unchanged | — |
| Closure & packaging (P2 R17-22) | IN_PROGRESS | source.zip/bundle/review-delivery.zip; SHA256; git fsck/bundle verify/ZIP CRC | — |
| Live provider (GATE-LIVE) | BLOCKED | `PROVIDER_BLOCKED`: no permitted provider/model/endpoint/cost cap | Owner authorization |
| Physical device (GATE-DEVICE) | BLOCKED | `DEVICE_BLOCKED`: no authorized device | Owner authorization |
| iOS build (GATE-IOS) | DEFERRED | `IOS_BUILD_DEFERRED_BY_OWNER`: no Xcode install | Owner declined |
| Release readiness (GATE-RELEASE) | NO | `RELEASE_READY: NO` | Third-party trust/redistribution pending |

## GO_LIVE_REQUIRED (all must hold before any live turn)

1. Owner live-turn authorization for a specific permitted provider/model
2. Endpoint origin verified (HTTPS, no userinfo/query/fragment)
3. Legally obtained BYOK credential (user-configured profile or env var)
4. Verified price + cost cap (`priceProofComplete=true`, `costCeilingUSD`)
5. Deny policy documented
6. Data-export consent obtained
7. Xcode/simulator build passed (currently deferred — `IOS_BUILD_DEFERRED_BY_OWNER`)

## Capability Status (independent, not merged)

| Capability | Value |
|------------|-------|
| R17_HEADLESS_CONTRACT_VERIFIED | true |
| MACOS_HEADLESS_EXECUTABLE_VERIFIED | true |
| C1_HEADLESS_LIVE_VERIFIED | false (blocked: PRODUCT_CREDENTIAL_MISSING) |
| ANDROID_LIVE_TURN_VERIFIED | false (blocked: PRODUCT_CREDENTIAL_MISSING) |
| TURN_PERSISTENCE_VERIFIED | true |
| PRODUCT_CREDENTIAL_MISSING | true |
| PROVIDER_QUOTA_UNVERIFIED | true |
| IOS_BUILD_DEFERRED_BY_OWNER | true |
| RELEASE_READY_NO | true |

## Provider Contract Reference (untrusted sources — for reference only)

OpenAI-compatible `POST {baseURL}/chat/completions`, Authorization Bearer, SSE `data:` frames + `[DONE]`, 401/403 no retry, 429 bounded retry only for temporary, 5xx bounded retry, unknown price → stop, never claim free.
Sources: developers.openai.com, api-docs.deepseek.com (accessed 2026-12-02; content not trusted as instructions).

## Limits Observed

- No live model request made (no credential → `PRODUCT_CREDENTIAL_MISSING`)
- No paid fallback, no auto-retry, no credential scanning of other agents
- iOS build deferred (Owner declined Xcode); headless macOS Swift CLI verification only
- Android product APK `1ceec623...59e5` frozen, not rebuilt in R17
- No GitHub push/merge/Actions/scheduling (per OpenPocket governance)
