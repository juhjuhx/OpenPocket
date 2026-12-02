[R30-12 STATUS: SUPERSEDED — OpenPocket Lite (R30) now active. This R29 RESUME.md retained as historical evidence. Do not treat R29 items as current dispatch instructions. Current goal: OPENPOCKET-R30-LITE-CANONICAL-REFACTOR-AND-LEGACY-PURGE.]

# RESUME.md — OPENPOCKET-R29-CANONICAL-GITHUB-STORAGE-AND-REVIEW-CLOSURE (DSH Builder)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。恢復時請以 canonical HEAD 為準。R15–R28 內容保留為歷史，不以過期內容恢復開發。

## Current objective

OPENPOCKET-R29-CANONICAL-GITHUB-STORAGE-AND-REVIEW-CLOSURE：完成 OpenPocket Lite 工作區治理、外接硬碟盤點、GitHub 首次正式匯入與 Phase 3–5 交付閉環。停止於 R29_REVIEW_PENDING，等待 ChatGPT 獨立審查。不自行啟動 R30。RELEASE_READY=NO。

Mode C（混合雙軌協同）。單一 Builder = DSH；不再派工 OpenCode；不重寫產品骨架；不丟棄既有成果；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=512；MAX_REQUEST_WALL_TIME_SECONDS=120；MAX_NEW_C1_POSTS=1（R23 已耗盡，R29 未重複消耗）；MAX_NEW_ANDROID_POSTS=1（R23 尚餘，R29 未消耗）；MAX_NEW_TOTAL_INFERENCE_REQUESTS=2。

