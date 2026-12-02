# RESUME.md — OPENPOCKET-R23-LIVE-PRODUCT-ACCEPTANCE-AND-CLOSURE (DSH Builder)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。不以 R15–R22 過期內容恢復開發；恢復時請以 canonical HEAD 為準。

## Current objective

OPENPOCKET-R23-LIVE-PRODUCT-ACCEPTANCE-AND-CLOSURE：完成 OpenPocket 產品接受驗收與交付閉環。已修正 R22 推論模型強制 reasoning 耗盡 128-token 預算導致 unknownOutcome 的解析缺陷（C1CompletionResult.reasoningText 分離），新增 SSE 終態反例矩陣（finish_reason=length / 重複 [DONE]），CLI 終態真實 exit code，耐久 per-profile 授權 ledger，四態 UI（Loading/Empty/Success/Error/Cancelled/UnknownOutcome）。單次 C1 live POST 已耗盡（MODEL_BUDGET_INCOMPATIBLE，不可重試）；Android live Turn 仍待 Owner 注入合法零費用提供者憑證。所有可離線完成的工程皆已完成；停止於 R23_REVIEW_PENDING。

Mode C (混合雙軌協同)。方向 1–4 均啟用。單一 Builder = DSH；不再派工 OpenCode；不重新開發 OpenPocket；不重寫產品骨架；不丟棄既有成果；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=128；MAX_NEW_C1_POSTS=1（已耗盡）；MAX_NEW_ANDROID_TURNS=1（可用）；MAX_NEW_TOTAL_INFERENCE_REQUESTS=2（C1 已耗 1，Android 尚餘 1）。

## State（2026-12-03 R23 執行中，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `main`；HEAD `3a6e431`（`fix(r23-20): Swift pattern match for error state; sync TODO.md R23-20 complete`；合法後續：`4463723 → 501772e → 16284a94 → d6b7d06 → 09b3480 → 5791e07 → 7e906dd → 07a5b08 → a098a77 → 9f5bf53 → 4c50073 → d6b7d06 → 09b3480 → 5791e07 → 7e906dd → 07a5b08 → a098a77 → 9f5bf53 → 4c50073 → d6b7d06 → 09b3480 → 5791e07 → 7e906dd → 07a5b08 → a098a77 → 9f5bf53 → 4c50073 → 7e4e44e → 5dedbdc → 77cdda8 → 70adfbf → 3b51303 → 3a6e431`）；tree clean；`git fsck --full` exit 0；`archive/` 為 untracked legacy 建置產物，符合治理規範，保留不 commit；`.openpocket-cli-data/` 為 untracked 本地 CLI 執行資料（profile/price-proof/admission/conversations，不 commit）。
- **R19**：CANONICAL_WORKSPACE_READY；legacy 已封存 `archive/r19/`；dist/r19/ 交付物 SHA-bound 已驗。
- **R20**：R20-01/02/03/06/08 DONE；R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING)；R20-07 FIXTURE_ONLY；RELEASE_READY=NO；dist/r20/ SHA-bound 已驗。
- **R21**：ALL PHASES 1-4 WORK COMPLETE OFFLINE。dist/r21/ 交付物 SHA-bound 已驗。RELEASE_READY=NO。
- **R22**：完整離線工作；C1 live Turn BLOCKED (MODEL_BUDGET_INCOMPATIBLE)；dist/r22/ 交付物驗通。RELEASE_READY=NO。
- **R23（執行中）**：
  - R23-01..R23-09 DONE：基線、R22 交付核對、失敗對話唯讀重啟、單次請求核對、parser 修正、SSE 反例矩陣、CLI 終態 exit code、耐久授權 ledger、C1 最終 preflight（OpenRouter liquid/lfm-3-1.7b:free zero-cost 確認，Keychain 憑證 PRESENT，price proof 有效，key preflight HTTP 200）。
  - R23-10 BLOCKED：單次 C1 live POST 已耗盡，liquid/lfm-3-1.7b:free 強制 reasoning 耗盡 128 token，process hang >10 min 後 killed，conversation 空無 turns，admission receipt 仍為 R22 consumed 狀態。MODEL_BUDGET_INCOMPATIBLE；不可重試。
  - R23-11 BLOCKED：C1 持久化依賴 R23-10（無新 admission，無 turn 可驗證）。
  - R23-12 PARTIAL：Android 預檢（emulator-5554 可用 SDK 35 arm64-v8a；SHA core-check pending）。
  - R23-13..R23-16 BLOCKED：Android provider 憑證（macOS Keychain 不可跨平台，需 Owner 輸入）、權限預檢、單次真實 Turn、持久化。
  - R23-17 PENDING：資源審計（僅用既有證據）。
  - R23-18 DONE：建置殘留治理（.r23build/ scratch 已移除；GOCACHE/Gradle/Android SDK 保留；無全域 clean）。
  - R23-19 DONE：最終回歸（go test ok 3.507s / go vet 0 / go build 0 / node check 0 / swift headless 103/103 / CLI --help exit 0 / rejected-before-send exit 70）。
  - R23-20 DONE：四態 UI Loading/Empty/Success/Error/Cancelled/UnknownOutcome；iOS source-level review（無 Xcode，不標 IOS_PLATFORM_BUILD_VERIFIED）。
  - R23-21 DONE：SHA-bound 交付 dist/r23/（source.zip / bundle / review-delivery.zip / RELEASE.txt / SHA256SUMS / bin/openpocket-cli；shasum -c 全 OK；ZIP CRC OK；bundle verify complete history）。
  - R23-22 IN PROGRESS：狀態目錄同步（本檔 + STATE.md + TODO.md + ARTIFACT_INDEX.json）。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`（R23 區段）、`CONTRACT.md`（R20-01/R20-02 區段）、`R23_CHECKPOINTS.json`（若存在）。
2. 確認唯一 Builder 為 DSH、HEAD 為 3a6e431、工作樹 clean（`archive/` 与 `.openpocket-cli-data/` untracked 可忽略）。
3. 若需繼續：完成 R23-17 資源審計（既有證據）；更新 R23_CHECKPOINTS.json / R23_PRODUCT_ACCEPTANCE.md / R23_FINAL_STATE.md / ARTIFACT_INDEX.json；停於 `R23_REVIEW_PENDING`，不開 R24。
4. 若 Owner 注入合法零費用提供者憑證到 Android（emulator-5554）：解除 PRODUCT_CREDENTIAL_MISSING，執行 R23-15 單次純文字 Turn（max_tokens≤128，一次請求，不重試），驗收 ANDROID_EMULATOR_LIVE_TURN_VERIFIED / ANDROID_LIVE_PERSISTENCE_VERIFIED。

## 陷阱（R23）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter/fixture 通過當成 LIVE_PROVIDER_VERIFIED（MODEL_BUDGET_INCOMPATIBLE，single live POST consumed）。
- 不要把 `C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes 當成 Direct Provider API（只供離線測試）。
- 不要以 `MODEL_BUDGET_INCOMPATIBLE` / `PRODUCT_CREDENTIAL_MISSING` 為理由跳過 R23-01–R23-18 的離線工程；缺憑證時標記阻斷並繼續其他任務。
- 不得 GitHub push / PR merge / Actions / force push / 改寫已存在歷史；不得新增未批准依賴；不得掃描其他 Agent 秘密；不得挪用 DSH/OpenCode 認證；不付費 fallback；不自動重送。
- HANDOFF_STATE.json 為 R19 歷史，保留不覆寫；R23 新 revision 以 HANDOFF_STATE.R23-DSH-01.json 形式建立（尚未建立，R23-22 可視需要補充）。
