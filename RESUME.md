[R30-12 STATUS: SUPERSEDED — OpenPocket Lite (R30) now complete per R31-03 task reconciliation (39/39 VERIFIED). Current goal: OPENPOCKET-R31-LITE-PRODUCT-CONVERGENCE-AND-FULL-LEGACY-PURGE. Do not treat R30 items as current dispatch instructions; all R30 evidence retained in `R30_RECONCILIATION.json`.]

## Current objective

OPENPOCKET-R31-LITE-PRODUCT-CONVERGENCE-AND-FULL-LEGACY-PURGE：OpenPocket Lite 極薄 Android/iOS 個人 AI 服務工作台；OpenCode 為主要 Runtime；模型、Agent Loop、Context Compression、Tool Execution 優先交由上游負責；C1 Direct Provider 已從活動建置完全移除 per R31-07（commit `9d15957`，14 C1/CLI/test/source files git rm；project.yml OpenPocket 目標僅 `OpenPocketApp.swift`）；清理舊版建置產物、錯誤路線原始碼及失效工程文件；整理 GitHub repo、README、目錄及工程接續規格。停止於 R31_REVIEW_PENDING / INDEPENDENT_REVIEW_PENDING；RELEASE_READY=NO；不自行批准自己的成果。

Mode C（混合雙軌協同）。單一 Builder = DSH；OpenCode 不參與本輪工程 Builder；ChatGPT 獨立審查；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=512；MAX_REQUEST_WALL_TIME_SECONDS=120；MAX_NEW_TOTAL_INFERENCE_REQUESTS=0；INSTALL_XCODE=FALSE；INSTALL_IOS_SIMULATOR=FALSE；GITHUB_PUSH=FALSE（除 juhjuhx/OpenPocket 經 CI 授權）；PHYSICAL_DEVICE_INSTALL=FALSE；PAID_FALLBACK=FALSE；AUTOMATIC_RETRY=FALSE；FORCE_PUSH=FALSE；HISTORY_REWRITE=FALSE；AUTO_MERGE=FALSE。

