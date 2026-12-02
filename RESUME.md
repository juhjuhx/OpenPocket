# RESUME.md — R15 Direct Provider Product Closure (DSH Builder)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
修正 ChatGPT Reviewer 在 R14 重現的四項確定性缺陷，把 iOS C1 從誤用本機 OpenCode Runtime 的 Session client 收斂為真正的 Direct Provider（HTTPS Adapter + 本機 Conversation 工作台），修正官方 Android 互通裁決，headless 驗證後停在 `R15_REVIEW_PENDING`。C1 架構已由 Owner 批准（m02124），但不安裝 Xcode、不送真實推論。

## State（2026-12-02 10:35 Asia/Taipei）
- **HEAD**：round 起 `178556ee9cac2956f665f4a68e6d5a3697b72688`，分支 `builder/deepseek-r08`，worktree `/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`。
- **產品基線 APK**：`1ceec623…59e5`（R09）本輪未重編、未改名。Go bridge、Journal v2 無修改。
- **Last verified checkpoint**：`R15_CHECKPOINTS.json`；`git fsck --full` exit 0；headless `RESULT passed=37 failed=0`；`go test/vet/build` ok、`node --check` ok。
- **R14 dist 對帳**：source `27677a04…`、bundle `325d90e8…`、review `ea4fb156…`、RELEASE `e73cb031…` 與 Reviewer 逐字一致。

## 本輪實際完成
1. P0-A 基線對帳 + R14 SHA 逐字核對；分離 SOURCE_MANIFEST（固定快照）與 DELIVERY_SHA256SUMS（交付產物）。
2. P0-B 官方互通裁決降級：`OFFICIAL_INTEROP_PARTIAL` + `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED`；已遮蔽 R14 證據複製至 `evidence/`；不重跑 lab。
3. P0-C~E 四項缺陷 RED→GREEN：Keychain final class；Context 單一 serializedPayload budget + typed 超限錯誤；Persistence corrupt-index 安全 + 序列化寫入。RED `passed=1 failed=4` → GREEN `RESULT passed=37 failed=0`。
4. P1-A 架構收斂：ADR `OWNER_APPROVED`；Runtime envelopes 移出執行路徑；單一 `@main`。
5. P1-B/C Direct Provider：HTTPS-only Bearer+SSE adapter + C1OriginGuard；@MainActor C1Client + authorizeLive/costVerified + 真 cancel + unknownOutcome 不重送；本機 conversation 工作台。
6. P1-D 工具鏈：`IOS_TOOLCHAIN_BLOCKED`（無 Xcode/xcodebuild/xcodegen/simctl）；新增 `tests/XCTestCases.swift` 與 `tests/run-headless.sh`。
7. P2 回歸全過；交付 `dist/r15` 三檔 + bundle + RELEASE。

## 下次恢復的精確動作
1. 讀 `R15_CHECKPOINTS.json`、`R15_PRODUCT_ACCEPTANCE.md`、`docs/evidence/R15_DIRECT_PROVIDER_REPORT.md`；核對 HEAD 與 `dist/r15/SHA256SUMS`。
2. 若要解 live provider：需 Owner 明確 provider/model/endpoint + BYOK credential + 已驗證定價/cost cap + 資料外送同意（GO_LIVE_REQUIRED）；目前 `PROVIDER_BLOCKED`。
3. 若要解 iOS simulator build：需 Owner 批准安裝 Xcode + XcodeGen（IOS_TOOLCHAIN_BLOCKED 解除），再 `bash mobile/ios/build.sh`；core 已 headless 驗證。
4. 官方完整互通需確認 upstream client 與 runtime 版本 contract；非本 repo 可單方修。

## 陷阱
- 不要把 headless Swift 37/37 當成 iOS simulator build 或可安裝 App。
- 不要把 adapter contract 通過當成 `LIVE_PROVIDER_VERIFIED`（PROVIDER_BLOCKED）。
- 不要把 R14 `API_VERSION_MISMATCH` 當成已確認根因（現為 `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED`）。
- `C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes 只供離線測試，不是 Direct Provider API。
- 官方 App package 是 `ai.opencode.mobilecode.debug`，不是 `app.openpocket.client`。
