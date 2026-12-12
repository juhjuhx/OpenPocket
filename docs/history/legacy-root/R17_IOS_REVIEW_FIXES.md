# R17 iOS Review Fixes — P0 Deterministic Defect Corrections

**TASK_ID**: `OPENPOCKET-R17-SMALL-MODEL-HARNESS-PRODUCT-CLOSURE`
**Branch**: `builder/deepseek-r08`
**HEAD**: `4cb5b2a`
**Date**: 2026-12-02 (Asia/Taipei)
**Builder**: DSH (nemotron-3.5-super-vl:free)
**Status**: All P0 fixes RED→GREEN; HEAD `4cb5b2a`; headless `passed=65 failed=0`; `go test/vet/build` + `node --check` exit 0.

## Scope

R17 P0 (Phase 2) applied deterministic defect fixes to the iOS C1 Direct Provider core harness. No product behavior changed for Android (R09 APK `1ceec623...59e5` frozen). Live provider turn remains blocked on `PRODUCT_CREDENTIAL_MISSING`.

## RED baseline (headless) — `evidence/r17-red-baseline.log`

`RESULT passed=1 failed=64` — P0 RED reproduces each defect as a failing headless assertion before any fix:

| Defect | RED symptom | GREEN fix | Test |
|--------|-------------|-----------|------|
| R17-03 configuration compile defect | `configuration`/`harness` immutable `let` blocks profile swap; endpoint not validated | `private(set) var configuration`/`harness`; `updateConfiguration(_:)->Bool`; `isValidEndpoint` | `testConfigurationUpdate`, `testInvalidEndpointRejected` |
| R17-04 credential send wiring | `send()` passes empty `credential:""`; never reads Keychain | reads `Keychain.shared.read("OpenPocket.C1", configuration.credentialAccount)` ?? `""`; empty -> `""`; not in transcript/export | `testCredentialReadFromKeychain` |
| R17-05 legal base URL | `isValid` rejects valid `https://openrouter.ai/api/v1`; accepts fragment/query | requires HTTPS + host; rejects userinfo/password/query/fragment | `testValidOpenRouterUrl`, `testInvalidUrlsRejected` |
| R17-06 wire output limit | request body omits `max_tokens` | `C1ChatRequest.maxTokens`; `makeRequest` sets `max_tokens=128`, `stream=true` | `testChatRequestWireBodyIncludesMaxTokens` |
| R17-07 durable admission ledger | no pre-flight gate; second request not blocked | `C1AdmissionReceipt`; `requestCount>=limit` -> `serverError(429)` before network; receipt persisted before request | `testAdmissionSecondRequestBlocked` |
| R17-08 ownership/cancellation | multiple concurrent Tasks possible; cancel not persistent | single in-flight `activeTask==nil` guard; `apply()` localRequestID ownership; `cancel()` true cancel + persist; unknownOutcome no replay | `testSingleInFlight`, `testCancelPersists` |
| R17-09 persistence failure safety | index-write failure loses/corrupts data; no rollback | `save()` record first (`.atomic`) then index; `saveResult()` returns `Bool`; corrupt index no-overwrite; reconcile idempotent | `testSaveRecordThenIndex`, `testCorruptIndexNoOverwrite` |
| R17-10 SSE framing | partial frame treated as complete | `stream()` collects bytes then `parseSSEFrames()` once; [DONE]+non-empty text required; partial -> `incompleteStream` | `testSSETrailingFrameNoBlank`, `testSSEParse` |
| R17-12 OriginGuard | `URLSession.shared` bare used; cross-origin bearer possible | `session(for:)` returns `C1OriginGuard.makeGuardedSession(baseURL:)`; rejects cross-origin redirect/HTTPS downgrade/userinfo | `testOriginGuardRealDelegate`, `testAdapterContract` |
| R17-14 headless executable | no swiftc-runnable test executable | `tests/main.swift` 65 assertions; `tests/run-headless.sh`; `swiftc EXIT=0`; `RUN_EXIT=0` | headless run |

## GREEN result — `evidence/r17-green-core-final.log`

`RESULT passed=65 failed=0`, compile EXIT=0, RUN_EXIT=0.
Outputs: `C1_CORE_CONTRACT_VERIFIED`, `MACOS_HEADLESS_EXECUTABLE_VERIFIED`.

## Files changed in R17 P0

- `mobile/ios/C1Client.swift` — `updateConfiguration(_:)`, Keychain credential read, admission pre-flight gate, single in-flight/cancel/ownership, record-before-index persistence, unknownOutcome no replay
- `mobile/ios/C1ProviderAdapter.swift` — `makeRequest` wire `max_tokens`/`stream`; `stream()` SSE framing; `session(for:)` guarded session
- `mobile/ios/C1Models.swift` — `C1ChatRequest.maxTokens` + CodingKeys
- `mobile/ios/C1Keychain.swift` — final class, typed OSStatus, SecItemCopyMatching→Add/Update
- `mobile/ios/C1Persistence.swift` — saveResult Bool, corrupt-index handling, reconcile idempotent
- `mobile/ios/C1ContextHarness.swift` — canonical serializedPayload budget
- `mobile/ios/tests/main.swift` — 65 assertions incl. all RED→GREEN cases
- `mobile/ios/tests/run-headless.sh` — swiftc headless runner
- `mobile/ios/C1ProviderAPI.swift` — wire contract envelopes (offline contract test only)

## Not changed (owner-deferred / blocked)

- iOS Xcode/simulator build — `IOS_BUILD_DEFERRED_BY_OWNER` (no Xcode install)
- Live provider turn — `PRODUCT_CREDENTIAL_MISSING` (no zero-cost model endpoint + BYOK credential; no paid fallback; no auto-retry)
- Android real Turn — `PRODUCT_CREDENTIAL_MISSING`; R09 APK frozen

## Independent axes

These fixes are verified independently and NOT merged into a single PASS. `C1_HEADLESS_LIVE_VERIFIED` and `ANDROID_LIVE_TURN_VERIFIED` remain `false` until `PRODUCT_CREDENTIAL_MISSING` is resolved.
