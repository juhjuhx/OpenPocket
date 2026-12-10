# Current resume precedence (2026-12-10)
Read [RESUME.md](RESUME.md) first and resolve actual remote/local identity. Its current queue and latest independent review supersede historical phase descriptions below. Old R33.8 goal receipts cannot reopen a completed checkpoint or downgrade source/artifacts. Current Android hotfix only; R34 separate, iOS Connected-only in this scope. Use [repository guide](docs/REPOSITORY_GUIDE.md) for actual paths and [current contract](docs/engineering/CONTRACT.md). Historical root SHA256SUMS is not a current release manifest. Preserve local unique work and test evidence.

---

# OpenPocket R2｜唯一工程執行規格

## 0. 交接入口
狀態：HANDOFF_READY / PRODUCT_RELEASE_BLOCKED。此 repo 已初始化；不可重新 init、覆寫歷史、搬回 R1 或重做設計。先讀 README.md、TODO.md、docs/ARCHITECTURE.md、docs/DESIGN.md、docs/REVIEW.md、docs/RESEARCH.md、docs/evidence/VERIFY.txt。核對 SHA256SUMS、git status、git log、git fsck。執行代理填寫角色（單一 Builder / 獨立 Reviewer）、OS/工具鏈、目標產物、目前 Gate、輸入證據、允許動作與已知限制。可輸出判斷摘要、證據和決策理由，不要求揭露私人推理。

## 1. 產品目標及禁止漂移
OpenPocket 是任務優先、極簡、跨平台的 OpenCode 外殼。保留 HTML/CSS/原生 JS、Go stdlib、原版 OpenCode Runtime、Material Design 1.0（暖白／苔綠）及既有配色，Context Harness 維持輕量。普通用戶看到工作/任務/工作區/工具/設定、目標/進度/產物；模型隱藏於正常 UI，診斷可查真實 provider/model/成本/限制。正式保留三種執行模式：① **Android Standalone** — 原版 OpenCode 本機 Runtime（B0 真機驗證為前置）；② **Direct Provider (C1)** — 已退役 per R30-09/R30-10，原始碼封存為歷史證據，不再作為產品入口；③ **Connected Remote** — 選配私人遠端工作台。本機執行、遠端推論、不依賴 home server 與完全離線必須明確區分，不得混淆；不得宣稱完全離線 AI 推論。Provider 必須合法授權，禁止隱性付費 fallback、未知價格路由與自動切換付費模型。桌面為單一 Go bridge 二進位＋內嵌 Web UI；iOS 不再限制為只有 Connected Client。

現況（R03）：Mobile First continuity 是產品方向，Android 優先原版 OpenCode 本機 Runtime；iOS 必須具備獨立聊天與日常工作能力；Connected Remote 為選配，不是唯一形態。Context Harness 維持輕量。Provider 必須合法授權，禁止隱性付費 fallback；Direct Provider 為獨立執行模式，需 ADR 與 Owner 裁決（草案見 `C1_DIRECT_PROVIDER_ADR.md`）。B1 connected client 已實際建置並在 emulator 驗證，但不等於 standalone 完成；Android standalone Runtime（B0）真機／Termux 仍 BLOCKED，不得改寫為通過。保留 Go stdlib、Journal v2、vanilla HTML/CSS/JS 與 Material Design 1。

Owner 原始 continuity 三文件（PRODUCT_AND_DECISIONS.md / STATUS_AND_ROADMAP.md / NEXT_BUILDER.md）與 R03 Reviewer 交付包本機未取得，列為待補，不據此杜撰產品決策；取得後需標明 provenance 與原始 SHA256 再同步。R04 canonical handoff ZIP（`~/Downloads/openpocket-r04-canonical-handoff.zip`）指定路徑亦不存在，未全機掃描。歷史 roadmap / NEXT_BUILDER 不得直接覆蓋最新工程進度，另記 R03 delta（`docs/evidence/R03_DELTA.md`）與 R04 輸入狀態（`docs/evidence/R04_INPUT_STATUS.md`）。

