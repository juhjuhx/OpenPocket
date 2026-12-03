# OpenPocket R2 — task-first lightweight AI shell

Prototype / connected runtime development candidate. Go 1.22+ standard library, native HTML/CSS/JS, no Node runtime. Built desktop executables are console-hosted browser UI, not installers. OpenCode itself is NOT bundled on desktop; the Android standalone preview pins and ships the official OpenCode 2.4.2 linux-arm64-musl build (see `RUNTIME_LOCK.json`). Android standalone preview: built, installed and runtime-verified on an arm64 emulator; real device `DEVICE_BLOCKED`. iOS client source is included but not compiled. No real model requests verified.

## Quick start
Linux/macOS: extract, `chmod +x openpocket-*` if necessary, run appropriate executable. Windows: run `openpocket-windows-amd64.exe` from PowerShell. Open `http://127.0.0.1:8787`. Default is honest preview mode, no fake AI response. Source: `go run .`; build: `go build -trimpath -ldflags='-s -w' -o openpocket .`; all desktop targets: `./scripts/build.sh`. Use `POCKET_PORT` for local port. No global install needed.

## Android standalone preview (R09)

`mobile/android` hosts the runtime on the device: it prepares a pinned Alpine musl
rootfs, launches the official OpenCode 2.4.2 binary under PRoot on
`127.0.0.1:4096`, starts the on-device Go bridge on `127.0.0.1:8787`, and loads the
existing workbench in a WebView.

The bridge requires a local credential in this mode: the app generates it on
device, keeps it app-private, and hands it to the WebView only through the
platform HTTP auth callback for the `OpenPocket local` realm. The static shell
stays public so the page can load before being challenged. Desktop and private
HTTPS behaviour is unchanged when `POCKET_LOCAL_AUTH` is unset.

```bash
export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
cd mobile/android && ./gradlew :app:assembleDebug :app:connectedDebugAndroidTest
```

Status: `ANDROID_STANDALONE_PREVIEW_REVIEW_PENDING`. Verified: build, install,
runtime start, authenticated health, bridge local auth, workbench render, session
create and restart persistence, stop releasing processes and ports. Not verified:
turn-level journal (needs inference authorisation), real device, 16 KB page
execution. Third-party publisher trust for the bundled binaries is still open.

## Actual OpenCode (experimental)
Install an authorized original OpenCode 2 runtime yourself. Read its exact docs/version. Start its server on loopback in a dedicated test workspace, with a restricted agent and cost-safe configuration. Set `POCKET_RUNTIME_URL=http://127.0.0.1:4096`, `POCKET_RUNTIME_AGENT=<your actual restricted agent id>`, `POCKET_ENABLE_LIVE=yes`; optionally provide `POCKET_RUNTIME_AUTH` securely in host environment (full header value). Start bridge. Use synthetic text only initially. The price filter is not a billing guarantee; do not use if model policy disallows the task. Session registry is in memory; no durable live resume, no automatic replay. No arbitrary file uploads, no tool-approval UI yet. Agent must enforce permissions independently. See architecture.

## Phone private access (single user)
Run the bridge on a private host over a VPN. Acquire a trusted TLS certificate matching the exact hostname and configure firewall; never expose to public Internet or port-forward unauthenticated. Set `POCKET_PRIVATE_ORIGIN=https://your-private-host:8787` (no trailing slash), `POCKET_PRIVATE_BIND=<actual private or VPN IP>:8787`, `POCKET_PRIVATE_PASSWORD=<random password at least 24 characters>`, `POCKET_TLS_CERT=<cert file>`, `POCKET_TLS_KEY=<key file>`. Then run bridge; visit matching HTTPS address in Safari/Chrome, user `pocket` and your password. Install home screen shortcut if desired. No public proxy, no multi-user isolation; use only own trusted devices/network. Do not bypass certificate verification. Native source/build requirements in `mobile/README.md`; no APK or IPA is claimed. A local Android runtime may be investigated using a dedicated Termux/PRoot environment.

