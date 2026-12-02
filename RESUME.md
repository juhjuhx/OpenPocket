[R30-12 STATUS: SUPERSEDED — OpenPocket Lite (R30) now active. This R29 RESUME.md retained as historical evidence. Do not treat R29 items as current dispatch instructions. Current goal: OPENPOCKET-R30-LITE-CANONICAL-REFACTOR-AND-LEGACY-PURGE.]

## Current objective

OPENPOCKET-R30-LITE-CANONICAL-REFACTOR-AND-LEGACY-PURGE：OpenPocket Lite 極薄 Android/iOS 個人 AI 服務工作台；OpenCode 為主要 Runtime；模型、Agent Loop、Context Compression、Tool Execution 優先交由上游負責；移除舊 Provider-first 及自製重型 Harness；清理舊版建置產物、錯誤路線原始碼及失效工程文件；整理 GitHub repo、README、目錄及工程接續規格。停止於 R30_REVIEW_PENDING / INDEPENDENT_REVIEW_PENDING；RELEASE_READY=NO；不自行啟動 R31；不自行批准自己的成果。

Mode C（混合雙軌協同）。單一 Builder = DSH；OpenCode 不參與本輪工程 Builder；ChatGPT 獨立審查；不安裝 Xcode/Simulator；不重開官方 Android interop 研究；MAX_TEST_COST_USD=0.00；MAX_OUTPUT_TOKENS=512；MAX_REQUEST_WALL_TIME_SECONDS=120；MAX_NEW_TOTAL_INFERENCE_REQUESTS=0；INSTALL_XCODE=FALSE；INSTALL_IOS_SIMULATOR=FALSE；GITHUB_PUSH=FALSE（除 juhjuhx/OpenPocket 經 CI 授權）；PHYSICAL_DEVICE_INSTALL=FALSE；PAID_FALLBACK=FALSE；AUTOMATIC_RETRY=FALSE；FORCE_PUSH=FALSE；HISTORY_REWRITE=FALSE；AUTO_MERGE=FALSE。

## State（2026-12-03 R30 執行完畢，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；branch `feat/openpocket-lite-r30`；HEAD `3581316`（R30-34 TODO.md 任務完成，base main = 19a5813 AGENTS.md）；工作樹 clean（`OpenPocket-R29-Final-Report-2026-12-03.zip` 為 untracked 交付證據，不入 Git）；`git fsck --full` exit 0；`git diff --check` clean。
- **Canonical remote**：`https://github.com/juhjuhx/OpenPocket`（repositoryId 1481354793，私人，匯入前為空）；`git ls-remote origin HEAD` = `dec5810852ca3941b9679455bbee3abdc7a63948`；local main 未推送（無 CI 授權）。
- **R30-34 SECURITY_AND_GIT_PREFLIGHT**：`.gitignore` 已覆蓋 /dist/ /.toolchain/ /.gate-a1/ /openpocket /openpocket.exe /.openpocket-cli-data/ /archive/ *.apk *.ipa .env *.key *.pem *.jks；`git status` 僅 R29 Final Report ZIP 未追蹤（交付證據，不入 Git）；`git grep` 追蹤檔案中無實際憑證值。
- **R30-35 SOURCE_SYNC**：分支 `feat/openpocket-lite-r30` 已建立；遠端 main = dec5810 不偏移（無 CI 授權）；docs 已重組為 docs/product/ / docs/architecture/ / docs/engineering/ / docs/security/ / docs/review/r29/ / docs/history/ / docs/review/r30/；舊根目錄文件已移動並所有跨檔參考更新。
- **R30-36 PRODUCT_REQUIREMENT_ACCEPTANCE**：`docs/product/PRODUCT_LITE.md`（10 條 invariants H1–H10、雙軌端點合約、四態 UX、非目標清單、接受條件）；`docs/product/DECISIONS.md`（D-001..D-007）；`docs/security/RELEASE_BLOCKERS.md`（RELEASE_READY=NO）。
- **R30-37 ARCHITECTURE_REPORT**：`docs/architecture/ARCHITECTURE.md` + `docs/architecture/DEPENDENCY_GRAPH.md`；R29_ARCHITECTURE_DRIFT_REPORT.md AD-01..AD-08 皆 INFO、無阻斷偏移；Lite 薄路由與 OpenCode 主路徑一致；C1 保留為 iOS source-only 候選。
- **回歸**：`go test -count=1 ./...` ok 3.103s；`go vet ./...` 0；`go build -trimpath` 0；`node --check web/app.js` 0；Swift headless 103/103（stale R23 count，未重跑）。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`TODO.md`、`docs/engineering/CONTRACT.md`、`docs/review/r29/R29_REVIEW_HANDOFF.json`。
2. 確認唯一 Builder 為 DSH、HEAD 為 `3581316`（分支 `feat/openpocket-lite-r30`）、工作樹 clean（`OpenPocket-R29-Final-Report-2026-12-03.zip` untracked 可忽略）。
3. 執行 R30-38 DELIVERY：建立 dist/lite-r30/（source.zip / lite.bundle / lite-review-delivery.zip / RELEASE.txt / SHA256SUMS）；git fsck；ZIP CRC；bundle verify；shasum -a 256 -c；HEAD/Tree/Remote SHA 對帳；不發布至 GitHub（無遠端發佈授權）。
4. 執行 R30-39 FINAL_STATE：同步 STATE/TODO/RESUME/CONTRACT/DECISIONS；列出已完成、未完成、外部阻斷、下一個 Reviewer gate；釋放 DSH writer lock；停止於 R30_REVIEW_PENDING / INDEPENDENT_REVIEW_PENDING。
5. 若 Owner 注入合法零費用提供者憑證到 Android（emulator-5554）：解除 PROVIDER_BLOCKED，執行單次純文字 Turn（max_tokens≤512，一次請求，不重試），驗收 ANDROID_EMULATOR_LIVE_TURN_VERIFIED / ANDROID_LIVE_PERSISTENCE_VERIFIED。
6. 不自行啟動 R31；不自行批准/合併遠端 PR；不擅自 GitHub push/PR merge/Actions/force push/改寫歷史。

## 陷阱（R30）

- 不要把 headless Swift 斷言通過當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter/fixture 通過當成 LIVE_PROVIDER_VERIFIED（MODEL_BUDGET_INCOMPATIBLE，single live POST consumed）。
- 不要把 GitHub 上傳成功當成產品完工（RELEASE_READY=NO；獨立審查尚未進行；local main ≠ remote main）。
- 不要把 `MODEL_BUDGET_INCOMPATIBLE` / `PRODUCT_CREDENTIAL_MISSING` 歸類為產品缺陷；這是外部憑證阻斷。
- dist/ 與 archive/ 為 untracked，不 commit、不推送到 GitHub（目標僅上傳 source；大型 APK/ZIP 不推送）。
- `.openpocket-cli-data/` 為 untracked，含本地 CLI 執行資料與憑證，不 commit、不推送。
