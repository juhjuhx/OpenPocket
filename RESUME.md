# RESUME.md — R10 Android Internal Alpha（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
在已交付的 R09 Android Standalone Preview 上執行產品路徑 Internal Alpha 驗收：正式 APK 的 Launcher→Standalone→真實 OpenCode 2.4.2→同機 Go Bridge→本機認證的既有工作台→實際（非推論）POST→Session/journal→Stop/Restart→生命週期→UI/a11y→效能與第三方供應鏈收束。停於 **INTERNAL_ALPHA_REVIEW_PENDING**；真機/Provider/16KB/第三方信任未授權時如實標 BLOCKED。

## State (2026-12-01 14:00 Asia/Taipei)
- **HEAD**：`dbf15e4`（test(r10): exercise real journal-backed POST without inference）← `8812c46`（R09 交付）← `aa1d0c7` ← `9b839b8` ← `6df3177` ← `b5c65eb`（R08）
- **Branch**：`builder/deepseek-r08`（沿用，未開新分支）
- **Worktree**：`/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`（已搬入主 repo 內）；主 worktree `/Users/huang/Desktop/OpenPocket` 仍在 `3a1b2c9`
- **R09 交付 APK**：SHA256 `1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5`，193,200,071 B；本輪**未修改任何產品原始碼/Go/Runtime**，故沿用 R09 APK，不改名偽造 R10 APK。
- **Bridge ELF**：SHA256 `78e4c4d12d57c6e06afdb92909213e824196e60563ba102699e916739fd0400a`（含本機認證）。
- **Last verified checkpoint**：22/22 E2E checkpoint PASS（`.toolchain/r10-green-test.log` / JUnit XML）；`BUILD SUCCESSFUL in 1m 45s`；`tests=1 failures=0 errors=0`。

## 本輪實際完成
1. **P0-A 對帳**：HEAD 乾淨、R08 為祖先、fsck exit 0；R09 四個 artifact SHA 逐字比對一致。
2. **P0-C 安全 smoke**：13 個 local-auth 測試 PASS；外殼無憑證；所有 `/pocket*` 路由受 Basic `OpenPocket local` 保護；401/401/200 矩陣。
3. **有效 WebView POST（無推論）**：RED 根因 `session unavailable or busy`（session 鎖）——不是程式缺陷；改走 idempotency 路徑後：`WORKBENCH_POST_NOINFER HTTP 503`（admission 前拒絕）→ `TASKS_AFTER_POST` journal 真實寫入 `state=failed` → `WORKBENCH_POST_REAL HTTP 200 {"reused":true,"state":"failed"}`。無模型呼叫、無 404 冒充。commit `dbf15e4`。
4. **P0-E 產品路徑 E2E**：真實 runtime + 同機 bridge 22 checkpoint 全 PASS。
5. **P1-B UI/UX**：Launcher 啟動、五 tab、主題切換、設定/檔案頁明確「未接入/留待後續」標記、無假按鈕、WebView/EditText hierarchy 驗證。
6. **P1-D 生命週期**：旋轉/背景/前景/BACK 全程 runtime 進程數稳定（2→2→2→2→0，12s 後 0）。
7. **P2 效能**：app PSS 45,313 KB / RSS 143,204 KB / 24 threads；libopencode2_bin RSS 159,140 KB；libproot.so RSS 3,584 KB；idle CPU 0%；page 4096。

## 驗證方式（可重跑）
```bash
export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
export ANDROID_AVD_HOME=/Users/huang/Desktop/OpenPocket/.toolchain/android-sdk/avd
export ANDROID_SDK_ROOT=/Users/huang/Desktop/OpenPocket/.toolchain/android-sdk
export PATH=/Users/huang/Desktop/OpenPocket/.toolchain/go/bin:$PATH
export GOCACHE=/Users/huang/Desktop/OpenPocket/.toolchain/go/gocache
cd ~/Desktop/OpenPocket/OpenPocket-DeepSeek
go test -count=1 ./... && go test -race -count=1 ./... && go vet ./... && node --check web/app.js
cd mobile/android && ./gradlew :app:assembleDebug :app:lintDebug :app:connectedDebugAndroidTest
```

## Blockers（如實保留，不自動處理）
- **LIVE provider Turn / Journal turn-level**：無 Owner 明確推論授權 → `PROVIDER_BLOCKED` / `NOT_RUN`；未用 DSH 工程 API Key、未換 Provider。
- **真機**：adb 只有 `emulator-5554` → `DEVICE_BLOCKED`。
- **Connected 動態回歸**：無授權 HTTPS test bridge → `CONNECTED_INFRA_BLOCKED`；僅 URL 格式驗證（http:// 與 userinfo 被拒）。
- **16 KB page runtime**：靜態 LOAD alignment 已達標，無 16 KB 裝置 → `16KB_RUNTIME_NOT_RUN`。
- **第三方 publisher 信任與再散布授權**（Androc / PRoot / OpenCode）→ `RELEASE_READY: NO`，需 Owner 裁決。
- **iOS C1 Direct Provider**：ADR 未批准，未啟動。

## Next exact action
1. Reviewer 以 `R10_CHECKPOINTS.json` / `docs/evidence/R10_INTERNAL_ALPHA_REPORT.md` 對帳 22 個 PASS 與各 BLOCKED/NOT_RUN。
2. 若要解 `PROVIDER_BLOCKED`：取得 Owner 對「一次簡短推論」的明確授權，核對合法 provider/零價格/deny policy 後才跑單一 turn。
3. 真機到位後補 `DEVICE_VERIFIED`；16 KB 裝置到位後補 `16KB_RUNTIME_VERIFIED`。