## State（2026-12-03 R29 執行完畢，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `main`；HEAD `a248bb166f54780d2d3bf5d8cdba5d4d1e21d581`（R29 Phase 5 完整；合法後續：b9d8a6e → ... → 4b3410c → a248bb1）；工作樹 clean（`.openpocket-cli-data/` 與 `archive/` 為 untracked，前者含本地 CLI 執行資料與憑證，後者為 legacy 建置產物，均不 commit，符合治理規範）；`git fsck --full` exit 0；`git diff --check` clean。
- **Canonical remote**：`https://github.com/juhjuhx/OpenPocket`（repositoryId 1481354793，私人，匯入前為空，viewerPermission ADMAIN）；`git ls-remote origin HEAD` = `a248bb166f54780d2d3bf5d8cdba5d4d1e21d581`；isolated clone 驗證 HEAD 一致、300 個 tracked files、fsck clean。GITHUB_SOURCE_SYNC_VERIFIED = YES。
- **R19**：CANONICAL_WORKSPACE_READY；legacy 已封存 `archive/r19/`；dist/r19/ 交付物 SHA-bound 已驗。
- **R20**：R20-01/02/03/06/08 DONE；R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING)；R20-07 FIXTURE_ONLY；RELEASE_READY=NO；dist/r20/ SHA-bound 已驗。
- **R21**：ALL PHASES 1-4 WORK COMPLETE OFFLINE。dist/r21/ 交付物 SHA-bound 已驗。RELEASE_READY=NO。
- **R22**：完整離線工作；C1 live Turn BLOCKED (MODEL_BUDGET_INCOMPATIBLE)；dist/r22/ 交付物驗通。RELEASE_READY=NO。
- **R23**：R23-01..R23-09 DONE；R23-10 BLOCKED (MODEL_BUDGET_INCOMPATIBLE，單次 C1 live POST 已耗益)；R23-11 BLOCKED；R23-12 PARTIAL；R23-13..R23-16 BLOCKED（Android provider 憑證需 Owner 輸入）；R23-17 PENDING；R23-18 DONE；R23-19 DONE；R23-20 DONE；R23-21 DONE；R23-22 IN PROGRESS（已同步至 R29 STATE/RESUME/TODO）。RELEASE_READY=NO。
- **R29（本輪，已完成 Phase 3–5）**：
  - R29-01 canonical workspace：HEAD b9d8a6e → a248bb1，clean，fsck clean，單一 worktree。
  - R29-02 single writer：DSH 唯一 Builder；無 Gradle daemon；無 OpenCode dev agent 進程。
  - R29-03 recovery checkpoint：tag `recovery/r29-base-b9d8a6e`；bundle restore 驗證通過（isolated clone fsck clean）。
  - R29-04 product plan reconciliation：`R29_PRODUCT_REQUIREMENTS_MATRIX.md`（REQ-01..14 對照；缺口：R24-R28 檔案未建立）。
  - R29-05/R29-06 storage discovery & inventory：`STORAGE_INVENTORY.json`（canonical workspace disk3s5；B003 無 OpenPocket 資產）。
  - R29-07 duplicate identification：dist r19–r23 SHA 均不重複；無 >1MB 大型 blob。
  - R29-09 migration plan：`STORAGE_MIGRATION_PLAN.json`（migrationRequired=false）。
  - R29-11 project tree normalization：300 tracked files；結構良好，無需正規化。
  - R29-12/R29-20 build verification：go test ok 3.268s；go vet clean；go build -trimpath exit 0（9,370,962 B）；node --check web/app.js OK；Swift headless passed=103 failed=0。
  - R29-15 remote preflight：gh 登入 juhjuhx（ADMIN）；遠端空確認。
  - R29-16 secret scan + large objects：無實際秘密值；無大型 blob。
  - R29-19 CI workflows：`verify.yml`（pull_request + workflow_dispatch，無 push 觸發，匯入不消耗 CI 額度）。
  - R29-24/R29-25 GitHub import：fast-forward main → 4b3410c，再推送 a248bb1；遠端 main = 本地 main = a248bb1。
  - R29-26 remote verification：isolated clone HEAD 一致、fsck clean、關鍵檔案齊全。
  - R29-28 plan completeness：`R29_ACCEPTANCE.json`（REQ-01..14；工程 14/14 PASS；產品 9/14 PASS 5 BLOCKED 外部；平台 1/3 PASS 2 BLOCKED；發行 0/1 BLOCKED）。
  - R29-29 architecture reports：`R29_ARCHITECTURE_DRIFT_REPORT.md`（AD-01..AD-08，皆為 INFO，無阻斷性偏移；Lite 薄路由架構一致）。
  - R29-30 progress accounting：工程 14/14；產品功能 9 PASS / 5 BLOCKED；平台 1 PASS / 2 BLOCKED；發行 0/1 BLOCKED。
  - R29-31 state/handoff：`STATE.md`、`TODO.md`、`RESUME.md` 已同步；`R29_REVIEW_HANDOFF.json` 已建立。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`、`docs/engineering/CONTRACT.md`、`docs/review/r29/R29_REVIEW_HANDOFF.json`。
2. 確認唯一 Builder 為 DSH、HEAD 為 `a248bb166f54780d2d3bf5d8cdba5d4d1e21d581`、工作樹 clean（`archive/` 与 `.openpocket-cli-data/` untracked 可忽略）。
3. 等待 ChatGPT 獨立審查（INDEPENDENT_REVIEW_PENDING）。審查輸入：GitHub 全 URL、branch/full commit SHA、PR URL 或首次 main commit URL、產品原始計畫書、最新規格與架構契約、主要程式碼入口索引、Build/test 證據、已知偏差與外部阻斷、建議下一輪最小任務。
4. 若 Owner 注入合法零費用提供者憑證到 Android（emulator-5554）：解除 PROVIDER_BLOCKED，執行單次純文字 Turn（max_tokens≤128，一次請求，不重試），驗收 ANDROID_EMULATOR_LIVE_TURN_VERIFIED / ANDROID_LIVE_PERSISTENCE_VERIFIED。
5. 不自行啟動 R30；不自行批准/合併遠端 PR；不擅自 GitHub push/PR merge/Actions/force push/改寫歷史。

## 陷阱（R29）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter/fixture 通過當成 LIVE_PROVIDER_VERIFIED（MODEL_BUDGET_INCOMPATIBLE，single live POST consumed）。
- 不要把 GitHub 上傳成功當成產品完工（RELEASE_READY=NO；獨立審查尚未進行）。
- 不要把 `MODEL_BUDGET_INCOMPATIBLE` / `PRODUCT_CREDENTIAL_MISSING` 歸類為產品缺陷；這是外部憑證阻斷。
- HANDOFF_STATE.json 為 R19 歷史，保留不覆寫。
- dist/ 與 archive/ 為 untracked，不 commit、不推送到 GitHub（目標僅上傳 source；大型 APK/ZIP 不推送）。
