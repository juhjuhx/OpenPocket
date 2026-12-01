# RESUME.md — R09 Android Standalone Preview（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
把已驗證的 Android Runtime 能力整合成正式 Android Standalone Preview：本機 OpenCode 2.4.2 → 同機 Go Bridge（**本輪新增本機認證**）→ 原生 WebView 認證 → 既有 OpenPocket 工作台 → Session / Stop / Restart。停於 **ANDROID_STANDALONE_PREVIEW_REVIEW_PENDING**。

## State (2026-12-01 13:10 Asia/Taipei)
- **HEAD**：`9b839b8`（R09 Android standalone preview host）← `6df3177`（R09 local auth）← `b5c65eb`（R08）
- **Branch**：`builder/deepseek-r08`（沿用 R08 分支，未開新分支）
- **Worktree**：`/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`
- **主 worktree**：`/Users/huang/Desktop/OpenPocket`（`main` @ `3a1b2c9`，未修改）
- **Last verified checkpoint**：28 筆，見 `R09_CHECKPOINTS.json`（22 PASS / 3 NOT_RUN / 1 BLOCKED / 1 NOT_MEASURED / 1 NOTE 級）
- **APK**：`mobile/android/app/build/outputs/apk/debug/app-debug.apk` SHA256 `1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5`，193,200,071 B
- **Bridge ELF**：`.toolchain/r09-bridge/libopenpocket_bridge.so` SHA256 `78e4c4d12d57c6e06afdb92909213e824196e60563ba102699e916739fd0400a`，6,422,663 B

## 本輪完成的四件事
1. **Go Bridge 本機認證**（`policy_local.go`、`policy_local_test.go`、`main.go`）：`POCKET_LOCAL_AUTH=required` + `POCKET_LOCAL_PASSWORD`（≥24）→ `/pocket*` 全部要求 HTTP Basic，realm `OpenPocket local`；靜態外殼保持公開。未設定時桌面與 private-HTTPS 行為位元不變。
2. **ARM64 Bridge 重建**：舊 `60267f85…` 不含認證，**不可**再包進 APK。新 `78e4c4d1…`。
3. **正式產品整合**（`mobile/android`）：Probe 能力收斂為 `app.openpocket.client.runtime.OpenPocketRuntime`；`MainActivity` 改為模式選擇 + 啟動序列 + 工作台 WebView + 原生 HTTP 認證。
4. **生命週期修正**：旋轉不再拆掉 Runtime（`configChanges` + `onDestroy` 的 `isFinishing()` 守衛）。

## 驗證方式（可重跑）
```bash
export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
export ADB=/Users/huang/Desktop/OpenPocket/.toolchain/android-sdk/platform-tools/adb
export PATH=/Users/huang/Desktop/OpenPocket/.toolchain/go/bin:$PATH
export GOCACHE=/Users/huang/Desktop/OpenPocket/.toolchain/go/gocache
cd ~/Desktop/OpenPocket-DeepSeek
go test -count=1 ./... && go test -race -count=1 ./... && go vet ./... && node --check web/app.js
cd mobile/android && ./gradlew :app:assembleDebug :app:lintDebug :app:connectedDebugAndroidTest
```

## Blockers / pending approval（需人工，不自動處理）
- **Journal turn-level 持久化**：需真實模型推論，本輪未授權 → `NOT_RUN`。
- **真機**：`DEVICE_BLOCKED`（無授權實體裝置）。
- **16 KB page 執行**：靜態 LOAD alignment 已達標，但無 16 KB page 裝置可實跑 → `NOT_RUN`。
- **第三方二進位發布者信任**（Androc / PRoot / OpenCode 再散布授權）→ 正式分發阻斷項，需 Owner 裁決。
- **iOS C1 Direct Provider**：ADR 未批准，未啟動。
- **Connected 模式的遠端密碼對話框**：`showRemoteAuthPrompt` 已實作但本輪未做動態回歸（emulator 無可用私人 HTTPS 端點）→ 僅 Go 單元測試覆蓋。

## Next exact action
1. Reviewer 以 `R09_CHECKPOINTS.json` 對帳 22 個 PASS 的證據檔。
2. 若要推進 Gate A：取得 Owner 對「一次簡短推論」的授權，跑單一 turn 使 Journal 有非空內容。
3. 真機到位後補 `DEVICE_VERIFIED`。