R09：Android Standalone Preview 已整合並在 emulator 驗證（BUILT / INSTALLED / RUNTIME_VERIFIED / BRIDGE_AUTH_VERIFIED / WORKBENCH_VERIFIED / SESSION_PERSISTENCE_VERIFIED），狀態 `ANDROID_STANDALONE_PREVIEW_REVIEW_PENDING`。本輪補上 R08 遺留的本機存取控制缺口：Go Bridge 新增 `POCKET_LOCAL_AUTH=required` 模式，`/pocket*` 全部要求 HTTP Basic（realm `OpenPocket local`），靜態工作台外殼保持公開以便 WebView 先載入再被挑戰；憑證由 App 端 SecureRandom 產生、存 app-private、只經環境變數傳給 Bridge，不進 web/app.js、URL、log 或 git。舊 R07/R08 Bridge ELF（`60267f85…`，無認證）禁止再封裝，R09 Bridge 為 `78e4c4d1…`。正式產品整合在 `mobile/android`（`app.openpocket.client.runtime.OpenPocketRuntime` + 兩種入口的 `MainActivity`），R08 Probe 保留為底層診斷。真機仍 `DEVICE_BLOCKED`；Journal turn-level、LIVE provider、16 KB page 實跑 `NOT_RUN`；第三方二進位發布者信任與再散布授權仍待 Owner 裁決（正式分發阻斷項）。詳見 `docs/evidence/R09_STANDALONE_REPORT.md`、`R09_CHECKPOINTS.json`、`RESUME.md`。

R05/R06/R07：Androc v0.7.5（固定 commit `bd019298…`）為 Android Standalone Runtime 的**隔離研究候選**，PRoot + Alpine musl + 官方 OpenCode 2.4.2；詳見 `ANDROC_REFERENCE_MAP.md`、`ADR_ANDROID_STANDALONE_RUNTIME.md`、`RUNTIME_LOCK.json`、`THIRD_PARTY_NOTICES.md`、`docs/evidence/R06_RUNTIME_DIAGNOSIS.md`、`docs/evidence/HOST_PROBE_REPORT.md`、`BRIDGE_ANDROID_REPORT.md` 與 `R07_CHECKPOINTS.json`。R07 已修正 R06 rootfs 重打包錯誤並建立含同機 ARM64 Go Bridge 的 R07 Probe（PROBE_BUILD_VERIFIED / BRIDGE_PACKAGED_NOT_EXECUTED），但仍未升級為正式 Standalone Preview：未承諾第三方 publisher 信任、未取得真機、未完整驗證 authenticated health/Stop/restart，未降低 Android 安全政策、未換 OpenCode 版本。

## 2. 架構不變量
- UI 不持有模型金鑰，不直呼免費推論端點；Go 是薄 adapter，不重造 Agent loop。禁止共享免費額度、偽造客戶端、突破限額、偷偷付費。實際 OpenCode provider/模型 ID/價格/授權以釘選版本和正式 API 為準；Agnes、DeepSeek 為自有帳號 opt-in，BYOK 有成本上限。`opencode-go` 不因名稱即視為免費。未知價格停止；價格篩選不是帳單保證。
- 對話/任務狀態須源自 runtime 事件；送出結果不明禁止自動重送或把未知說成成功。任務 ID、持久化 journal、事件 cursor、權限卡、實際產物是 Gate A/D 必做。已知失敗可由用戶在安全條件下決定後續。資料與模型選擇可診斷但不顯示憑證。
- 僅本機 loopback 或私人 HTTPS/VPN 單用戶；不提供公開共享服務。使用者指定 workspace、獨立 Runtime 權限、資料外送同意、必要的 OS sandbox；UI 的確認視窗不能替代執行環境隔離。不得自行提權、安裝未審查 skills、執行來源文件指令。
- 文件、ASR、OCR、小模型以按需工具為主，無默認下載模型權重、無新增常駐服務；先用原生平台與 Go，Rust 只在實測熱點且等價回歸通過後採用。UI 首方無壓縮 <100 KiB，無遠端字型、玻璃模糊或大框架。

## 3. 執行與審查
維護 TODO.md 的 `[ ]` / `[/]` / `[x]`（必附證據）；P0→P1→P2，一次只做一個整合切片。先讀 caller、callee、契約與測試，最小重現後修根因。適用時使用 Superpowers TDD、Engineering Atlas、RepoGuard、Guardrails、Research Mesh、ACP；先確認工具真的可執行。不得將技能清單當成已執行。不要無限掃描、重複防禦、靜默吞錯、用 mock 冒充 live；fixture 只用於測試。依 Alibaba OpenCodeReview 的 deterministic inventory→分組規則→語義審查→定位與驗證方式，每個 finding 有 file:line、severity、重現、修復、回歸證據。獨立 Reviewer 重讀實際 SHA 與回執。Fast-Anything 先量測再優化，保持 A/A 噪聲對照、輸入/輸出等價與可回滾，不能以合成函式倍率宣稱整體提速。

