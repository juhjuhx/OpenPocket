# RESUME.md — R14 Official Interop Closure & iOS C1 Convergence（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
修正 R13 驗收語義（官方 App package 誤記），完成官方 Android App 對隔離 OpenCode 2.4.2 runtime 的真正唯讀互通，並把 iOS C1 源碼收斂成單一連貫、可 headless 驗證的 App Target。無推論、無付費、無真機、無 iOS simulator build（工具鏈阻斷）、無產品 APK 重編 → 停在 `R14_REVIEW_PENDING`。

## State（2026-12-02 10:00 Asia/Taipei）
- **HEAD（本輪交付後）**：見 `git rev-parse HEAD`；round 開始為 `d87ae234568cf7cf640f488ebd4e0f97618eaec5`（R13 docs），分支 `builder/deepseek-r08`，worktree `/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`。
- **產品基線 APK**：`1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5`，本輪未重編、未改名。
- **官方 APK**：`.toolchain/r13/opencode-android-dev-latest.apk` SHA `073b36b8…98a9` / 144,268,902 B / package `ai.opencode.mobilecode.debug`。
- **Last verified checkpoint**：`R14_CHECKPOINTS.json`；`git fsck --full` exit 0；Go test/vet/build ok、`node --check` ok、headless 核心 16/16 PASS。

## 本輪實際完成
1. P0-B R13 語義修正：官方 App package = `ai.opencode.mobilecode.debug`（非 `app.openpocket.client`），R13 401/401 不判定官方連線成功。
2. P0-C 官方 APK 身分與簽章核對（aapt badging + apksigner v2）。
3. P0-D 官方 App 手動 loopback 真正唯讀互通：工作台載入、HTTP 401/401/200、隔離 session cost=0 於官方 Recents 可見。**完整 Runtime contract 被 `API_VERSION_MISMATCH` 阻斷**（SSE/event 端點 Empty reply）；非 OpenPocket 缺陷。已清理程序/forward/port。
4. P1 iOS C1 源碼收斂：`IOS_TOOLCHAIN_BLOCKED`（無 Xcode/simctl）→ 無 simulator build；單一 `@main`、合併重複型別、新增 `C1Models`/`C1ProviderAPI`/`C1ContextHarness`/`C1Persistence`、改寫 `C1Client`/`C1WorkbenchView`/`OpenPocketApp`/`project.yml`/`build.sh`。
5. P1-F Headless 核心驗證：XCTest CLI 不可用 → `swiftc` 編 5 個 Foundation-only 檔成 assertion runner（`/tmp/c1tests`），`RESULT passed=16 failed=0`。此為核心邏輯，非 simulator build。
6. 交付：`R14_CHECKPOINTS.json`、`docs/evidence/R14_INTEROP_AND_IOS_REPORT.md`、`TODO.md`/`AGENTS.md`/本檔更新、`dist/r14` 交付包。

## 下次恢復的精確動作
1. 讀 `R14_CHECKPOINTS.json`、`docs/evidence/R14_INTEROP_AND_IOS_REPORT.md`；核對 HEAD 與 dist/r14 SHA256SUMS。
2. 若要解 iOS simulator build：需 Owner 批准安裝 Xcode + XcodeGen（`IOS_TOOLCHAIN_BLOCKED` 解除），再跑 `bash mobile/ios/build.sh`；Core 邏輯已 headless 驗證，無需重寫。
3. 若要解官方完整互通：需確認官方 client commit (`0455643d` / pinned `cc38316`) 與 OpenCode runtime 版本的 SSE/event contract 相容（目前 2.4.2 不提供 `/api/event` 等），非本 repo 可單方面修。
4. 真實模型 Turn 需 Owner 明確授權 Provider + 檢查定價/額度；現 `PROVIDER_BLOCKED`，不得偷偷推論或付費。

## 陷阱
- 不要把 headless Swift 核心測試 16/16 當成 iOS simulator build 或 App 上線。
- 不要把 HTTP 層 401/401/200 冒充官方 App UI 成功；官方成功依據是 UI 工作台載入 + Recents 可見 session。
- 不要把官方完整互通失敗當成 OpenPocket 產品缺陷；是上游客戶端/執行版本 contract 不符。
- 官方 App package 是 `ai.opencode.mobilecode.debug`，不是 `app.openpocket.client`（後者為 OpenPocket 自有）。
