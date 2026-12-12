# LEGACY_FREEZE.md — R24–R28 Lite Transition Freeze Record

Status: R24 draft. Documents what is frozen (preserved unchanged) and what is retired (no longer core) as OpenPocket moves to the Lite service-router architecture per goal OPENPOCKET-R24-R28-LITE-SERVICE-WORKSPACE.

## 1. Frozen — preserved unchanged

| Area | Asset | Rationale |
|------|-------|-----------|
| Android standalone preview | Frozen product APK `openpocket-r09-standalone-preview-arm64-debug.apk`, SHA256 `1ceec623…59e5` | R09/R10 verified on emulator; no code change in R24–R28 unless Owner approves. |
| Android runtime path | OpenPocketRuntime (PRoot + pinned Alpine musl rootfs + OpenCode 2.4.2 linux-arm64-musl) on 127.0.0.1:4096; on-device Go bridge on 127.0.0.1:8787 | Verified R09–R10; pinned in RUNTIME_LOCK.json. |
| Go bridge local auth | `POCKET_LOCAL_AUTH=required`; `/pocket/*` Basic realm `OpenPocket local`; app-private SecureRandom bridge credential separate from OpenCode password | R09/R10 local-auth verified; credential never in WebView JS/URL/log. |
| Desktop Go bridge | Single Go binary + embedded Web UI; loopback 127.0.0.1 only; CSP hardening | Verified; no change. |
| Design system | Material Design 1.0 (warm white / moss green + existing palette); vanilla HTML/CSS/JS; first-party UI < 100 KiB; no remote fonts/glass blur/large framework | R2 invariant; unchanged. |
| Journal | Journal v2; task ID, persistent journal, event cursor, permission card, actual artifact as Gate A/D | Verified; unchanged. |
| Go stack | Go stdlib; main.go/server.go/router.go/runtime.go/journal.go/recovery.go/policy.go/policy_local.go | Verified; unchanged unless hotspot proven. |

## 2. Retired — no longer Lite core

| Area | Asset | Disposition |
|------|-------|-------------|
| C1 Direct Provider as Lite runtime | mobile/ios/C1*.swift (C1Client, C1Models, C1Persistence, C1ProviderAdapter, C1Keychain, C1AdmissionLock, C1WorkbenchView, OpenPocketApp) | Removed from working tree per R31-07 (commit 9d15957; project.yml OpenPocket sources = OpenPocketApp.swift only; C1 active build target = 0). Git history retained as archived evidence only; not Lite runtime; no iOS build/IPA in R24–R28. |
| Admission ledger / price-proof gating | C1AdmissionReceipt multi-receipt ledger, C1PriceProof, provider configure/validate CLI commands | Retired to archive; Lite does not gate on unverifiable price proof. |
| Second Agent Runtime / Agent loop | Any notion of rebuilding Agent loop or Agent engine in Lite | Explicitly prohibited; upstream owns Agent loop. |
| Provider Harness rebuild | No new provider harness built due to free-model unavailability | Prohibited by goal; no rebuild. |
| Hardcoded OpenRouter model ID | liquid/lfm-3-1.7b:free references in product code | Removed; no hardcoded provider/model in Lite. |
| curl-as-product-turn / fixture-as-success | Any live-turn simulation without real provider | Prohibited; SERVICE_LIVE_NOT_RUN acceptable. |
| Real model request claims | C1 live POST attempts (R22–R23) consumed, unknownOutcome / MODEL_BUDGET_INCOMPATIBLE | Not claimed as verified; no redo without Owner credential. |

## 3. Migration rationale

Lite is a thin service router: UI + assistant/service entry + thin routing + dialog/task presentation + platform adaptation + preference/state persistence + upstream permission presentation & return. Model inference, tool execution, Agent loop, context compression, and model provider management are delegated upstream as much as possible. This is a permitted local partial refactoring (Lite direction approved); core architecture and data-format major changes still require review.

## 4. Gate status

- RELEASE_READY=NO (no live provider turn verified; Owner credential pending).
- ANDROID_LITE_PREVIEW_READY only if Android build succeeds in R24–R28.
- IOS_NATIVE_BUILD_DEFERRED_BY_OWNER (no Xcode per Owner).
- SERVICE_LIVE_NOT_RUN (no real model request verified in Lite).
