# RESUME.md — OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE (DSH Builder)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。不以 R15–R20 過期內容恢復開發；恢復時請以 canonical HEAD 為準。

## Current objective

OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE：修正 R20 Headless CLI 無法真正啟用合法 Provider 的結構性問題。完成可直接使用的產品 CLI、授權入口、價格證據、跨程序額度控制、Turn 結果及耐久持久化。沒有 Provider 憑證時，仍必須完成所有可離線完成的工程。不允許再以 PRODUCT_CREDENTIAL_MISSING 作為尚未完成產品啟用邏輯的理由。

Mode C (混合雙軌協同)。方向 1–4 均啟用。單一 Builder = DSH；不再派工 OpenCode；不重新開發 OpenPocket；不重寫產品骨架；不丟棄既有成果；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=128；MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1。

## State（2026-12-03 R21 已完成離線階段，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `main`；HEAD `4c50073`（`chore(r21-16): add headless CLI build entry point`；合法後續：`4463723 → 501772e → 16284a94 → d6b7d06 → 09b3480 → 5791e07 → 7e906dd → 07a5b08 → a098a77 → 9f5bf53 → 4c50073`）；tree clean；`git fsck --full` exit 0；`archive/` 為 untracked legacy 建置產物，符合治理規範，保留不 commit。
- **R19**：CANONICAL_WORKSPACE_READY；legacy 已封存 `archive/r19/`；dist/r19/ 交付物 SHA-bound 已驗。
- **R20**：R20-01/02/03/06/08 DONE；R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING)；R20-07 FIXTURE_ONLY；RELEASE_READY=NO；dist/r20/ SHA-bound 已驗。
- **R21（已全部離線階段完成）**：
  - R21-01/02/03 基線+狀態檔已對帳（STATE.md/RESUME.md/HANDOFF_STATE.R21-DSH-01.json）。
  - R21-04..R21-11 完成：commit d6b7d06（選對話門檻＋持久化），09b3480（RED 測試＋headless runner 編入 C1Client），5791e07（R21 基線狀態），7e906dd（受損 receipt fail-closed，typed state missing/valid/corrupt/ioFailed），07a5b08（跨程序 admission flock 互斥），a098a77（硬限制：max_tokens≤128、requestLimit==1、cost ceiling≤0），9f5bf53（cancel() 安全；--help exit 0）。
  - R21-12/13/14：終態與 exit code（transport failure→unknownOutcome，不報 completed）；取消所有權（cancel() 安全不覆寫新任務；已消耗 receipt 回 429，不自動重送）；持久化 reconciliation（corrupt index→client.state .error，不靜默為空）。
  - R21-15：產品測試 A–O，headless 94/94 全綠（RED→GREEN）。
  - R21-16：`mobile/ios/scripts/build-cli.sh` → `dist/r21/bin/openpocket-cli`（Mach-O arm64，swiftc 僅，無 Xcode；--help exit 0；status exit 0，顯示未配置）。
  - R21-17：Android 產品路徑盤點完成（MainActivity/OpenPocketRuntime，bridge auth `POCKET_LOCAL_AUTH=required`，SecureRandom 憑證，R09 APK 冻結，無代碼變更）。
  - R21-18：Provider 預檢完成（OpenRouter `nvidia/nemotron-3.5-super-vl:free` 等 5 個 `:free` 零成本模型，pricing 唯讀查證；**無任何提供者憑證 → PRODUCT_CREDENTIAL_MISSING 維持**）。
  - R21-19/20 live turn：**BLOCKED 於 PRODUCT_CREDENTIAL_MISSING**（Owner 未提供合法零費用提供者憑證；live requests=0；不掩蓋）。
  - R21-21 資源巡檢：CLI cold start ~34 ms；status exit 0；Go/Gradle/Android/NPM/Python/Rust/Swift/Docker 殘留治理符合治理規範（保留 GOCACHE/Gradle/Android SDK；不全域 clean；只清理本輪 build scratch `.r21headless/`/`mobile/ios/.r21headless/`）。
  - R21-22 殘留治理：執行中（dist/r21/ 交付物尚未封裝；build scratch 已移除）。
  - R21-23 最終回歸：go test ok 3.613s；go vet 0；go build -trimpath 0；node --check web/app.js 0；swift headless passed=94 failed=0。
  - R21-24 狀態目錄：本檔＋STATE.md 已同步（待 TODO.md/DECISIONS.md/HANDOFF_STATE.R21-DSH-01.json/ARTIFACT_INDEX.json）。
  - R21-25 交付：下一步（dist/r21/ source.zip / bundle / review-delivery.zip / RELEASE.txt / SHA256SUMS；ZIP CRC + bundle verify + 隔離 restore + fsck + shasum -c 全通過後停止，不自行開啟 R22）。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`、`CONTRACT.md`（R21 區段）、`R21_CHECKPOINTS.json`（若存在）。
2. 確認唯一 Builder 為 DSH、HEAD 為 4c50073、工作樹 clean（`archive/` untracked 可忽略）。
3. 若需繼續：R21-24 完成 TODO.md/DECISIONS.md/HANDOFF_STATE.R21-DSH-01.json/ARTIFACT_INDEX.json；R21-25 封裝 dist/r21/ 四項交付物並驗證；停於 `R21_REVIEW_PENDING`，不開 R22。
4. 若 Owner 注入合法零費用提供者憑證：解除 PRODUCT_CREDENTIAL_MISSING，執行 R21-19/20 單次純文字 Turn（Reply with exactly: OPENPOCKET_LIVE_OK，max_tokens≤128，一次請求，不重試），驗收 C1_HEADLESS_LIVE_VERIFIED / C1_LIVE_TURN_PERSISTENCE_VERIFIED / ANDROID_EMULATOR_LIVE_TURN_VERIFIED。

## 陷阱（R21）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter contract 通過當成 LIVE_PROVIDER_VERIFIED（PRODUCT_CREDENTIAL_MISSING，live requests=0）。
- 不要把 `C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes 當成 Direct Provider API（只供離線測試）。
- 不要以 `PRODUCT_CREDENTIAL_MISSING` 為理由跳過 R21-04–R21-18 的離線工程；缺憑證時標記阻斷並繼續其他任務。
- 不得 GitHub push / PR merge / Actions / force push / 改寫已存在歷史；不得新增未批准依賴；不得掃描其他 Agent 秘密；不得挪用 DSH/OpenCode 認證；不付費 fallback；不自動重送。
- HANDOFF_STATE.json 為 R19 歷史，保留不覆寫；R21 新 revision 以 HANDOFF_STATE.R21-DSH-01.json 形式建立。