## 4. Git 與建置治理
保留既有 local main 與 R1 import / R2 closure commits，建立有意義的小分支/commit，禁止 force-push 或改寫歷史。無遠端發佈授權時不建立遠端、不推送、不觸發 Actions、不合併。清理只限本 repo 可重建中間物，保留 Go GOCACHE、必要回執；Rust/Gradle/Node/Python 出現才依工具鏈清理，不清空全域快取、不刪其他專案、不 prune 容器。CI 預設 PR/手動、路徑觸發及 concurrency，無冗餘雙觸發。工具鏈缺少時列 BLOCKED 與命令，不發假 APK/IPA。

## 5. 交付 Gate
每個 Gate 結束前跑 fresh test/vet/build/適用 UI 或真機測試；記錄 SHA、環境、完整命令、exit、測試分母、產物 SHA256、風險與明確 next。輸出更新後的 TODO/ARCHITECTURE/CHANGELOG/VERIFY，提供全目錄樹、Mermaid 全域資料流/依賴前後/里程碑三圖與 ZIP（無 secrets、cache、dist 重複檔；二進位單獨發行）。須待人工驗收 Gate 包才進下一個里程碑。缺環境可完成其他互不依賴工作，不能標記阻斷 Gate 通過。停止條件：所有必需 Gate 有可重現驗收，產品 RC 凍結；剩餘選配不阻斷發行，不任意擴張。

## R10 状態（2026-12-01）
Android Internal Alpha：產品路徑在 emulator 上完成實際驗收（22 E2E checkpoint + 安全 smoke + UI/生命週期/效能）；狀態 `ANDROID_STANDALONE_PREVIEW_VERIFIED_ON_EMULATOR / INTERNAL_ALPHA_REVIEW_PENDING`。本輪唯一原始碼改動是 androidTest（真實 journal-backed POST，無推論，commit `dbf15e4`），產品 APK 沿用 R09 `1ceec623…59e5`。`PROVIDER_BLOCKED`（無推論授權）、`DEVICE_BLOCKED`（無授權真機）、`CONNECTED_INFRA_BLOCKED`、`16KB_RUNTIME_NOT_RUN`；第三方 publisher 信任與再散布授權需 Owner 裁決 → `RELEASE_READY: NO`。詳見 `docs/evidence/R10_INTERNAL_ALPHA_REPORT.md`、`R10_CHECKPOINTS.json`、`RESUME.md`。

## R11 状態（2026-12-01）
Product Activation：凍結 R09/R10 基線（`605dd77d` / 產品 APK `1ceec623…59e5` 未重編），修正 R10 驗收語義（`503→failed→200 reused` 是失敗路徑 + 冪等，非成功模型 Turn；E2E 用 Java `HttpURLConnection` 非 WebView JS），建立 `R11_ACTIVATION_STATE.json`（真機/推論/付費/發布/iOS 全 BLOCKED）、`PROVIDER_ACTIVATION.md`（以釘選 2.4.2 catalog 為準）、`PRODUCT_CAPABILITY_MATRIX.md`（五分頁實際能力，placeholder 如實標）、`RELEASE_BLOCKERS.md`（`RELEASE_READY: NO`）與 C1 三文件（ADR / MVP acceptance / next builder，`OWNER_APPROVAL_PENDING`）。無產品碼修改、無推論、無真機、無 iOS build。停止於 `PRODUCT_ACTIVATION_READY / EXTERNAL_GATES_BLOCKED`。詳見 `R11_CHECKPOINTS.json`、`RESUME.md`。

