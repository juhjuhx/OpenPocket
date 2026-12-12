# C1_UPSTREAM_IMPACT.md — 官方 iOS App 發布對 C1 的影響分析（R12）

> 日期 2026-12-01；Builder DSH。**不覆寫** `C1_DIRECT_PROVIDER_ADR.md` / `C1_MVP_ACCEPTANCE.md` / `C1_NEXT_BUILDER.md` 的既有產品需求；本檔為補充分析。

## 官方 App 事實（只讀公開端點）
- App Store：`https://apps.apple.com/tw/app/opencode/id6788226734`（依工作單提供）。
- `anomalyco/opencode-ios` repo API 查詢 **HTTP 404** → 無公開/可讀原始碼；不得試圖逆向取得。
- 官方 iOS App 的分類：**Connected Remote**（連到 computer 上的 OpenCode Server），**不是**本地 iOS OpenCode Engine，**不是** OpenPocket C1。
- 官方 Android repo 的 README / AGENTS.md 表明 iOS 是 Android 的 spec 且 parity 逐檔追蹤，但僅是公開文件觀察，不構成 C1 原始碼重用授權（見 `UPSTREAM_LICENSE_STATUS.md`）。

## 對 C1 的實際影響
1. **不解除 C1 Owner 批准需求**：官方 App 的 Connected 性質反而證明「遠端連線」與 C1「不需家中電腦」是不同價值；不能把官方 App 當成已完成 C1。
2. **可縮減自建 Connected 複雜 UI 範圍**（僅在分析層面）：官方 Connected client 已在大眾通路存在，C1 的差異化應集中在 Direct Provider、no-home-server、個人化 transcript/context。Connected Remote 在 OpenPocket 仍保留為選配，不因官方 App 而刪除或降級。
3. **不降低相容目標**：官方 App 的行為不構成降低 OpenPocket 系統相容（Material 1 / system-ui / VoiceOver / 原 SwiftUI NavigationStack 目標）的理由。
4. **不新增本地 iOS engine 主張**：iOS 無 PRoot 機制；C1 仍為合法 Cloud Provider + native 介面，不宣稱 on-device inference。
5. ** Provider / cost 契約不變**：逐 provider 釘 pin、unknown price 停止、BYOK、cost cap、不隱性切換付費；官方 App 的定價/條款不自動套用。

## 與上游 Android 的界線
- 官方 Android 原始碼 @ `cc38316` 無根授權 → 不可直接移植 Kotlin 模組/資產/品牌到 OpenPocket，亦不可據此 implement C1 native UI。
- 本輪無 iOS build、無 certificate 操作、無 Xcode 使用、無 iOS repo 原始碼取得 → `OWNER_APPROVAL_PENDING / NOT_STARTED` 維持。

## 下一階段里程碑（待 Owner 批准才啟動）
- C1-G0：Owner 明確批准（permitted provider/model + cost cap + credential source） → ADR 轉 Accepted。
- C1-G1：SwiftUI/URLSession/Keychain 最小 adapter + 單一純文字 Turn（simulator）。
- C1-G2：本機 transcript + Stop/Restart + export/import + 基本可達性。
- C1-G3：independent reviewer 對帳 → `C1_REVIEW_PENDING`（真機/上架另需授權）。

**狀態不變：`IOS_C1_OWNER_APPROVAL_PENDING` / `C1_DEVICE_BLOCKED`（未測試）。**
