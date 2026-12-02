# R14 — Official Android Interop Closure & iOS C1 Source Convergence

Builder: DSH / hy4flash-free · Timezone: Asia/Taipei · Baseline HEAD `d87ae234568cf7cf640f488ebd4e0f97618eaec5`

## 1. Scope

R14 closes two R13 follow-ups under the existing Owner approval (m01469): (a) correct the R13 interop verdict — the package measured there was OpenPocket's own `app.openpocket.client`, not the official OpenCode Android client; (b) do a genuine read-only interop with the **official** Android client against an isolated OpenCode 2.4.2 runtime; (c) converge the iOS C1 source into one coherent, headlessly testable App target. No model inference, no payment, no physical device, no remote publishing, no product APK rebuild.

## 2. Official Android interop

**Identity** — `.toolchain/r13/opencode-android-dev-latest.apk`: 144,268,902 B, SHA256 `073b36b80a652126389d866430f4e83382f0aacecaf00df2fb5f6e2ac46398a9`, `aapt dump badging` → `package name='ai.opencode.mobilecode.debug' versionCode='363' versionName='0.1.0-cc38316'`, apksigner v2: true, signer CN=Android Debug, cert SHA256 `0b39d48b0473ccc8b1981fa9dc2ebe0822eb4ba74aa67c725e9dd801da6391f9`. The package identity is distinct from OpenPocket's `app.openpocket.client`; R13's label was therefore wrong and is corrected here (`R13 verdict correction: PASS`).

**Setup** — emulator-5554 (Android 15 / SDK 35 / arm64-v8a). Official client installed alongside the R08 runtime probe (`app.openpocket.probe`). Probe prepared rootfs (7,409 entries) and started OpenCode 2.4.2 listening on 127.0.0.1:4096; `adb forward tcp:44096 tcp:4096`. The official app's "Enter a Server Manually" form was used with address `http://127.0.0.1:4096`, username `opencode`, and the probe's transient runtime password (never recorded in evidence artifacts). No pairing server, no LAN, no external endpoint.

**What worked** — with correct credentials the official client loaded its authenticated workbench (`official-correct-auth.png`); HTTP-layer checks were 401 (no auth), 401 (wrong password), 200 (correct). A real test session `ses_dcf4045c6ffeGS38cbCmm2q2k4` titled `R14-OFFICIAL-INTEROP-TEST` was created through the isolated runtime with `cost: 0` and **no prompt/inference**, and appeared in the official app's Recents list (`official-sessions.png`, `official-session-hierarchy.xml`). This proves the official client authenticated to the isolated 2.4.2 runtime and read real session metadata. HTTP-layer checks alone do not constitute official-app success; the official UI state is the evidence used.

**What failed** — official logcat shows the app's event stream cannot open against this runtime: `OpenCode/stream: Event stream didn't open; reconnecting`, `Stream failed: timedOut`, plus `GET /api/agent`, `/api/shell`, `/api/experimental/job` timeouts. Direct probing showed `/api/event`, `/api/agent`, `/api/experimental/job` return *"Empty reply from server"*, while `/api/model`, `/api/session`, `/api/project` return 200. This is a concrete API version mismatch: the official `dev-latest` client (commit `0455643d`, pinned research `cc38316`) expects an SSE/event contract that the pinned OpenCode 2.4.2 isolated runtime does not serve. Full official-client runtime interop is therefore `BLOCKED_BY_API_VERSION_MISMATCH`, not a product defect in OpenPocket.

**Cleanup** — official client and probe stopped, port-forward removed, no listener on 4096 left, no model request sent. Evidence: `.toolchain/r14/official-interop-logcat.txt` (27,338 B), `official-session-hierarchy.xml` (18,578 B), screenshots, `runtime-crash-logcat.txt`.

## 3. iOS C1 source convergence

Toolchain: `IOS_TOOLCHAIN_BLOCKED` — no Xcode.app, no xcodebuild, no iPhoneOS SDK, `xcrun simctl` unavailable; only Swift 6.1.2 CLI with Foundation/Combine. `build.sh` now exits with explicit `XCODEGEN_UNAVAILABLE` / `IOS_TOOLCHAIN_BLOCKED`. No iOS simulator build is claimed.

Source fixes:
- Exactly one `@main` (`OpenPocketApp.swift`). `C1DirectProviderApp.swift` is now `C1DirectProviderEntry` (a plain `View`); `RootView` is a mode selector between Connected Remote and C1 Direct Provider.
- Removed duplicate `C1Error` / `C1Session` declarations from the old client; consolidated all contracts in `C1Models.swift`.
- `C1ProviderAPI.swift`: pure-Foundation adapter that decodes the real OpenCode 2.4.2 `{ "data": ... }` envelopes; maps 401/429/5xx to typed errors; credentials are injected, never stored in the adapter, logged, or exported.
- `C1ContextHarness.swift`: bounded, deterministic snapshot (max 12,000 chars by default, oldest-first truncation, current prompt injected exactly once). No RAG/MCP, no unbounded history.
- `C1Persistence.swift`: native atomic JSON persistence; uncertain turns (`submitting`/`streaming`/`interrupted`/`unknownOutcome`) are reconciled to `unknownOutcome` on relaunch and **never auto-replayed**; exported JSON contains no credential fields.
- `C1Client.swift` rewritten as a thin adapter: Keychain `kSecAttrAccessibleWhenUnlockedThisDeviceOnly`, credential only injected into the API, only session catalog/read/create operations, `recordPendingTurn` records structure without synthesizing an assistant answer.
- `project.yml` lists all sources once; `build.sh` gates on toolchain availability.

**Headless verification** — XCTest is unavailable via CLI (`no such module 'XCTest'`), so a plain assertion runner (`main.swift`) was compiled with `swiftc` against the five Foundation-only files. Result: `RESULT passed=16 failed=0` covering context bound, no duplicate prompt injection, session envelope decoding, session-list envelope decoding, uncertain-turn detection, persistence round-trip, reconcile, and credential-free export. This validates pure core logic only — not SwiftUI views, not an iOS simulator build.

**Go/web regression** — `go test -count=1 ./...` ok, `go vet ./...` clean, `go build -trimpath` ok, `node --check web/app.js` exit 0. Product baseline APK `1ceec623…59e5` unchanged.

## 4. Verdict and blockers

`OFFICIAL_ANDROID_READ_ONLY_INTEROP: PARTIAL_VERIFIED_ON_ISOLATED_EMULATOR` (auth + session-list verified; full runtime contract blocked by API version mismatch). `IOS_C1_SOURCE: CONVERGED_HEADLESS_TESTED_NOT_SIMULATOR_BUILT`. Overall: `R14_REVIEW_PENDING`. Unchanged blockers: `PROVIDER_BLOCKED`, `DEVICE_BLOCKED`, `IOS_TOOLCHAIN_BLOCKED`, `RELEASE_READY_NO`; third-party publisher trust and redistribution authorization remain Owner decisions.