## R12 状態（2026-12-01）
Upstream Mobile Interop：官方 OpenCode Android @ pinned SHA `cc38316`（public / license metadata null / 根授權 404）與 iOS repo 404 已核對；source-level V2 契約比對見 `MOBILE_V2_CONTRACT_MATRIX.md`（僅底層 Session/Model API 部分重疊，不可同名即相容）；安全 ADR 見 `ADR-MOBILE-INTEROP.md`（A 直連否決、B 隔離測試可選、C 受限介面建議，皆需 Owner 審核）。官方 `dev-latest` APK commit `0455643d` ≠ pinned SHA、安裝超授權 → `APK_INSTALL_APPROVAL_PENDING`，未 live 互通、未送 prompt、未開 LAN。官方 iOS App 屬 Connected Remote、非 C1（`C1_UPSTREAM_IMPACT.md`）。無產品碼修改、無新 APK、無推論。停止於 `UPSTREAM_CONTRACT_REVIEW_READY / INTEROP_BLOCKED_WITH_EVIDENCE / R12_REVIEW_PENDING`；`DEVICE_BLOCKED`/`PROVIDER_BLOCKED`/`REAL_PERMISSION_GATE_BLOCKED`/`IOS_C1_OWNER_APPROVAL_PENDING`/`RELEASE_READY_NO` 不變。詳見 `R12_CHECKPOINTS.json`、`R12_UPSTREAM_INTEROP_REPORT.md`。

## R13 狀態（2026-12-01）
Owner Approval（m01469）：(1) 批准下載並核驗官方 OpenCode Android dev-latest APK，僅安裝於既有隔離測試 Emulator；(2) 批准使用 OpenCode 2.4.2 隔離 Runtime 進行唯讀同機互通測試，不使用正式工作區或正式憑證；(3) 批准啟動 OpenPocket iOS C1 Direct Provider MVP 原生客戶端開發，以 SwiftUI、URLSession、Keychain 為基線；(4) 不批准任何真實模型推論、付費請求、實體手機安裝、正式服務對外暴露或第三方原始碼重新散布；(5) 不批准 GitHub push、merge、Actions、正式發布或新增自動排程。
- 已下載 `opencode-android-dev-latest.apk`（144,268,902 B，SHA `073b36b8…98a9` 與 release digest 一致，APK v2 簽章驗證通過）。
- 已安裝於隔離 emulator-5554（Android 15 / SDK 35 / arm64-v8a），package `app.openpocket.client`。
- 啟動「在本機執行」：OpenCode 2.4.2 runtime 程序 `libopencode2_bin.so` 上線，監聽 127.0.0.1:4096；port-forward 至 host:44096。
- 唯讀互通驗證：`GET /api/model` 無憑證 → HTTP 401 `UnauthorizedError`；`GET /api/session` 無憑證 → HTTP 401；錯誤密碼 → HTTP 401。與 OpenPocket 的 Basic Auth 契約一致。未使用正式憑證，未送 prompt，未推論。
- 已停止 runtime、移除 port-forward、清理 emulator /data/local/tmp 暫存檔。
- iOS C1 Direct Provider MVP 原始碼（不編譯，無 Xcode）：`mobile/ios/C1DirectProviderApp.swift`、`mobile/ios/C1Client.swift`、`mobile/ios/C1WorkbenchView.swift`；SwiftUI + URLSession + Keychain，僅 127.0.0.1 回送，無推論、無付費、無實體裝置。
- `RUNTIME_LOCK.json` 新增 `r13_official_android_apk` 記錄與 `r13` 互通證據。
- 產品碼無變更（R09 `1ceec623…59e5` 未重編），無新 APK。`DEVICE_BLOCKED` / `PROVIDER_BLOCKED` / `RELEASE_READY_NO` 不變。
- 停止於 `R13_INTEROP_VERIFIED_ON_ISOLATED_EMULATOR / OWNER_APPROVAL_PENDING_FOR_C1_BUILD`。詳見 `RUNTIME_LOCK.json`（`r13_official_android_apk` 段）、`mobile/README.md`（iOS C1 段）。

