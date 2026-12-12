# BRIDGE_ANDROID_REPORT.md — R07 同機 Go Bridge

狀態：**PACKAGED_NOT_EXECUTED**（Bridge 已實際跨編譯並封裝進 R07 Probe，未在設備上執行）

## 1. 既有合約阅读

- `main.go:48-87`：`POCKET_REPO_ROOT` 必要；`POCKET_PORT`；`POCKET_RUNTIME_URL` 限 loopback/HTTPS；`POCKET_ENABLE_LIVE=yes` 與 `POCKET_RUNTIME_AGENT` 必要；`POCKET_RUNTIME_WORKSPACE` 必須在 repo root 內；Journal 路徑 `<repo>/.gate-a1/journal.json`。
- `runtime.go`、`server.go`、`router.go`、`policy.go`、`journal.go`、`recovery.go`：R01–R06 已凍結，本輪未改。
- 普通 listener 只綁 `127.0.0.1`，`protectRemote()` 只用於 `POCKET_PRIVATE_ORIGIN` 私人 HTTPS；Android loopback 不是 App UID IPC，正式整合需明確 UI→Bridge 與 Bridge→OpenCode 兩段認證邊界。

## 2. 實際建置

```
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o .toolchain/r07-openpocket-arm64 .
```

- bytes：6,357,144
- SHA256：`60267f85b830e227b5a9ca80b64555abf98f9cce2378c985dd1cbd2260395afb`
- file：ELF 64-bit ARM aarch64，statically linked，Go BuildID 存在
- 已封裝為 Probe APK 內 `lib/arm64-v8a/libopenpocket_bridge.so`（Android nativeLibraryDir，符合 W^X）

## 3. Probe 內環境契約

`ProbeRuntime.startBridge()` 在同一 PRoot rootfs 內以 App UID 啟動 bridge，環境：

- `POCKET_RUNTIME_URL=http://127.0.0.1:4096`
- `POCKET_RUNTIME_AUTH=Basic <隨機本機密碼>`（永不進日誌/UI/Git）
- `POCKET_RUNTIME_AGENT=plan`
- `POCKET_REPO_ROOT=<app files>/home/repo`
- `POCKET_RUNTIME_WORKSPACE=<app files>/home/repo/workspace`
- `POCKET_ENABLE_LIVE=yes`
- `POCKET_PORT=8787`
- `OPENCODE_DISABLE_AUTOUPDATE=1`

Bridge 與 OpenCode 在同一 host/guest 的 workspace 絕對路徑映射（`$HOME` bind 同一路徑）；Journal 落於 app-private repo。Probe 提供 `Start Bridge` / `Bridge Health` / `Stop Bridge` 按鈕與 `bridgeHealth()`（`/pocket/status`，不需額外 debug endpoint）。

## 4. 未驗證

- 未觀察到 bridge process、無 authenticated `/pocket/status` 回應。
- 未驗證 catalog/session/messages/prompt/interrupt、Journal 持久化、App restart。
- 因此狀態是 `PACKAGED_NOT_EXECUTED`，不是 `EMULATOR_BRIDGE_VERIFIED` 或 `DEVICE_VERIFIED`。

## 5. 下一個最小工作

修復 Probe rootfs 解包（見 R07 報告），在 emulator 完成 OpenCode health 後，按 `Start Bridge` → `Bridge Health` → Session create/list，再測 stop/restart；若共用 listener/auth 需調整，提交最小變更方案給 Reviewer，不作全面重構。
