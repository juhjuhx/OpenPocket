# RESUME.md — R11 Product Activation（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
在已交付的 R10 Android Internal Alpha 上解除產品啟用阻斷：凍結 R09/R10 基線、修正驗收語義、建立授權/設備矩陣、整理 Provider 與實際使用契約、準備 Android 真機與 iOS 下一階段（C1 ADR）。真機與模型推論未授權，因此停在 **PRODUCT_ACTIVATION_READY / EXTERNAL_GATES_BLOCKED**。不重做 R05–R10 的 Runtime 建置/Probe/完整 Emulator 探索。

## State (2026-12-01 14:25 Asia/Taipei)
- **HEAD**：`605dd77d4b5d7cd194a5f72950a2403e75c01416`（parent `dbf15e4`，產品基線 `8812c46` 為祖先）
- **Branch**：`builder/deepseek-r08`（沿用，單一活動 Builder，未開新分支）
- **Worktree**：`/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`（git worktree list 為準；未移動/刪除/重建）
- **R09 產品 APK**：SHA256 `1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5`，193,200,071 B；本輪**無產品碼修改**，沿用 R09 APK，不重編、不改名。
- **Bridge ELF**：`78e4c4d12d57c6e06afdb92909213e824196e60563ba102699e916739fd0400a`（含本機認證）。
- **R10 artifacts（本輪重新計算並一致）**：source.zip `3c3e3b9e…0925`、bundle `c0e01681…dd95`、review zip `58201368…4d81`。
- **Last verified checkpoint**：`R11_CHECKPOINTS.json` PASS=14 / NOT_RUN=2 / BLOCKED=8；`git fsck --full` exit 0；`shasum -c SHA256SUMS` 全 OK。

## 本輪實際完成
1. **P0-A 凍結**：HEAD/parent/祖先/worktree/狀態/fsck 對帳；APK + R10 三件 SHA 逐字一致（Builder 計算，不冒充 ChatGPT fresh independent verification）。
2. **P0-B 語義**：R10 的 `503→failed→200 reused` 是失敗路径 + 冪等證據，非成功 Turn；E2E 走 Java `HttpURLConnection`，非 WebView JS，如實標註。
3. **P0-C 授權矩陣**：`R11_ACTIVATION_STATE.json` 全欄位；adb 只有 emulator-5554 → DEVICE_BLOCKED；無推論/付费/device/install/release/iOS 授權。
4. **P0-D Provider**：`PROVIDER_ACTIVATION.md` 以釘選 2.4.2 catalog 與 `router.go`/`runtime.go` 為準；線上文件僅線索；盤點 credential/policy 缺口與安全單次測試前置。
5. **P1-A/B/C**：`PRODUCT_CAPABILITY_MATRIX.md`、C1 三文件、`RELEASE_BLOCKERS.md` 完成；無 iOS build、無發布。
6. **條件式關卡**：P0-E 首個真實 Turn / P0-F 真機皆因無授權 NOT_RUN / BLOCKED。

## 驗證方式（可重跑）
```bash
cd ~/Desktop/OpenPocket/OpenPocket-DeepSeek
git rev-parse --show-toplevel && git rev-parse HEAD && git status --short && git worktree list --porcelain && git fsck --full
shasum -a 256 dist/r09/openpocket-r09-standalone-preview-arm64-debug.apk \
  dist/r10/openpocket-r10-source.zip dist/r10/openpocket-r10.bundle \
  dist/r10/openpocket-r10-review-delivery.zip
(cd dist/r10 && shasum -a 256 -c SHA256SUMS)
/Users/huang/Desktop/OpenPocket/.toolchain/android-sdk/platform-tools/adb devices -l
python3 -c "import json; json.load(open('R11_ACTIVATION_STATE.json')); json.load(open('R11_CHECKPOINTS.json'))"
```

## Blockers（如實保留，不自動處理）
- **真機**：無 Owner 授權設備，adb 只有 emulator → `DEVICE_BLOCKED`；不重跑完整 R10、不建 AVD。
- **LIVE provider / Journal turn-level**：無推論授權 → `PROVIDER_BLOCKED` / `NOT_RUN`；不用 DSH 工程 API Key、不換 provider、不反覆重試。
- **Connected 動態回歸**：無授權 HTTPS test bridge → `CONNECTED_INFRA_BLOCKED`。
- **16 KB page**：無 16 KB 裝置 → `16KB_RUNTIME_NOT_RUN`（靜態 alignment 不代表 runtime PASS）。
- **真實 Permission Gate**：A3 仍 BLOCKED；R10 的 503 不是 permission 核准。
- **第三方 publisher 信任 / 再散布 / GPL-LGPL 對應原始碼 / 正式簽署** → `RELEASE_READY: NO`，需 Owner 裁決。
- **iOS C1**：`OWNER_APPROVAL_PENDING`，未啟動。

## Next exact action
1. Reviewer(ChatGPT) 以 `R11_CHECKPOINTS.json` / `R11_ACTIVATION_STATE.json` 對帳 14 PASS 與各 BLOCKED/NOT_RUN。
2. 解 `PROVIDER_BLOCKED`：取得 Owner 對一次簡短推論的明確授權（provider/model/cost cap），核對合法 access、zero-cost 可查、有效 deny policy、`automations=false` 後才跑單一 Turn。
3. 解 `DEVICE_BLOCKED`：Owner 指定並授權實體 ARM64 裝置與 APK 安裝後才做 R11 P0-F 驗收。
4. iOS C1：取得 Owner 明確批准與 cost cap 後，由 C1_NEXT_BUILDER 另立 Gate C。

## Discipline reminders
- 單一活動 Builder；不 push/merge/force-push、不觸發 Actions、不重寫 main。
- 不移動/刪除工作區；保留 GOCACHE、Gradle cache、Runtime assets。
- 只交付文件與本地 commit；若 commit 後建立 source/bundle/review ZIP，SHA 從實體檔案計算並驗證 CRC/fsck/restore。