## R14 狀態（2026-12-02）
Official Android Interop Closure & iOS C1 Source Convergence（DSH / hy4flash-free，HEAD `d87ae234…`，產品 APK `1ceec623…59e5` 未重編）。
- **R13 裁決修正**：R13 誤記官方 App package 為 `app.openpocket.client`（OpenPocket 自有）；官方 APK 實際為 `ai.opencode.mobilecode.debug`（versionName `0.1.0-cc38316`，versionCode 363）。R13 的 401/401 不可判定官方客戶端連線成功 → `OFFICIAL_CLIENT_INTEROP_NOT_YET_VERIFIED` 修正為本輪重新驗證。
- **官方 App 真正唯讀互通（隔離 emulator-5554）**：APK `073b36b8…98a9` / 144,268,902 B / apksigner v2 通過 / cert `0b39d48b…1f9`；官方 App 手動輸入 `http://127.0.0.1:4096` + `opencode` + probe 暫態密碼 → 載入已驗證工作台（screenshot 為證）；HTTP 層 401/401/200；建立隔離 session `ses_dcf4045c…`（cost=0、無 prompt），官方 App Recents 列表可見 → `OFFICIAL_ANDROID_AUTH_AND_SESSION_LIST_VERIFIED`。官方 logcat 顯示 `/api/event`、`/api/agent`、`/api/experimental/job` 在 OpenCode 2.4.2 上 `Empty reply` / `Stream failed: timedOut` → `API_VERSION_MISMATCH`，官方完整 Runtime contract 互通 `BLOCKED`，非 OpenPocket 產品缺陷。已 force-stop 官方與 probe、移除 forward、4096 無 listener，無推論/無付費/無 LAN。
- **iOS C1 源碼收斂**：`IOS_TOOLCHAIN_BLOCKED`（無 Xcode/xcodebuild/iPhoneOS SDK/simctl；僅 Swift 6.1.2 CLI）→ 無 simulator build。單一 `@main`（`OpenPocketApp.swift` + `RootView` 模式選擇）；`C1DirectProviderApp.swift` 改為 `C1DirectProviderEntry`（非 @main）；合併重複 `C1Error`/`C1Session` 至 `C1Models.swift`；新增 `C1ProviderAPI.swift`（真實 `{data:...}` envelope、typed errors、憑證注入不落地）、`C1ContextHarness.swift`（有界 12k、oldest-first、當前 prompt 只注入一次）、`C1Persistence.swift`（atomic、uncertain turn 重啟標 unknownOutcome 不自動重送、export 無憑證）；`C1Client.swift` 改薄 adapter、Keychain `WhenUnlockedThisDeviceOnly`；`project.yml`/`build.sh` 收斂並明確阻斷。XCTest CLI 不可用 → 5 個 Foundation-only 檔以 `swiftc` 編成 headless assertion runner，`RESULT passed=16 failed=0`（資料契約/context bound/persistence/no-auto-resend/export 無憑證）。此為核心邏輯驗證，非 simulator build。
- **回歸**：`go test -count=1 ./...` ok、`go vet ./...` 乾淨、`go build -trimpath` ok、`node --check web/app.js` exit 0；Go bridge 無修改。
- 停止於 `R14_REVIEW_PENDING`（`OFFICIAL_ANDROID_READ_ONLY_INTEROP: PARTIAL_VERIFIED_ON_ISOLATED_EMULATOR` / `IOS_C1_SOURCE: CONVERGED_HEADLESS_TESTED_NOT_SIMULATOR_BUILT`）；`PROVIDER_BLOCKED`/`DEVICE_BLOCKED`/`RELEASE_READY_NO`/第三方信任與再散布授權不變。詳見 `R14_CHECKPOINTS.json`、`docs/evidence/R14_INTEROP_AND_IOS_REPORT.md`、`RESUME.md`。


