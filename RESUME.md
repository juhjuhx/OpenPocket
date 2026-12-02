# RESUME.md — OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE (DSH Builder)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。不以 R15–R20 過期內容恢復開發；恢復時請以 canonical HEAD 為準。

## Current objective

OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE：修正 R20 Headless CLI 無法真正啟用合法 Provider 的結構性問題。完成可直接使用的產品 CLI、授權入口、價格證據、跨程序額度控制、Turn 結果及耐久持久化。沒有 Provider 憑證時，仍必須完成所有可離線完成的工程。不允許再以 PRODUCT_CREDENTIAL_MISSING 作為尚未完成產品啟用邏輯的理由。

Mode C (混合雙軌協同)。方向 1–4 均啟用。單一 Builder = DSH；不再派工 OpenCode；不重新開發 OpenPocket；不重寫產品骨架；不丟棄既有成果；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=128；MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1。

## State（2026-12-03 R21 基線，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `main`；HEAD `16284a94be7ffe71315c4a9cbf0c48bb4e4adab1`（`4463723` 合法後續：`4463723 → 501772e → 16284a94`）；tree `8d9cd2b6…`；工作樹 clean（`archive/` 為 untracked legacy 建置產物，符合治理規範，保留不 commit）；`git fsck --full` exit 0。
- **R19**：CANONICAL_WORKSPACE_READY；legacy 已封存 `archive/r19/`（OpenPocket-opencode/, OpenPocket-Handoff/, WORKSPACE_INVENTORY.md, WORKSPACE_TOPOLOGY.json）；dist/r19/ 交付物 SHA-bound 已驗。
- **R20**：R20-01/02/03/06/08 DONE；R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING)；R20-07 FIXTURE_ONLY；RELEASE_READY=NO；dist/r20/ SHA-bound 已驗（source.zip c050057a…, bundle c49a29c1…）。
- **R21**：baseline onboarding in progress。STATE.md 已改為 R21 期（EXPECTED_HEAD=16284a94）。C1 核心（C1Client/C1Models/C1Persistence/C1ProviderAdapter/C1ContextHarness/C1Keychain）已在磁碟；`mobile/ios/cli/C1ProductCLI.swift` 已存在但結構性缺陷待修復（`cmdSend` 固定 `authorizeLive: false`、`makeConfiguration` 固定 `costVerified: false / priceEvidenceTimestamp: nil`、`send` 建立新 Client 且未選對話）。
- **已批准決策**：C1_ARCHITECTURE=APPROVED、DIRECT_PROVIDER=APPROVED、BYOK=APPROVED、LOCAL_CONVERSATIONS=APPROVED、REAL_INFERENCE_VALIDATION=APPROVED、INSTALL_XCODE=FALSE、INSTALL_IOS_SIMULATOR=FALSE。
- **阻斷**：PRODUCT_CREDENTIAL_MISSING（Owner 未提供合法零費用提供者憑證；不以此阻斷離線工程）、IOS_BUILD_DEFERRED_BY_OWNER、DEVICE_BLOCKED、REAL_PERMISSION_GATE_BLOCKED、PROVIDER_BLOCKED、RELEASE_READY=NO。
- **R21 交付目標**：dist/r21/bin/openpocket-cli、source.zip、bundle、review-delivery.zip、RELEASE.txt、SHA256SUMS。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`、`CONTRACT.md`（R21 區段）、`R21_CHECKPOINTS.json`（若存在）。
2. 確認唯一 Builder 為 DSH、HEAD 為 16284a94、工作樹 clean。
3. 執行 R21-04：讀取 C1ProductCLI/C1Client/C1Models/C1Persistence/C1ProviderAdapter，建立正式 P0 RED 測試（無憑證拒絕 / 無授權拒絕 / 無價格證據拒絕 / 錯誤 origin 拒絕 / 已選對話才可送出 / CLI 重啟後無記憶依賴），先 RED 再最小修復再 GREEN。
4. 執行 R21-05 契約（CONTRACT.md 記錄 status/new/list/show/export/send/provider status/configure/validate 語義）、R21-06 Profile/Price Proof、R21-07 憑證 Keychain 接入、R21-08 共用 Client 正式路徑。
5. 執行 R21-09 受損 receipt fail-closed、R21-10 跨程序 admission、R21-11 硬限制、R21-12 終態與 exit code、R21-13 取消所有權、R21-14 持久化 reconciliation（逐項 RED→GREEN）。
6. 執行 R21-15 產品測試 A–O；R21-16 macOS executable（`dist/r21/bin/openpocket-cli`、swiftc，無 Xcode）；R21-17 Android 產品路徑盤點；R21-18 Provider 預檢（僅唯讀 metadata，不送請求）。
7. R21-19/20 live turn 受 PRODUCT_CREDENTIAL_MISSING 阻斷，不掩蓋；如 Owner 注入合法憑證，執行單次純文字 Turn 並驗收。
8. 執行 R21-21 資源巡檢、R21-22 殘留治理、R21-23 最終回歸（go test/vet/build、node check、swift headless、新增產品測試）、R21-24 狀態目錄（STATE/TODO/RESUME/CONTRACT/DECISIONS/HANDOFF_STATE/ARTIFACT_INDEX）、R21-25 SHA-bound 交付（dist/r21/；ZIP CRC + bundle verify + 隔離 restore + fsck + SHA256SUMS 全通過後停止，不自行開啟 R22）。

## 陷阱（R21）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter contract 通過當成 LIVE_PROVIDER_VERIFIED（PRODUCT_CREDENTIAL_MISSING，live requests=0）。
- 不要把 `C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes 當成 Direct Provider API（只供離線測試）。
- 不要以 `PRODUCT_CREDENTIAL_MISSING` 為理由跳過 R21-04–R21-18 的離線工程；缺憑證時標記阻斷並繼續其他任務。
- 不得 GitHub push / PR merge / Actions / force push / 改寫已存在歷史；不得新增未批准依賴；不得掃描其他 Agent 秘密；不得挪用 DSH/OpenCode 認證；不付費 fallback；不自動重送。
- HANDOFF_STATE.json 為 R19 歷史，保留不覆寫；R21 新 revision 以 HANDOFF_STATE.R21-DSH-01.json 形式建立。
