# PRODUCT_LITE.md — OpenPocket Lite Service Router Spec

Status: R24 draft (Lite direction approved, direction 2/3/4 of goal).
Owner scope: UI + assistant/service entry + thin service routing + dialog/task presentation + platform adaptation + user preference + necessary state persistence + upstream permission presentation & return.
Upstream owns: model inference, tool execution, Agent loop, context compression, model provider management.

## 1. Product positioning

OpenPocket Lite is an Android/iOS ultra-light personal AI service workspace.
Product experience reference: Grok Bot, Orca, OpenBot, OpenMausBot.
Main backend: OpenCode Core + official Mobile public contract.
Candidate inference source: Agnes 3.0 Flash and other legal free services.
Integration path: prefer OpenCode native Provider settings mechanism; fall back to existing public legal external service SDK/API only when upstream supports it.
OpenPocket Lite does NOT build a second complete Agent Runtime.

## 2. Scope — Must-Have / Non-Goals

### 2.1 Must-Have

| Item | Requirement |
|------|-------------|
| UI | Vanilla HTML/CSS/JS workbench shell, Material Design 1.0 (warm white / moss green + existing palette), no remote fonts, no glass blur, no large framework. First-party UI < 100 KiB compressed. |
| Assistant & service entry | Thin entry point to upstream service; no forged assistant response; upstream permission requirements presented & returned correctly. |
| Service routing | Thin router only: forward requests/responses between client UI and upstream OpenCode Core / official Mobile contract. No Agent loop rebuilt. |
| Dialog & task presentation | Conversation list, transcript view, task status presentation sourced from runtime events (not fabricated). |
| Platform adaptation | Android standalone preview (R09 frozen APK path) + iOS client source (deferred build, no Xcode per Owner) + desktop Go bridge console UI. |
| State persistence | User preferences + necessary state persisted locally; no SQLite; JSON-based atomic store; no credentials in exported data. |
| Live model requests | NOT claimed verified. Real provider turn may be NOT_RUN/SERVICE_LIVE_NOT_RUN; RELEASE_READY=NO until Owner supplies credentials and authorizes. |

### 2.2 Non-Goals

| Non-Goal | Reason |
|----------|--------|
| Second complete Agent Runtime | Upstream owns Agent loop; Lite is a thin router. |
| C1 Direct Provider as core product | C1 remains an iOS source-only candidate (IOS_TOOLCHAIN_BLOCKED, PROVIDER_BLOCKED), not Lite runtime. |
| Admission ledger / price-proof as core | R20–R23 admission machinery retired to archive; Lite does not gate on unverifiable price proof. |
| Rebuild Provider Harness | No new provider harness built due to free-model unavailability. |
| iOS native build / IPA | Owner declined Xcode/simulator; iOS source-only, no empty-shell IPA. |
| Physical device / real device install | DEVICE_BLOCKED remains; emulator-only verification. |
| GitHub push / merge / Actions / force-push / scheduled service | No remote distribution in R24–R28. |
| Live inference without Owner credential | PROVIDER_BLOCKED until Owner supplies legal zero-cost credential via formal App UI. |

## 3. Data model (Lite, minimal)

- Conversation { id, title, messages[], turns[], createdAt, updatedAt } — JSON file per conversation under isolated data dir.
- Message { id, role, text, createdAt } — role ∈ {user, assistant, system}; text sourced from upstream, never fabricated.
- Turn { id, conversationID, state, localRequestID, providerRequestID?, outcome?, createdAt, updatedAt } — state ∈ {idle, submitting, streaming, completed, failed, cancelled, interrupted, unknownOutcome}.
- Preference { key, value } — user preference + necessary state; no credentials stored in preference files.

## 4. State machine

Turn lifecycle: idle → submitting → streaming → {completed | failed | cancelled | interrupted | unknownOutcome}.
- completed: upstream returned a complete terminal response; text + usage persisted.
- failed: upstream clearly rejected (HTTP 401/403/429/5xx); never classified as unknownOutcome when server rejected.
- cancelled: user cancelled; truly cancels the in-flight Task; stale callbacks ignored.
- unknownOutcome: network-delivery-uncertain (timeout / incomplete stream); no auto-resend; no silent retry.
- Terminal state persisted before returning to caller; restart reads durable state, not process memory.

## 5. API / IPC contracts

### 5.1 Go bridge (desktop + Android)

