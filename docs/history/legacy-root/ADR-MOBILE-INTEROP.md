# ADR-MOBILE-INTEROP — 官方 OpenCode Mobile 與 OpenPocket 互通邊界

## Status
PROPOSED — 需 PMO / Owner 審核；尚未Accepted。

## Date
2026-12-01

## Context
官方於 2026-11-28 發布 iOS App，Android 亦已在 Google Play 發布並有公開原始碼（`anomalyco/opencode-android` @ `cc38316`）。OpenPocket V2 在 Android 同機以 WebView → Go Bridge(:8787) → OpenCode 2.4.2(:4096) 提供 Standalone，並有 Journal v2、零價格政策、Permission 狀態機。

若讓官方 App 直接連到 OpenPocket 的正式 Runtime，將繞過 Go Bridge 的政策執行點（`router.eligible()` 零價格限制、Journal request admission、任務狀態機、Permission 卡），且可能把正式 Runtime 密碼暴露給第三方 App。官方 Android repo 無根授權（見 `UPSTREAM_LICENSE_STATUS.md`），Core MIT 不涵蓋 App。本 ADR 比較三種路徑。

## Decision（目前裁決）
**不授權「路徑 A」；本輪僅做 source-level contract analysis 與官方二進位測試準備。**
首選可維護路線為「路徑 C：經既有政策邊界的受限介面」，但須先定義明確契約並經 ADR 審核才實作。路徑 B 為短期隔離測試方案，可選但不與正式服務共用憑證/工作區。

## Alternatives Considered

### A. 官方 App 直接使用 OpenPocket 正式 Runtime —— 否決
- 優點：零 frontend 開發；可直接重用官方 native UI。
- 缺點/否決條件：
  1. 繞過 Go Bridge 全部政策執行（零價格、Journal、Permission、任務狀態）；
  2. 須把正式 Runtime 密碼交給第三方 App，違反「不用正式憑證於官方客戶端」；
  3. 官方 App 使用 `/api/event` SSE、pairing、Permission/Form，OpenPocket 未暴露相同契約（`MOBILE_V2_CONTRACT_MATRIX.md`）；
  4. 官方 pairing 明確拒純 loopback（`AppFeaturePairing.kt` line ~79），手動輸入仍須逐項驗證；
  5. 第三方 App 的 Material 3 Expressive / SDK 37 與 OpenPocket Material 1 / minSdk 26 衝突。
- 結論：**NO-GO**，除非上述五項全數有可接受且 Owner 批准的緩解，仍須另開新 ADR。

### B. 隔離測試 Runtime（獨立工作區 + 獨立低權限憑證）—— 可選，僅測試
- 同一 emulator 上另起 2.4.2 測試 Runtime，獨立 workspace、獨立生成的密碼、無真實 Provider credential、無私人檔案、無既有 Session、禁止 prompt/tool/automation、bind 127.0.0.1、不對外。
- 官方 App 以「Enter a Server Manually」手動輸入 loopback URL + 獨立憑證（避開 pairing loopback 拒絕）。
- 風險：官方 client 若拒 HTTP/loopback/版本，须保存畫面/logcat/HTTP response，只做一次有明確假設的定向驗證；不修改 APK、不繞 TLS/Auth、不為成功開 LAN。
- 限制：即使連線成功也只標 `INTEROP_READ_ONLY_VERIFIED`（read-only connectivity），**不代表**完整 Agent workflow 或政策等價。

### C. 經既有政策邊界的受限介面 —— 建議路線（待契約）
- 保留 WebView → Go Bridge → OpenCode 的 single policy choke point；只暴露官方 App 真正需要的少量 read-only endpoints（如 `/api/info`、session metadata），經 Go Bridge 的 loopback + Origin + local-auth + Journal 政策過濾。
- 需定義：endpoint allowlist、request schema、auth realm 隔離、不可執行的副作用清單、Rate limit、Journal 記帳。契約先定（api-and-interface-design：contract first、boundary validation、Hyrum's Law），再最小實作，不預先建立巨大 V2 compatibility gateway。
- 成本：中等；好處：政策不漂移、可審核、可回滾、不需官方原始碼、不需提升 minSdk。

## Consequences
- 本輪不導入官方 Kotlin 原始碼、不提升 minSdk、不改免費/授權策略、不重建 APK。
- 若路徑 C 未來Accepted，须有獨立 contract test 與 policy regression；不得以「官方 App 可連」替代政策驗證。
- 現有 gate（DEVICE_BLOCKED / PROVIDER_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / IOS_C1_OWNER_APPROVAL_PENDING / RELEASE_READY_NO）不因官方 App 發布而自動解除。

## 目前 P0-E 狀態
隔離測試環境可安全建立，但**安裝官方 APK 超出既有授權**（`dev-latest` APK commit `0455643d` ≠ pinned research SHA `cc38316`）→ `APK_INSTALL_APPROVAL_PENDING`。本輪未安裝、未 live 互通、未送 prompt、未呼叫模型。
