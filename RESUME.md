[R31–R33-R4 STATUS: SUPERSEDED — see STATE.md for the full R33-R4/R33-R5 progression. Historical round records now live in docs/history/ (legacy-root batch per R5-15).]

## Current objective

OPENPOCKET-R33-FINAL-LOCAL-CLOSURE (R33-R5)：完成所有本機可執行的產品收尾並交付。已停止於 OWNER_READY_PRODUCTION_CANDIDATE / PHYSICAL_DEVICE_ACCEPTANCE_PENDING / INDEPENDENT_REVIEW_PENDING；RELEASE_READY=NO；不自行批准成果。

單一 Builder = DSH；Controller/Reviewer = ChatGPT（獨立）；OpenCode 2.4.2 為唯一 Runtime；MAX_TEST_COST_USD=0；MAX_DSH_LIVE_INFERENCE_REQUESTS=0；INSTALL_XCODE=FALSE；PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE；PUSH_MAIN=FALSE；FORCE_PUSH=FALSE；PUBLIC_RELEASE=FALSE。禁止另開 R34。

## State（2026-12-04 R33-R5 執行完成，Asia/Taipei）

- **工作區**：`~/Desktop/OpenPocket`；branch `feat/openpocket-lite-r30`；HEAD `740cfc895df56bf1f7f74801b96ac983dbf8d446`（已推送 origin，remote==local）；工作樹僅剩 untracked 歷史交付證據（R29 report zip、R30 admission/reconciliation、docs/evidence/r33.3）。
- **產品**：R33.4 owner candidate APK `OpenPocket-Lite-R33.4-ARM64-OwnerCandidate.apk`（186,400,178 B，versionCode 6，`r33.4-owner-candidate`，SHA `54596c8091c19bd4fd96e76bc14c1b6cbef8cbe1c5453fa49c357db4d91d0334`，apksigner v2，debuggable=false，INTERNET only）；Bridge 自 clean clone 建置（vcs.revision=f372253，vcs.modified=false，SHA `c9f82d26…5d5`）。
- **R33.3 review（RG-333-01…09）全數處置**：01 provider→OpenCode 真實 catalog（device 實測 10 模型）；02 bearer 僅記憶體（`json:"-"` + 回歸測試）；03 providers map 單一 mutex + 隔離初始化；04/06 clean-clone provenance + APK forensic；05/07 SBOM v2（真 hash + 116 套件 Alpine 清單；PRoot revision 誠實標 UNPINNED）；08 fresh regression（go test 100/100 + -race + vet/build/node）；09 附件誠實標 PARTIAL。
- **驗證證據**：`docs/evidence/r33.4/` — 30.6 分鐘 burn-in（31 樣本、0 dead、RSS 平坦 216,944→217,108 kB）、20/20 啟停生命週期（10–13s 暖啟）、fresh regression raw log、credential-store 驗證、APK forensics。
- **佈局**：R5-15 將 46 個 legacy 檔案 git mv 至 `docs/history/legacy-root/`（DOC_MOVE_MAP.json + 索引）；根目錄僅剩 Go source/tests + canonical state。
- **磁碟**：R5-16 實測釋放 1,251,180,544 B（rebuildable intermediates + /tmp）；df 前後實測見 `STORAGE_BASELINE.json` / `dist/lite-r33.4/R33_STORAGE_REPORT.json`。
- **交付**：`dist/lite-r33.4/`（SHA256SUMS 18/18，最後生成）：APK、desktop binary、source.zip（313 files == HEAD）、lite.bundle（complete history）、RELEASE.txt、INSTALL-ANDROID-zh-TW.md、APK_RUNTIME_MANIFEST.json、BUILD_INPUTS.json、SBOM.json、ALPINE_ROOTFS_PACKAGES.json、R33_ACCEPTANCE.json（11 PASS/2 PARTIAL/1 BLOCKED）、R33_REVIEW_HANDOFF.json、R33_STORAGE_REPORT.json、raw evidence、lite-review-delivery.zip。
- **GitHub**：Issue #1 已更新 R33-R5 完整回執 + SHA amendment（comments 7408876391 / 7408898108）；README 已同步 R33.4。
- **外部阻斷（不自行解鎖）**：PROVIDER_BLOCKED（真實模型 Turn 授權）、DEVICE_BLOCKED（vivo X200 Pro 實機驗收）、IOS_BUILD_DEFERRED_BY_OWNER、THIRD_PARTY_REDISTRIBUTION_BLOCKED（PRoot/Alpine/OpenCode 散布權）、正式商業簽章。RELEASE_READY=NO。

## 下次恢復的精確動作（按順序）

1. 讀 `STATE.md`、`dist/lite-r33.4/R33_REVIEW_HANDOFF.json`、Issue #1 最新 comments。
2. 等待獨立 Reviewer（ChatGPT）對 R33.4 的審查結果；不重做已驗證工作。
3. 外部 gate 由 Owner 解鎖：真實模型 Turn 授權 → 實機（vivo X200 Pro）驗收 → 散布權裁決 → 正式簽章。
4. 若 Reviewer 提出 findings：按固定 SOP（讀第一條錯誤 → 根因 → 最小修復 → 重跑受影響測試 + 全量回歸）處置；不得另開 R34。