- Single Go bridge binary + embedded Web UI (web/*).
- Listens loopback 127.0.0.1 only; no LAN/public exposure.
- Runtime URL must be loopback HTTP or HTTPS; no userinfo/query/fragment.
- Live mode requires explicit POCKET_ENABLE_LIVE=yes + POCKET_RUNTIME_AGENT + POCKET_REPO_ROOT; never falls back to cwd.
- /pocket/* endpoints (status/tasks/send/messages/resume/permissions/stop) require loopback host + origin check; Cache-Control: no-store.
- CSP: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'.
- No credentials logged; no credentials in URL/query/localStorage/sessionStorage/public Intent/exported provider/logcat/RELEASE.txt/git.

### 5.2 Android (frozen R09 APK path)

- Package: app.openpocket.client; MainActivity with Standalone + Connected entry modes.
- OpenPocketRuntime: prepares pinned Alpine musl rootfs, launches OpenCode 2.4.2 under PRoot on 127.0.0.1:4096, starts on-device Go bridge on 127.0.0.1:8787, loads workbench in WebView.
- POCKET_LOCAL_AUTH=required mode: /pocket/* Basic realm "OpenPocket local"; app-private SecureRandom bridge credential, separate from OpenCode password; never in WebView JS/URL/log.
- extractNativeLibs=true; arm64 abiFilter; network_security_config 127.0.0.1 only.
- Frozen product APK: 1ceec623…59e5 (no code change in R24–R28 unless Owner approves).

### 5.3 iOS (source-only, build deferred)

- SwiftUI + URLSession + Keychain; only loopback; no inference, no payment, no physical device.
- IOS_TOOLCHAIN_BLOCKED: no Xcode/xcodebuild/iPhoneOS SDK/simctl; headless swiftc core tests only.
- C1 Direct Provider source retained as candidate, not Lite runtime.

### 5.4 CLI (headless product executable)

- openpocket-cli compiled with swiftc (macOS Swift CLI toolchain; no Xcode, no iOS simulator, not an iOS app).
- Reuses shared C1 core only: C1Client, C1Persistence, C1ContextHarness, C1ProviderAdapter, C1ProviderConfiguration, C1Keychain. No second adapter/context-store/conversation-store/admission-ledger.
- Commands: status / new / send / list / show / export / cancel; --help exit 0; unconfigured profile reports unconfigured (not success); missing credential rejected explicitly.
- --data-dir default ./.openpocket-cli-data relative to cwd; isolated per invocation; never overwrites existing conversations.
- Terminal states distinguishable: REJECTED_BEFORE_SEND / COMPLETED_AND_PERSISTED / CANCELLED / UNKNOWN_OUTCOME / PERSISTENCE_FAILED / PROVIDER_REJECTED.

## 6. Constraints & invariants (H1–H10)

H1: Single Builder (DSH); no parallel agents; no GitHub push/merge/Actions/force-push/scheduled service.
H2: Blast radius per code slice: 1–2 files, ≤150 lines changed; contract/API changes before implementation; immediate compile+test+verify after each change.
H3: MAX_TEST_COST_USD=0.00; MAX_OUTPUT_TOKENS=512; MAX_REQUEST_WALL_TIME_SECONDS=120; MAX_NEW_TOTAL_INFERENCE_REQUESTS=2; no paid fallback; no auto-retry; no credential reuse; no scanning other agents' secrets.
H4: INSTALL_XCODE=FALSE; INSTALL_IOS_SIMULATOR=FALSE; INSTALL_NEW_TOOLCHAIN=FALSE.
H5: No physical device; emulator-5554 pre-check only; Android live turn requires Owner credential input via formal App UI (never adb shell input text / pasted to AI conversation).
H6: No second Agent engine / second Runtime / SQLite / new third-party packages / lockfile upgrades / hardcoded provider/model / curl-as-product-turn / fixture-as-success.
H7: UI first-party < 100 KiB compressed; no remote fonts; no glass blur; no large framework.
H8: Only loopback (127.0.0.1) or private HTTPS/VPN single-user; no public sharing service; no auto-resend / unknown-as-success.
H9: Gate A/D requirements preserved: task ID, persistent journal, event cursor, permission card, actual artifact; do not claim unknown as success.
H10: Go stdlib + Journal v2 + vanilla HTML/CSS/JS + Material Design 1 invariants unchanged; Rust only on proven hotspot with equivalent regression.

## 7. Acceptance

- dist/lite-r28/ delivery: source.zip, lite.bundle, lite-review-delivery.zip, RELEASE.txt, SHA256SUMS; optional openpocket-lite-debug.apk if Android build succeeds; optional web-preview.zip if Web preview completes.
- Verification: git fsck --full; git diff --check; git bundle verify; isolated bundle restore; source tree identity; ZIP CRC; shasum -a 256 -c SHA256SUMS.
- Source HEAD / Build HEAD / Delivery HEAD recorded separately; no self-referencing manifest hash cycle.
- ZIP excludes secrets, cache, unauthorized third-party assets, duplicate dist, user private data.
- No REAL RELEASE_READY=YES until live provider turn verified; target status: OPENPOCKET_LITE_REVIEW_PENDING / ANDROID_LITE_PREVIEW_READY (if APK builds) / IOS_NATIVE_BUILD_DEFERRED_BY_OWNER / SERVICE_LIVE_NOT_RUN.
