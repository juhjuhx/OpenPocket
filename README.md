# OpenPocket R2 — task-first lightweight AI shell

Prototype / connected runtime development candidate. Go 1.22+ standard library, native HTML/CSS/JS, no Node runtime. Built desktop executables are console-hosted browser UI, not installers. Android/iOS client source is included but not compiled. OpenCode itself is NOT bundled. No real model requests verified.

## Quick start
Linux/macOS: extract, `chmod +x openpocket-*` if necessary, run appropriate executable. Windows: run `openpocket-windows-amd64.exe` from PowerShell. Open `http://127.0.0.1:8787`. Default is honest preview mode, no fake AI response. Source: `go run .`; build: `go build -trimpath -ldflags='-s -w' -o openpocket .`; all desktop targets: `./scripts/build.sh`. Use `POCKET_PORT` for local port. No global install needed.

## Actual OpenCode (experimental)
Install an authorized original OpenCode 2 runtime yourself. Read its exact docs/version. Start its server on loopback in a dedicated test workspace, with a restricted agent and cost-safe configuration. Set `POCKET_RUNTIME_URL=http://127.0.0.1:4096`, `POCKET_RUNTIME_AGENT=<your actual restricted agent id>`, `POCKET_ENABLE_LIVE=yes`; optionally provide `POCKET_RUNTIME_AUTH` securely in host environment (full header value). Start bridge. Use synthetic text only initially. The price filter is not a billing guarantee; do not use if model policy disallows the task. Session registry is in memory; no durable live resume, no automatic replay. No arbitrary file uploads, no tool-approval UI yet. Agent must enforce permissions independently. See architecture.

## Phone private access (single user)
Run the bridge on a private host over a VPN. Acquire a trusted TLS certificate matching the exact hostname and configure firewall; never expose to public Internet or port-forward unauthenticated. Set `POCKET_PRIVATE_ORIGIN=https://your-private-host:8787` (no trailing slash), `POCKET_PRIVATE_BIND=<actual private or VPN IP>:8787`, `POCKET_PRIVATE_PASSWORD=<random password at least 24 characters>`, `POCKET_TLS_CERT=<cert file>`, `POCKET_TLS_KEY=<key file>`. Then run bridge; visit matching HTTPS address in Safari/Chrome, user `pocket` and your password. Install home screen shortcut if desired. No public proxy, no multi-user isolation; use only own trusted devices/network. Do not bypass certificate verification. Native source/build requirements in `mobile/README.md`; no APK or IPA is claimed. A local Android runtime may be investigated using a dedicated Termux/PRoot environment.

## Tests
`go test -v ./...`, `go vet ./...`, `node --check web/app.js`. Optional Python Playwright/Chromium `python tests/browser_smoke.py` (DOM fixture, not real transport). `go test -run '^$' -bench BenchmarkRoute -benchmem` synthetic CPU baseline. See `docs/evidence/VERIFY.txt` for actual run evidence. No real OpenCode or mobile device execution verified.

## Engineering handoff
**HANDOFF_READY / PRODUCT_RELEASE_BLOCKED.** 已初始化本地 Git，請勿重新 init。先讀 `AGENTS.md`、`TODO.md`、`PROMPT.md`，再讀 `docs/ARCHITECTURE.md`、`docs/DESIGN.md`、`docs/RESEARCH.md`、`docs/REVIEW.md`、`docs/evidence/VERIFY.txt`。歷史 R1 文件可從第一個 commit 取回。以 `sha256sum -c SHA256SUMS` 與 `git fsck --full` 驗證交接，`sh scripts/verify.sh` 重跑本地驗證；Windows 可依序執行腳本內 Go/Node 指令。

兩個原創候選 skills 尚未啟用。沒有封裝 OpenCode、模型權重或其他第三方程式碼；對外發行前確認授權選擇。未設定遠端、未執行 GitHub Actions、未派遣外部 Builder。外部工具與真機阻礙依 TODO 管理。桌面 cross-build 不等於在該 OS 執行通過。
