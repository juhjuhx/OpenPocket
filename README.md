# OpenPocket R1 — task-first lightweight AI shell

Prototype / connected runtime development candidate. Go 1.22+ standard library, native HTML/CSS/JS, no Node runtime. Built desktop executables are console-hosted browser UI, not installers. Android/iOS client source is included but not compiled. OpenCode itself is NOT bundled. No real model requests verified.

## Quick start
Linux/macOS: extract, `chmod +x openpocket-*` if necessary, run appropriate executable. Windows: run `openpocket-windows-amd64.exe` from PowerShell. Open `http://127.0.0.1:8787`. Default is honest preview mode, no fake AI response. Source: `go run .`; build: `go build -trimpath -ldflags='-s -w' -o openpocket .`; all desktop targets: `./scripts/build.sh`. Use `POCKET_PORT` for local port. No global install needed.

## Actual OpenCode (experimental)
Install an authorized original OpenCode 2 runtime yourself. Read its exact docs/version. Start its server on loopback in a dedicated test workspace, with a restricted agent and cost-safe configuration. Set `POCKET_RUNTIME_URL=http://127.0.0.1:4096`, `POCKET_RUNTIME_AGENT=<your actual restricted agent id>`, `POCKET_ENABLE_LIVE=yes`; optionally provide `POCKET_RUNTIME_AUTH` securely in host environment (full header value). Start bridge. Use synthetic text only initially. The price filter is not a billing guarantee; do not use if model policy disallows the task. Session registry is in memory; no durable live resume, no automatic replay. No arbitrary file uploads, no tool-approval UI yet. Agent must enforce permissions independently. See architecture.

## Phone private access (single user)
Run the bridge on a private host over a VPN. Acquire a trusted TLS certificate matching the exact hostname and configure firewall; never expose to public Internet or port-forward unauthenticated. Set `POCKET_PRIVATE_ORIGIN=https://your-private-host:8787` (no trailing slash), `POCKET_PRIVATE_BIND=<actual private or VPN IP>:8787`, `POCKET_PRIVATE_PASSWORD=<random password at least 24 characters>`, `POCKET_TLS_CERT=<cert file>`, `POCKET_TLS_KEY=<key file>`. Then run bridge; visit matching HTTPS address in Safari/Chrome, user `pocket` and your password. Install home screen shortcut if desired. No public proxy, no multi-user isolation; use only own trusted devices/network. Do not bypass certificate verification. Native source/build requirements in `mobile/README.md`; no APK or IPA is claimed. A local Android runtime may be investigated using a dedicated Termux/PRoot environment.

## Tests
`go test -v ./...`, `go vet ./...`, `node --check web/app.js`. Optional Python Playwright/Chromium `python tests/browser_smoke.py` (DOM fixture, not real transport). `go test -run '^$' -bench BenchmarkRoute -benchmem` synthetic CPU baseline. See `docs/VERIFY.txt` for actual run evidence. No real OpenCode or mobile device execution verified.

## Engineering handoff
Read `docs/ARCHITECTURE_R1.md`, `docs/RESEARCH_R1.md`, `docs/BUILD_NEXT.md`, `mobile/README.md`. R0 `PRODUCT.md` / `EVIDENCE.md` are historical and superseded by R1 contract. Two original candidate skill manifests under `skills/`, not activated. No third-party runtime code bundled. Confirm license choice before external publication. GitHub repository creation/push and ACP remote dispatch were not performed.
