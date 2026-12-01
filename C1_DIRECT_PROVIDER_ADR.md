# ADR — C1 Native Direct Provider（iOS / iPad）

## Status
**OWNER_APPROVAL_PENDING**（草案，未經 Owner 明確裁決；不得視為已批准實作）
日期 2026-12-01 · 上一版：2026-11-30 DRAFT · 本輪僅整理 ADR 與接續工作單，不執行 iOS 產品開發。

## Context
OpenPocket 現有三種執行模式：Android Standalone（原版 OpenCode 2.4.2 本機 Runtime）、Direct Provider（本 ADR）、Connected Remote（選配私人遠端）。Owner 的 Mobile First 方向要求 iPhone/iPad **不依賴家中電腦**也能獨立進行合法 Cloud Provider 對話與日常文字工作。Android 的 PRoot/OpenCode 路徑不承諾原樣移植到 iOS：iOS 無 PRoot 等值機制、背景執行與 App Store 政策不同。Direct Provider 是**獨立模式**，不是替代 Android Standalone 或 Connected 的預設路徑。

使用者價值：no-home-server 的獨立聊天與文字工作。必須清楚區分：**Connected / Cloud Provider 仍需網路**，與「完全離線 AI 推論」無關；本 ADR 不承諾 on-device inference。

## Decision（提案，待裁決）
若 Owner 明確批准，C1 MVP 採 native iOS 直接呼叫**合法 Cloud Provider API**：SwiftUI 介面 + URLSession 網路 + Keychain 憑證 + 本機 transcript storage + 輕量 Context Harness。共用 OpenPocket 的**概念契約**（Task / Request / Turn / Admission / Outcome / Workspace / Permission），但**不共用 Go journal 檔案格式**：native 端另定本地持久化格式，保留 export/import  interoperable 的文字格式而不假裝二進位相容。Connected Remote 保留為選配。

## Alternatives Considered
- **移植 Android PRoot/OpenCode 到 iOS**：被拒。iOS 無 PRoot/TRace 機制、JIT/背景/簽章限制，且第三方 runtime 信任未裁決。
- **只做 Connected Remote client**：被拒。違反 no-home-server 獨立使用價值。
- **Js/WebView 包雲端 provider**：被拒。会把 credential 暴露在 JS 層，且與既有工作台安全模型衝突。

## First-version Non-Goals
- 不承諾 on-device / offline inference。
- 不建第二套 Agent engine、不重做 Android Runtime、不引入 MCP/plugins/automations。
- 不植入 Android 的 Go journal 格式；不做 file:// 任意讀取或廣域儲存權限。
- 不牆裂 Connected Remote；不在本 ADR 階段做 Android/iOS 視覺重構。
- 不使用 DSH 工程 API Key 做測試；不隱性切換付費模型。

## Provider API 契約（需逐 provider 釘選才能實作）
1. 每個 provider 明確記錄：provider ID、model ID、endpoint、合法性/條款、定價與配額來源、憑證取得方式（BYOK 或官方登入）、可查的 usage/cost 回執。
2. 請求/回應正規化到概念契約；admission ≠ completion，需保存 provider request ID 與本機 request ID 對應。
3. 未知價格或無法查證成本 → 停止路由；不得用 metadata 預設 0 宣稱免費；no hidden paid fallback。

## Credential Storage
- 只用 Keychain（kSecAttrAccessibleWhenUnlockedThisDeviceOnly 或等價），不進 UserDefaults/檔案/URL/JS/日誌。
- 支援使用者自行輸入/刪除/輪替；不硬編碼；App 啟動與工作要求明確使用者解鎖。

## Context Injection
- 輕量 budget（依 model context window 與使用者設定）；selected files 走 SAF/檔案選擇，明確大小/類型上限；不自動注入敏感目錄。
- 注入內容與 transcript 分離保存，export/import 時可選擇是否包含。

## Local History
- 本機 transcript（訊息、角色、時間、provider/model、request id、outcome、usage/cost 若有）；atomically persisted，避免 partially written record。
- Session lifecycle：create → send → stream/poll completion → stop → restart → 讀回原 session；未知結果不自動重送。

## Export / Import
- 純文字/JSON 可讀格式，含 conversation、session id、provider/model 參考（不含憑證）；import 時驗證 schema 與 path boundary。

## SwiftUI Navigation
- 單一 NavigationStack：會話列表 → 對話 → 設定/Provider/憑證 → 檔案/分享入口。Material 1 暖白/苔綠、深色模式、system-ui；不用 Liquid Glass/遠端字型/大型框架。

## Build / Signing Gate
- XcodeGen 或固定 Xcode project；simulator build/test 通過後才談 device。
- Signing/team/distribution 需 Owner 明確授權；無授權只交付 source + simulator receipt，標 C2 BLOCKED。
- 每次 gate 記錄 Xcode 版本、commit SHA、ipa/app SHA256、test 分母、簽章身分（若授權）。

## Consequences
- 若批准：需新增 iOS native 模組與 provider adapter，属新執行模式，需獨立 Gate C 與隱私/成本稽核。
- 若未批准：iOS 維持 Connected only，與 Air standalone preview 互不影響。

## Re-evaluation Trigger
Owner 明確 Direct Provider 授權（含 permitted provider/model、cost cap、credential 來源）後升級為正式 ADR 並另立 C1 實作 Gate。B0 真機、canonical continuity 文件取得可加速但**不取代**此授權。
