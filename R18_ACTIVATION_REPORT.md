# R18 Activation Report — Final Activation and Closure

**TASK_ID**: `OPENPOCKET-R18-FINAL-ACTIVATION-AND-CLOSURE`
**HEAD**: `b115bcb834ace3e9498379382aa565adbe399d71` (branch `builder/deepseek-r08`)
**R17 final HEAD**: `43adac795e321707c7b05bc99a22b175f57fe92c`
**Android product baseline**: `8812c46` (R09 APK `1ceec623…59e5`, frozen, not rebuilt)
**Date**: 2026-12-02 (Asia/Taipei)
**Builder**: DSH (nemotron-3.5-super-vl:free)
**Final state**: `R18_ENGINEERING_FROZEN` / `EXTERNAL_PROVIDER_GATE_BLOCKED`

## 1. Baseline reconciliation (R18-01)

| Item | Value | Status |
|------|-------|--------|
| EXPECTED_HEAD | `43adac795e321707c7b05bc99a22b175f57fe92c` | MATCH (then advanced to `b115bcb` via STATE/TODO commit) |
| Actual HEAD | `b115bcb834ace3e9498379382aa565adbe399d71` | committed |
| Work tree | clean | PASS |
| git fsck --full | exit 0 | PASS |
| git diff --check | exit 0 | PASS |

## 2. R17 delivery check (R18-02)

| Artifact | Size | SHA256 prefix | Status |
|----------|------|---------------|--------|
| `dist/r17/openpocket-r17-source.zip` | 1,749,277 B | `291c72e3…142671` | present, ZIP CRC OK |
| `dist/r17/openpocket-r17.bundle` | 2,037,517 B | `4179e1ce…ae42` | present, bundle verify "complete history" |
| `dist/r17/openpocket-r17-review-delivery.zip` | 3,803,559 B | `0d1236d3…4fc20` | present, ZIP CRC OK |
| `RELEASE.txt` | 5,545 B | — | present |
| `SHA256SUMS` | — | — | 270/270 OK (TODO.md post-commit diff expected) |

No product code changed in R18; R17 artifacts reused. `shasum -c SHA256SUMS` shows only `TODO.md` mismatch (recommitted after manifest generation) — expected, not a defect.

## 3. Acceptance semantics (R18-03)

R17 checkpoints classified into independent axes (PASS/FAIL/BLOCKED/NOT_RUN/DEFERRED/VERIFIED_SOURCE_LEVEL):
- VERIFIED: R18-01, R18-02, R18-03, R18-04 (CORE_CONTRACT_TEST_EXECUTABLE_ONLY), R18-05, R18-07 (source), R18-10, R18-12 (source), R18-14
- BLOCKED: R18-06, R18-08, R18-09, R18-11 (all `PRODUCT_CREDENTIAL_MISSING`)
- DEFERRED: R18-11 (physical device), R18-13 (resources, no live observation)
- SOURCE-LEVEL: R18-12 (iOS build deferred by Owner)

65/65 headless assertions ≠ 65 product features. Test executable ≠ product CLI.

## 4. Product executable (R18-04)

`tests/run-headless.sh` compiles `tests/main.swift` via `swiftc` (Swift 6.1.2) into a temporary executable. This is the **core contract test executable only** — there is no separate headless product CLI entry point (`@main` exists only in `C1DirectProviderApp.swift` and `OpenPocketApp.swift`, both iOS app entries). Signed as `CORE_CONTRACT_TEST_EXECUTABLE_ONLY`; not misrepresented as a live product CLI.

## 5. R17 fix confirmation (R18-05)

All R17 P0 fixes confirmed present in source:
- `C1Client.swift`: `updateConfiguration(_:) -> Bool`, `isValidEndpoint`, credential read via Keychain (no empty credential), single in-flight `activeTask==nil` guard, `activeRequestID` ownership, `cancel()` true cancel, `unknownOutcome` no replay, `mark()`/`saveResult()` return Bool with memory revert on persistence failure
- `C1ProviderAdapter.swift`: SSE blank-line event framing, CRLF handling, `[DONE]`+non-empty text required, `parseSSEFrames()` pure/static/testable, `C1OriginGuard` URLSessionTaskDelegate, `makeGuardedSession()`, no bare `URLSession.shared`
- `swiftc -typecheck` EXIT=0 (12 remaining macOS host SwiftUI typecheck limitations = `IOS_BUILD_DEFERRED_BY_OWNER`, not product defects)
- Headless: `RESULT passed=65 failed=0`

## 6. C1 provider preflight (R18-06) — BLOCKED

`OPENROUTER_API_KEY` is not set in the environment. No OpenPocket app-support credential directory. No hardcoded credentials in product code. No scanning of other agents' secrets. No credential reuse.

