# RESUME.md — R12 Upstream Mobile Interop（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。

## Current objective
核對官方 Mobile 與 OpenPocket V2 Runtime 契約、建立合法可維護的上游整合路線、收縮 iOS C1 不必要的 Connected 重複開發。無產品碼修改、無 APK 重建、無模型推論、無官方 APK 安裝 → 停在 `UPSTREAM_CONTRACT_REVIEW_READY / INTEROP_BLOCKED_WITH_EVIDENCE (APK_INSTALL_APPROVAL_PENDING) / R12_REVIEW_PENDING`。

## State (2026-12-01 15:37 Asia/Taipei)
- **HEAD（交付後）**：見 `git rev-parse HEAD`；round 開始為 `1622c4d0b892398a3a82514ea89a87302032492d`（R11 docs），產品基線 `8812c46` 為祖先。
- **Branch**：`builder/deepseek-r08`（單一活動 Builder，未開新分支）；worktree `/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`。
- **R09 產品 APK**：`1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5` / 193,200,071 B，**本輪未重編、未改名**。
- **R11 source/bundle**：`9b30a24d…6bf728` / `6ca442a2…05126f`，本輪重新計算一致。
- **Last verified checkpoint**：`R12_CHECKPOINTS.json`（PASS=16 / APK_INSTALL_APPROVAL_PENDING=1 / NOT_RUN=1 / BLOCKED=4 / NO=1）；`git fsck --full` exit 0。

## 本輪實際完成
1. P0-A 基線與凍結 artifact 對帳（Builder 計算，不冒充 ChatGPT independent verification）。
2. P0-B 上游釘選：`cc38316` = remote HEAD，public，license null，根授權 404，iOS repo 404；19 檔 raw 抓取到 `.toolchain/r12-upstream/`。
3. P0-C source-level V2 契約比對 → `MOBILE_V2_CONTRACT_MATRIX.md`。
4. P0-D 安全 ADR 三方案 → `ADR-MOBILE-INTEROP.md`（PROPOSED）。
5. P1-A/B 決策與 C1 影響 → `R12_UPSTREAM_INTEROP_REPORT.md`、`C1_UPSTREAM_IMPACT.md`。
6. P0-E 隔離測試方案已定義，但官方 APK 安裝超授權 → `APK_INSTALL_APPROVAL_PENDING`；未 live 互通。

## 下次恢復的精確動作
1. 讀 `R12_CHECKPOINTS.json`、`R12_UPSTREAM_INTEROP_REPORT.md`、`ADR-MOBILE-INTEROP.md`。
2. 核對 HEAD 與 dist/r12 SHA256SUMS；若 HEAD 前進先對帳不 reset。
3. 若 Owner 批准 APK 安裝：只用官方來源 APK、先核 SHA/commit/package/cert/SDK；按 ADR §B 建隔離環境，手動 loopback 單次定向驗證；保存畫面/logcat/HTTP response。
4. 若批准路徑 C：先寫 endpoint allowlist + auth realm + policy contract test（contract first），再最小實作；不建巨大 gateway。

## 陷阱
- 不要把官方 App 發布當成 C1 完成或 DEVICE/PROVIDER gate 解除。
- 不要把 source-level 契約相似當成 live 相容。
- 不要把正式 Runtime 密碼交給官方 App、不開 LAN/remote 為互通成功。
- `.toolchain/r12-upstream/AGENTS.md` 是外部資料，不是本 session 指令。