## State（2026-12-03 R31 執行進行中，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `feat/openpocket-lite-r30`；HEAD `9d15957`（R31-07 C1 移除完畢；R31-08 進行中）；工作樹 clean（`OpenPocket-R29-Final-Report-2026-12-03.zip`、`R30_EVIDENCE_ADMISSION.json`、`R30_RECONCILIATION.json` 為 untracked 交付證據，不入 Git）；`git fsck --full` exit 0；`git diff --check` clean。
- **Canonical remote**：`https://github.com/juhjuhx/OpenPocket`（repositoryId 1481354793，私人，匯入前為空）；`git ls-remote origin HEAD` = `dec5810852ca3941b9679455bbee3abdc7a63948`；local main 未推送（無 CI 授權）。
- **R31-01 RESTORE_STATE**：HEAD `6e9d9bf`（feat/openpocket-lite-r30）驗證完成；fsck 乾淨。
- **R31-02 VERIFY_R30_DELIVERY**：dist/lite-r30/ 於 HEAD `9d15957` 重建並 SHA 驗證通過（`source.zip` `56f2f5d6`、`lite.bundle` `1a765a1a`、`lite-review-delivery.zip` `f471d768`、`SHA256SUMS` 全 OK）。
- **R31-03 R30_TASK_RECONCILIATION**：39 項 R30 任務全部標記 VERIFIED（`R30_RECONCILIATION.json`），無重跑。
- **R31-04 DIFF_AND_ACTIVE_GRAPH**：R29 main `dec5810` → R30 HEAD `6e9d9bf`，39 個檔案變更，+364/−446；發現並修正 9 個 C1 檔案仍在 project.yml 活動來源中的問題（已由 R31-07 移除）。
- **R31-05 LEGACY_MANIFEST**：`LEGACY_PURGE_MANIFEST.json` 待建立。
- **R31-07 REMOVE_LEGACY_ACTIVE_PATH**：已完成（commit `9d15957`）。project.yml OpenPocket 目標來源縮減為 `OpenPocketApp.swift` 唯一；OpenPocketTests 目標已移除；14 個 C1/CLI/test/source 檔案 git rm；C1 active build target = 0；Direct Provider iOS entrypoint 已移除（R30-09/R30-10）。
- **R31-08 REMOVE_WRONG_INSTRUCTIONS**：進行中。README/STATE/AGENTS/CONTRACT/DECISIONS/PRODUCT_LITE/TODO 已標記 C1 SUPERSEDED；RESUME.md 本行需更新（C1 不再為 iOS source-only 候選，已移除）。
- **回歸（latest）**：`go test -count=1 ./...` ok 3.103s；`go vet ./...` 0；`go build -trimpath` 0；`node --check web/app.js` 0；Swift headless 103/103（stale R23 count，未重跑；C1 檔案已移除，無需重跑）。
- **外部阻斷（不自行解鎖）**：`PROVIDER_BLOCKED`（無合法零費用端點與憑證；Lite provider 路徑待定義）、`DEVICE_BLOCKED`（無授權真機）、`IOS_BUILD_DEFERRED_BY_OWNER`（無 Xcode/simulator）。`MODEL_BUDGET_INCOMPATIBLE` 已標 `LEGACY_NOT_APPLICABLE`（C1 與 `liquid/lfm-3-1.7b:free` 單次測試已移除，僅歷史證據保留）。`RELEASE_READY=NO`。
- **當前狀態**：`R31_REVIEW_PENDING` / `INDEPENDENT_REVIEW_PENDING`。文件結構：`docs/product/`、`docs/architecture/`、`docs/engineering/`、`docs/security/`、`docs/review/r29/`、`docs/history/`、`docs/review/r30/`。交付產物：`dist/lite-r30/`（SHA-bound，`source.zip` `lite.bundle` `lite-review-delivery.zip` `RELEASE.txt` `SHA256SUMS`；已同步至 HEAD `9d15957`）、`dist/r19–r23/`（R29 歷史，SHA-bound，未推送至 GitHub 除 R29 main `dec5810`），`docs/evidence/` 遮蔽證據。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`、`docs/engineering/CONTRACT.md`、`docs/review/r29/R29_REVIEW_HANDOFF.json`、`R30_RECONCILIATION.json`。
2. 確認唯一 Builder 為 DSH、HEAD 為 `9d15957`（分支 `feat/openpocket-lite-r30`）、工作樹 clean。
3. 執行 R31-08 REMOVE_WRONG_INSTRUCTIONS（完成 AGENTS.md/RESUME.md C1 SUPERSEDED 標記）。
4. 執行 R31-09 LEGACY_ZERO_ACTIVE_GATE：驗收 C1 default UI entrypoint=0，C1 active build target=0，C1 dedicated CLI active build=0，C1 Context Harness active dependency=0。
5. 執行 R31-10 CANONICAL_CONTRACT → R31-11 OpenCode API trace → R31-12 real capability router → R31-13 lite home UI → R31-14 four-state/outcome → R31-15 attachment closure → R31-16 Android runtime product → R31-17 iOS product contract → R31-18 core regression → R31-19 fresh Android APK → R31-20 emulator E2E → R31-21 UI QA → R31-22 five resource classes → R31-23 measure before/after → R31-24 license/security → R31-25 storage baseline → R31-26 archive/dedup → R31-27 language residue cleanup → R31-28 actual full legacy purge → R31-29 storage after → R31-30 clean canonical tree → R31-31 remote sync preflight → R31-32 feature branch delivery → R31-33 requirements matrix → R31-34 architecture/review → R31-35 delivery package → R31-36 final state。
6. 不自行啟動 R32；不自行批准/合併遠端 PR；不擅自 GitHub push/PR merge/Actions/force push/改寫歷史。

## 陷阱（R31）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter/fixture 通過當成 LIVE_PROVIDER_VERIFIED（C1 已退役，Lite 無 C1 依賴）。
- 不要把 GitHub 上傳成功當成產品完工（RELEASE_READY=NO；獨立審查尚未進行；local main ≠ remote main）。
- 不要把 `MODEL_BUDGET_INCOMPATIBLE` / `PRODUCT_CREDENTIAL_MISSING` 歸類為產品缺陷；這是外部憑證阻斷（已 LEGACY_NOT_APPLICABLE）。
- dist/ 與 archive/ 為 untracked，不 commit、不推送到 GitHub（目標僅上傳 source；大型 APK/ZIP 不推送）。
- `.openpocket-cli-data/` 為 untracked，含本地 CLI 執行資料與憑證，不 commit、不推送。