## R15 狀態（2026-12-02）
Direct Provider Product Closure（DSH / hy4flash-free，起始 HEAD `178556ee`，產品 APK `1ceec623…59e5` 未重編，Go bridge 無修改）。
- **Owner 裁決（m02124）**：iOS C1 架構已批准（OWNER_APPROVED），明確不安裝 Xcode（IOS_TOOLCHAIN_BLOCKED），真實模型推論未授權（PROVIDER_BLOCKED）。官方 Android 互通研究凍結，不再重跑。
- **四項 Reviewer 缺陷 RED→GREEN**：(1) `enum Keychain` stored property → `C1Keychain.swift` final class + typed OSStatus + SecItemCopyMatching→Add/Update，保留 WhenUnlockedThisDeviceOnly；(2) 2000 字歷史/500 預算 → 單一 canonical serializedPayload（Swift Character count）+ oldest-first 截斷；(3) 1000 字 prompt/500 預算 → typed `.contextBudgetExceeded`，不靜默刪使用者文字；(4) 損壞 index → typed load/save 錯誤、序列化寫入、不覆寫。RED `passed=1 failed=4`，GREEN `RESULT passed=37 failed=0`。詳見 `R15_IOS_REVIEW_FIXES.md`、`evidence/r15-red-baseline.log`、`evidence/r15-green-core-final.log`。
- **C1 架構收斂**：單一 `@main`（`OpenPocketApp.swift`）、Connected Remote 保留選配；Runtime 專用 `/api/model`、`/api/session` envelopes 移出 Direct Provider 執行路徑（僅離線 wire contract 測試）；新增 HTTPS-only OpenAI-compatible `C1ProviderAdapter.swift`（Bearer + SSE + C1OriginGuard 擋跨 origin redirect + typed 401/403/429/5xx，無重試/付費 fallback）；`C1Client.swift` @MainActor + authorizeLive/costVerified 開關 + unknownOutcome 不重送 + 真 cancel；`C1WorkbenchView.swift` 本機 conversation 工作台（暖白 #F8F7F2 / 苔綠 #365D48 / 深色 #B6D8B9，VoiceOver + Dynamic Type，無假回覆）。
- **官方互通裁決修正**：`OFFICIAL_INTEROP_PARTIAL` + `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED`（Empty reply 不足以單獨確定 API_VERSION_MISMATCH）；已遮蔽 R14 screenshot/logcat/UI hierarchy 複製至 `evidence/`；不重跑 Android lab、不升級 OpenCode、不開 V2 Gateway。
- **工具鏈與回歸**：IOS_TOOLCHAIN_BLOCKED（macOS 15.8.1 / CommandLineTools / 無 xcodebuild/xcodegen/simctl）；headless 37/37；`go test -count=1 ./...` ok、`go vet ./...` 乾淨、`go build -trimpath` ok、`node --check web/app.js` exit 0；新增 `tests/XCTestCases.swift`（未來 Xcode unit test target）與 `tests/run-headless.sh`。
- **未變更 Gate**：PROVIDER_BLOCKED / DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / RELEASE_READY_NO；無 LIVE_PROVIDER_VERIFIED。停止於 `R15_REVIEW_PENDING`。詳見 `R15_CHECKPOINTS.json`、`R15_PRODUCT_ACCEPTANCE.md`、`docs/evidence/R15_DIRECT_PROVIDER_REPORT.md`、`C1_DIRECT_PROVIDER_ADR.md`（OWNER_APPROVED）。

## R16 狀態（2026-12-02，活動中，DSH Builder，起始 HEAD `4744df2d…`）
Headless Live Product Closure（Owner m02450：不安裝 Xcode/Simulator；真實模型推論必須實際執行；預算 USD 0.00；只允許合法零費用模型；最多一次純文字請求；無自動重試/轉付費/挪用秘密）。
- **P0-B SSE transport**：`mobile/ios/C1ProviderAdapter.swift` 正確 SSE frame 邊界（以空行分隔事件，不串接）、CRLF/LF 雙支援、UTF-8 跨 chunk 重組、usage-only chunk、合法終止需非空文字+[DONE]、不完整串流不得 completed、取消真結束、frame/size/token 預算（max_output_tokens=128）。`C1OriginGuard.makeGuardedSession(baseURL:)`，禁止 `URLSession.shared` 於正式送出路徑。
- **P0-C Origin & credentials**：`C1ProviderConfiguration.priceEvidenceTimestamp`、`inputBudgetCharacters`、`maxOutputTokens`、`costCeilingUSD`、`priceProofComplete`、`admissionEligible`；新增 `C1AdmissionReceipt`（一次性 admission，persist 前寫入）；OriginGuard 拒絕跨 origin redirect/HTTPS 降級/userinfo、正規化預設 port、不將 Authorization 傳不同 host/port/scheme；刪除 tautological tests，改為真 OriginGuard 測試。
- **P0-D Admission & request limit**：單一 in-flight Turn、`activeRequestID` 歸屬守衛；pending Turn 先持久化再同步記憶體；max_tokens 128；不支援上限則停止；總費用 USD 0.00；admission gate 在請求前（authorizeLive+costVerified+priceProofComplete+single in-flight+requestLimit）。
- **P0-E Conversation Controller**：@MainActor 單一 in-flight Task；`send()` 需 authorizeLive+costVerified+Keychain 憑證；unknownOutcome 不重送；cancel() 真正 cancel Task；移除 `try? createSession` 靜默吞錯；無 swallowed error/retry/假成功。
- **P0-F Persistence**：舊資料更新失敗保留；新資料寫入中斷；索引與 conversation 一致（record 先寫再 index）；未知 Turn 不重送；重啟讀回；刪除失敗明確；export 無 credential；reconcile 幂等；corrupt index 不覆寫且 save 拒報成功；損壞 conversation 可辨識。
- **P1-A Headless walking skeleton**：`swiftc` 編譯成功（macOS Swift 6.1.2 CLI），`tests/main.swift` 55 項斷言 `RESULT passed=55 failed=0`（`evidence/r16-headless-final.log`）；`tests/run-headless.sh` 可執行；`IOS_BUILD_DEFERRED_BY_OWNER`（無 Xcode）。
- **P1-B Legal provider preflight**：無 `OPENROUTER_API_KEY`、無 OpenPocket app support 目錄、無任何憑證檔 → `PRODUCT_CREDENTIAL_MISSING`；不掃描其他 Agent 憑證；不挪用 DSH/OpenCode/私人金鑰；不新帳戶/付費。
- **P1-C Real C1 Turn**：`PRODUCT_CREDENTIAL_MISSING`，不可執行，不得轉付費、不得挪用金鑰、不得新帳戶。
- **P1-D Android real Turn**：同樣 `PRODUCT_CREDENTIAL_MISSING`；R09 APK `1ceec623…59e5` 凍結，不重編、不安裝實體手機、不使用官方第三方 App。
- **P1-E SwiftUI settings & send wiring**：ProviderSettingsView（Endpoint/Model ID/API Key/Cost policy，金鑰 Keychain，空 profile 顯示未配置，Send 用正式 admission）；暖白/苔綠/深色；Loading/Empty/Success/Error/Cancelled/Unknown outcome；source-level wiring，無 Xcode 標 `IOS_BUILD_DEFERRED_BY_OWNER`。
- **P2 回歸**：`go test -count=1 ./...` ok 7.509s；`go vet ./...` 0；`go build -trimpath` 0；`node --check web/app.js` 0；headless 55/55。Go bridge、Android APK 無變更。
- **未變更 Gate**：PROVIDER_BLOCKED / DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / RELEASE_READY_NO / IOS_BUILD_DEFERRED_BY_OWNER；`LIVE_PROVIDER_VERIFIED` 不可宣稱（無合法零費用端點與憑證）。停止於 `R16_REVIEW_PENDING`。詳見 `R16_CHECKPOINTS.json`、`R16_PRODUCT_ACCEPTANCE.md`、`docs/evidence/R16_HEADLESS_LIVE_REPORT.md`。