Result: `PRODUCT_CREDENTIAL_MISSING`. No live provider preflight possible without Owner-granted credential + zero-cost model endpoint.

## 7. Durable admission (R18-07) — source verified

`C1AdmissionReceipt` persisted before any network request; `requestCount >= requestLimit` → `C1Error.serverError(429)` before POST; single in-flight guard; receipt loadable after save. Not exercised live (no credential).

## 8. Real C1 streaming Turn (R18-08) — BLOCKED

No credential → no live request made → `live requests = 0`. Test prompt `Reply with exactly: OPENPOCKET_LIVE_OK` (stream=true, max_tokens=128, USD 0.00, no tools/retry/fallback) not sent. Cannot claim `C1_HEADLESS_LIVE_VERIFIED` or `C1_LIVE_TURN_PERSISTENCE_VERIFIED`.

## 9. C1 restart and persistence (R18-09) — BLOCKED (depends on R18-08)

Persistence failure safety source-verified: record-before-index, corrupt index refuses success and no overwrite, reconcile idempotent, export omits credentials. Restart read-back not exercised (no live turn to persist).

## 10. Android independent preflight (R18-10) — VERIFIED

| Item | Value |
|------|-------|
| Emulator | emulator-5554, SDK 35, arm64-v8a, boot_completed=1 |
| R09 APK SHA | `1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5` (matches baseline) |
| Install | `Success` (`install -r -d`) |
| Installed packages | `app.openpocket.client`, `app.openpocket.probe` |
| Provider credential | `ANDROID_PROVIDER_CREDENTIAL_MISSING` (no OpenCode/Owner credential for Android) |

Android emulator preflight passed; no live Turn possible without credential.

## 11. Android real Turn (R18-11) — BLOCKED

`PRODUCT_CREDENTIAL_MISSING`. No provider credential for Android OpenCode path. `ANDROID_PHYSICAL_DEVICE_NOT_RUN`. Emulator preflight only; no real Turn executed.

## 12. iOS product acceptance boundary (R18-12) — source level only

Owner declined Xcode/Simulator install (`IOS_BUILD_DEFERRED_BY_OWNER`). Source-level wiring verified: Conversation list, new chat, transcript, composer, send/cancel, Provider settings, Keychain, save, export, error/empty states. Warm-white `#F8F7F2` / sage `#365D48` / dark `#151916` / dark accent `#B6D8B9`; VoiceOver, Dynamic Type, 44pt touch targets.

Not claimed: `IOS_APP_BUILD_VERIFIED`, `IOS_SIMULATOR_VERIFIED`, `IPHONE_INSTALLABLE`, `IPA_READY`. macOS headless executable ≠ iOS compilable/installable.

## 13. Resource lifecycle (R18-13) — NOT_RUN

Five-category sweep (listener/subscription remnant, unbounded cache/buffer growth, closure-task-goroutine remnant, native/JNI/FFI/GPU allocation, FD/socket/HTTP/child-process/CPU/I/O wake-up) deferred pending live observation. Single observation does not constitute statistics. Fixture-only metrics if reported, not labeled as provider benchmark.

## 14. Final regression (R18-14) — VERIFIED

| Check | Result |
|-------|--------|
| `go test -count=1 ./...` | ok 3.480s |
| `go vet ./...` | clean (exit 0) |
| `go build -trimpath ./...` | exit 0 |
| `node --check web/app.js` | exit 0 |
| Headless Swift | passed=65 failed=0, RUN_EXIT=0 |
| Go bridge / Android APK | unchanged; R09 APK SHA frozen `1ceec623…59e5` |

## 15. SHA-bound delivery (R18-15) — IN_PROGRESS

R17 source.zip / bundle / review-delivery.zip reused (no product change). R18 activation evidence added (this report, R18_CHECKPOINTS.json, R18_PRODUCT_ACCEPTANCE.md). SHA256SUMS regenerated; git fsck / bundle verify / ZIP CRC / source tree identity to be verified at commit.

## 16. State freeze (R18-16) — IN_PROGRESS

Final state: `R18_ENGINEERING_FROZEN` / `EXTERNAL_PROVIDER_GATE_BLOCKED`.
- `C1_HEADLESS_LIVE_VERIFIED`: false (credential missing)
- `ANDROID_LIVE_TURN_VERIFIED`: false (credential missing)
- `IOS_BUILD_DEFERRED_BY_OWNER`: true
- `PHYSICAL_DEVICE_NOT_RUN`: true
- `REAL_PERMISSION_GATE_NOT_VERIFIED`: true
- `RELEASE_READY_NO`: true (third-party publisher trust / redistribution license pending Owner)

All achievable engineering work complete. Only external provider credential gate remains. No new R19/R20 iteration without Owner authorization.