## Tests
`go test -v ./...`, `go vet ./...`, `node --check web/app.js`. Optional Python Playwright/Chromium `python tests/browser_smoke.py` (DOM fixture, not real transport). `go test -run '^$' -bench BenchmarkRoute -benchmem` synthetic CPU baseline. See `docs/evidence/VERIFY.txt` for actual run evidence. No real OpenCode or mobile device execution verified.

## Engineering handoff
**HANDOFF_READY / PRODUCT_RELEASE_BLOCKED.** 已初始化本地 Git，請勿重新 init。先讀 `AGENTS.md`、`TODO.md`、`PROMPT.md`，再讀 `docs/ARCHITECTURE.md`、`docs/DESIGN.md`、`docs/RESEARCH.md`、`docs/REVIEW.md`、`docs/evidence/VERIFY.txt`。歷史 R1 文件可從第一個 commit 取回。以 `sha256sum -c SHA256SUMS` 與 `git fsck --full` 驗證交接，`sh scripts/verify.sh` 重跑本地驗證；Windows 可依序執行腳本內 Go/Node 指令。

兩個原創候選 skills 尚未啟用。沒有封裝 OpenCode、模型權重或其他第三方程式碼；對外發行前確認授權選擇。未設定遠端、未執行 GitHub Actions、未派遣外部 Builder。外部工具與真機阻礙依 TODO 管理。桌面 cross-build 不等於在該 OS 執行通過。

## R30 OpenPocket Lite (2026-12-03)

OpenPocket Lite is a thin service-router product: UI + assistant/service entry + thin routing + dialog/task presentation + platform adaptation + preference/state persistence + upstream permission presentation & return. Upstream OpenCode owns inference/Agent loop/tool execution/context compression/provider management. No second Agent engine, no SQLite, no custom Runtime, no Provider Harness.

C1 Direct Provider (iOS) retired per R30-09/R30-10 and R31-07: Mode.direct, C1DirectProviderEntry(), C1DirectProviderApp.swift, C1WorkbenchView.swift removed from iOS app target; all C1 source files (C1Client, C1Persistence, C1ContextHarness, C1ProviderAdapter, C1Keychain, C1AdmissionLock, C1Models, C1ProductCLI, tests, build scripts) removed from active build per R31-07 (commit 9d15957); only Connected Remote path remains. C1 history preserved as archived evidence only; not Lite runtime; no iOS build per `IOS_BUILD_DEFERRED_BY_OWNER`. See `docs/product/PRODUCT_LITE.md`, `docs/product/LEGACY_FREEZE.md`, `docs/product/DECISIONS.md`, `docs/review/r29/`.

R15 iOS Direct Provider evidence retained as historical archive: `evidence/r15-red-baseline.log`, `evidence/r15-green-core-final.log`, `R15_PRODUCT_ACCEPTANCE.md`, `docs/evidence/R15_DIRECT_PROVIDER_REPORT.md`. Status `R15_REVIEW_PENDING`; `PROVIDER_BLOCKED`, `IOS_TOOLCHAIN_BLOCKED`, `MODEL_BUDGET_INCOMPATIBLE`.

## R10 Android Internal Alpha (2026-12-01)
The R09 standalone preview APK was exercised end to end on an ARM64 Android 15 emulator: Launcher → local runtime (OpenCode 2.4.2) → same-device authenticated Go bridge → existing workbench → a real journal-backed POST with no model inference → session restart → lifecycle (rotation/background/back) → performance sampling. 22 E2E checkpoints and 13 local-auth unit tests pass; see `docs/evidence/R10_INTERNAL_ALPHA_REPORT.md` and `R10_CHECKPOINTS.json`. The only source change this round is an androidTest (`dbf15e4`); the product APK is unchanged from R09. Live provider turns, physical-device verification, Connected remote E2E and 16KB page runtime remain `NOT_RUN`/`BLOCKED`; third-party redistribution authorization is pending, so this is not a release.