## R30 OpenPocket Lite（2026-12-03，活動中，DSH Builder，HEAD `9d15957…`）
**Canonical product spec hierarchy（依序最高產品規格）：** Owner 最新指示 → `OWNER_INTENT.md` → `PRODUCT_PLAN.md` → `ARCHITECTURE.md` → `CONTRACT.md` → `DECISIONS.md` → `ROADMAP.md`。

- **OpenPocket Lite**: 極薄 Android/iOS 個人 AI 服務工作台。OpenCode 為主要 Runtime。模型、Agent Loop、Context Compression、Tool Execution 優先交由上游負責。C1 Direct Provider 已從活動建置完全移除 per R31-07（commit `9d15957`，14 C1/CLI/test/source files git rm；project.yml OpenPocket 目標僅 `OpenPocketApp.swift`），原始碼封存為歷史證據，不再作為產品入口。
- **平台與模式**：Android Standalone（凍結 R09 APK `1ceec623…59e5`，已 emulator 驗證）、Connected Remote（選配私人遠端工作台），Direct Provider 已退役。iOS 僅 Connected Remote 路徑（SFSafariViewController），IOS_BUILD_DEFERRED_BY_OWNER（無 Xcode）。
- **唯一 Builder**：DSH，OpenCode 不參與本輪工程 Builder。ChatGPT 獨立審查，不允許 Builder 自行批准發行。
- **十條 guardrails**：UI 不持模型金鑰；不直呼免費推論端點；Go 為薄 adapter，不重造 Agent loop；禁止共享免費額度/偽造客戶端/突破限額/偷偷付費；實際 provider/模型 ID/價格/授權以釘選版本與正式 API 為準；未知價格停止；任務 ID/持久化 journal/事件 cursor/權限卡/實際產物為 Gate A/D 必做；僅本機 loopback 或私人 HTTPS/VPN 單用戶，不提供公開共享服務；文件/ASR/OCR/小模型以按需工具為主，無默認下載權重、無新增常駐服務；UI 首方無壓縮 <100 KiB，無遠端字型、玻璃模糊或大框架。
- **Git 與建置治理**：保留既有 local main 與 R1 import / R2 closure commits，禁止 force-push/改寫歷史；無遠端發佈授權時不建立遠端、不推送、不觸發 Actions、不合併；不發假 APK/IPA。
- **交付 Gate**：每個 Gate 結束前跑 fresh test/vet/build；記錄 SHA、環境、完整命令、exit、測試分母、產物 SHA256、風險與明確 next；輸出 ZIP（無 secrets、cache、dist 重複檔；二進位單獨發行）；須待獨立驗收 Gate 包才進下一個里程碑。
- **回歸（latest）**：`go test -count=1 ./...` ok 3.103s；`go vet ./...` 0；`go build -trimpath` 0；`node --check web/app.js` 0；Swift headless 103/103（stale R23 count，未重跑）。
- **外部阻斷（不自行解鎖）**：`PROVIDER_BLOCKED`（無合法零費用端點與憑證；Lite provider 路徑待定義）、`DEVICE_BLOCKED`（無授權真機）、`IOS_BUILD_DEFERRED_BY_OWNER`（無 Xcode/simulator）。`MODEL_BUDGET_INCOMPATIBLE` 已標 `LEGACY_NOT_APPLICABLE`（C1 與 `liquid/lfm-3-1.7b:free` 單次測試已移除，僅歷史證據保留）。`RELEASE_READY=NO`。
- **當前狀態**：`R31_REVIEW_PENDING`（R30 輔助完結） / `INDEPENDENT_REVIEW_PENDING`。文件結構：`docs/product/`、`docs/architecture/`、`docs/engineering/`、`docs/security/`、`docs/review/r29/`、`docs/history/`、`docs/review/r30/`。交付產物：`dist/lite-r30/`（SHA-bound，`source.zip` `lite.bundle` `lite-review-delivery.zip` `RELEASE.txt` `SHA256SUMS`；已同步至 HEAD `9d15957`）、`dist/r19–r23/`（R29 歷史，SHA-bound，未推送至 GitHub 除 R29 main `dec5810`），`docs/evidence/` 遮蔽證據。
- **下一輪最小工作**：R31-08 REMOVE_WRONG_INSTRUCTIONS（AGENTS.md/RESUME.md C1 SUPERSEDED 標記，進行中）→ R31-09 LEGACY_ZERO_ACTIVE_GATE → R31-10 CANONICAL_CONTRACT → R31-11 OpenCode API trace → R31-12 real capability router → R31-13 lite home UI → R31-14 four-state/outcome → R31-15 attachment closure → R31-16 Android runtime product → R31-17 iOS product contract → R31-18 core regression → R31-36 final state。

## R31 OpenPocket Lite Legacy Purge（2026-12-03，DSH Builder，HEAD `9d15957…`）
- **R31-01 RESTORE_STATE**：HEAD `6e9d9bf`（feat/openpocket-lite-r30）驗證完成；fsck 乾淨；唯一 untracked 為 `OpenPocket-R29-Final-Report-2026-12-03.zip`（交付證據）。
- **R31-02 VERIFY_R30_DELIVERY**：dist/lite-r30/ 於 HEAD `9d15957` 重建並 SHA 驗證通過（`source.zip` `56f2f5d6`、`lite.bundle` `1a765a1a`、`lite-review-delivery.zip` `f471d768`、`SHA256SUMS` 全 OK）。
- **R31-03 R30_TASK_RECONCILIATION**：39 項 R30 任務全部標記 VERIFIED（`R30_RECONCILIATION.json`），無重跑。
- **R31-04 DIFF_AND_ACTIVE_GRAPH**：R29 main `dec5810` → R30 HEAD `6e9d9bf`，39 個檔案變更，+364/−446；發現 9 個 C1 檔案仍在 project.yml 活動來源中。
- **R31-05 LEGACY_MANIFEST**：`LEGACY_PURGE_MANIFEST.json` 待建立。
- **R31-07 REMOVE_LEGACY_ACTIVE_PATH**：已完成（commit `9d15957`）。project.yml OpenPocket 目標來源縮減為 `OpenPocketApp.swift` 唯一；OpenPocketTests 目標已移除；14 個 C1/CLI/test/source 檔案 git rm；C1 active build target = 0。
- **R31-08 REMOVE_WRONG_INSTRUCTIONS**：進行中。README/STATE/CONTRACT/DECISIONS/PRODUCT_LITE/TODO 已標記 C1 SUPERSEDED；AGENTS.md/RESUME.md 待補。
