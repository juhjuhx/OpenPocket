# R2 審查回執｜2026-11-29

## 範圍與方法
Baseline Git import `7824b87`；R2 工作樹全量清單見 TREE.txt / evidence/INVENTORY.tsv。檔案分組採 Alibaba OpenCodeReview 的 deterministic selection / rule grouping / semantic evidence / retest 思路；全量讀檔與原生工具核對，非實際執行 Alibaba CLI，亦非第二個獨立模型回執。Fast-Anything 上游 README 已取證，本機兩個 CLI 均未裝，下載嘗試受 DNS 限制。保留 native Go profile/benchmark 及 regression；不假造外部 CLI 或 CI 報告。

| 分組 | 覆蓋項目 | 結論 |
|---|---|---|
| Go | 啟動、HTTP、model、runtime、policy、測試 | 本地編譯/測試/race/vet；語義追蹤到 upstream contract candidate。 |
| Web | HTML/CSS/JS、DOM tests | syntax、DOM fixture、UI screenshot、textContent、資源界線；真實 live browser transport 不在本輪驗收。 |
| Mobile | Android manifest/gradle/Java、iOS Swift/YAML/script | 靜態閱讀/格式核對；工具鏈、簽名、實機均缺，未編譯。 |
| Delivery | Go manifest、CI、scripts、ignore、skills | 依賴、操作入口、觸發/路徑、候選 skills 註記；GitHub 未執行。 |
| Governance | AGENTS/TODO/PROMPT/README/architecture/design/research | 單一規格/清單，歷史文件與圖片保留在 baseline。 |

## 根因與追蹤
| ID / severity | Source anchor | Finding / fix / proof |
|---|---|---|
| R2-01 high | server.go `newHandler`, `lookup`, send/messages/stop | R1 registry mutex 橫跨 upstream HTTP；縮至 map 操作、同 session TryLock、128 容量。`TestStatusDoesNotWaitForSlowRuntime` RED/GREEN，race pass。 |
| R2-02 medium | server.go `decodeRequest` | R1 接受 trailing JSON；strict JSON、size、unknown fields；`TestRejectTrailingPromptJSON` RED/GREEN。 |
| R2-03 medium | runtime.go `call` | R1 回應 decode 未驗尾端；限制 8 MiB、完整 unmarshal，`TestRejectTrailingRuntimeJSON` RED/GREEN、`TestRuntimeResponseLimit`。 |
| R2-04 high | server.go send + web/app.js poll/form | 送出不確定時禁止 replay；對 403/429/502 不自動重送（3 subtests）；UI unknown/人工 requery。只測模擬 Runtime。 |
| R2-05 medium | web/app.js init/poll/preview | 未初始化就送出、poll notices 增長、附件跨 task、URL 與 async preview 殘留；ready、5 次失敗暫停、64 MiB/20 檔、版本戳及 revoke。DOM fixture 驗基本互動；真機長時間測試仍待。 |
| R2-06 low | router.go `chooseTask` | 無 sticky 時重複掃描完整 catalog，保留第一個 eligible 直接回傳；150 等價案例，profile/benchmark evidence。 |

## 未結案風險（發行 gate 阻斷）
| ID / priority | Source anchor | 尚未解決 / 接手條件 |
|---|---|---|
| L01 P0 | runtime.go models/create/prompt/messages | 實際 OpenCode 2 schema、版本、免費額度與成本契約未釘選；真實授權 host 使用 synthetic text 先驗。 |
| L02 P0 | server.go session/pending, runtime.go messages | RAM registry 重啟遺失；最新 100 筆視窗可能遺失起點或 idle。需要 durable journal/完整事件 cursor、idempotency、重啟復原。 |
| L03 P0 | main.go live gate; policy.go; runtime | 前端權限卡與工具 OS sandbox 尚缺；橋接不等於隔離。限制專用 Runtime workspace、真實 permission/輸出驗收。 |
| L04 P0 | mobile/android, mobile/ios | 未編譯；驗證 HTTPS/auth、WebView 外部導航/檔案 chooser lifecycle、iOS Safari host boundary、signing、background、實際手機；不宣稱 APK/IPA。 |
| L05 P0 | web/app.js localStorage, task list | storage quota 錯誤/本機草稿遺失、live 不能跨頁重啟 resume，實際 browser e2e 尚缺；Gate A/D 解決。 |
| L06 P0 | router.go eligibility | 零價只依 catalogue 欄位與 provider allowlist，非帳單保證；不得憑名稱判免費或繞過限制，Gate A/E 需授權與帳單驗證。 |
| L07 P1 | tools/skills candidates | PDF/Office/ASR/local SLM/Agnes/DeepSeek 尚未移植；按需選配依 TODO，先完成 core。 |
| L08 P0 | 全系統 | 獨立 Reviewer/上游 OCR CLI、Fast-Anything 真實 CLI/真機 memory/FD/battery 未驗證；本地測試不證明無資源洩漏。 |

## Fast-Anything 方法實測
Go 1.23.2 linux/amd64、Xeon Platinum 8573C；同 synthetic BenchmarkRoute（100 eligible models、work intent、空 sticky），3 次 300ms、`-benchmem`、另 pprof。R1 median 9988 ns/op，257 B/op，2 allocs/op；R2 median 164 ns/op，128 B/op，1 alloc/op。函式約 60.9×、記憶體配置 bytes 約減 50.2%；數字只適用此 workload，非 UI、模型或整體應用速度。不是嚴格的 A/A 噪聲對照；沒有 Rust port 或實機 profiling，保持 Go。`TestRouteEquivalence` 150 synthetic cases，非 real recorded inputs，下一 Gate 使用真實 workload 及 A/A。

## 結案判定
本地 handoff gate 可通過；產品 A–F 0/6 完整真實驗收，發行仍阻斷。重新檢查 evidence/VERIFY.txt、TODO.md。沒有外部發佈權限，不改遠端。依實際證據回報，不因掃描零報錯推論零缺陷。

## R02-P0 增補（2026-11-30）

| ID / severity | Source anchor | Finding / fix / proof |
|---|---|---|
| R02-01 P0 | `server.go` resume handler（約 721–733）、`reconcileAndPersist` | 已處於 `awaiting_permission` 且 Runtime 仍有 pending 時，resume 仍落入 timeline reconciliation，回 `running`。Reviewer 獨立重現。修復：pending 存在時 resume 提前回 awaiting，不做 timeline；reply 後重新列 pending，全部清空才轉移。RED `r6-r02-red.txt` → GREEN `r6-r02-green.txt`，`TestReviewerResumeKeepsPendingPermission`、多筆 permission 回覆通過。 |
| R02-02 P1 | `b0/B0_REPORT.md` 分母 | 原寫 13 assets / 10/10 OK；原始 log 與本機重新核對為 11 assets / 9/9 OK。保留原 log，另建 `b0/B0_EVIDENCE_CORRECTION.md`；API digest 11/11 MATCH、GPG 指紋逐字記錄。 |
| R02-03 P1 | `b0` iroh 分析 | 由 ELF `.dynamic`/`.dynsym` 精確解析得出 DT_NEEDED = libgcc_s.so.1/libm.so.6/libc.so.6/ld-linux-aarch64.so.1；JS chunk offset 62815 直接 require 該 node；真機是否載入仍 BLOCKED。 |

結案判定：共用核心定向修正完成，fresh verify/race/cover/vet/JS/build 全過；B0 真機仍 BLOCKED，不進入 B2/B3，等待 ChatGPT 獨立審核。

## R03-B0-DEVICE 增補（2026-11-30）

| ID / severity | Source anchor | Finding / fix / proof |
|---|---|---|
| R03-01 P0 | `server.go` permission reply handler（約 890–917） | R02 的修正仍先 `reconcileAndPersist` 再查剩餘 pending；timeline 若有 idle/succeeded，會在仍有第二筆 pending 時持久化 terminal。Reviewer 以兩個不同 Permission ID 独立重現 FAIL。修復：成功 reply 後先查 pending；有 pending 則提前回 awaiting_permission，不碰 timeline；無 pending 才 reconciliation；查詢失敗回 502「state uncertain」。RED `r7-r03-red.txt` → GREEN `r7-r03-green.txt`。 |
| R03-02 P1 | Reviewer 交付包 | `openpocket-r03-review-and-canonical.zip` SHA256 `8c447774…f6b6` 本機未找到；外部 ZIP/內部 SHA256SUMS/canonical 三文件未能讀取，未杜撰，列為待補（`docs/evidence/R03_DELTA.md`）。 |
| R03-03 P0 | 真機 | `adb devices` 無裝置、無 Termux。真機驗證 BLOCKED；未用 emulator 冒充、未重複下載、未換 Astreele/PRoot/其他版本。 |

C1 Direct Provider 僅產出 ADR 草案，未實作、未批准。

## R04-MOBILE 增補（2026-11-30）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R04-01 P0 | `SHA256SUMS`（R03） | R03 manifest 155 筆漏列 6 個 tracked files：`C1_DIRECT_PROVIDER_ADR.md`、`r03_test.go`、`docs/evidence/R03_DELTA.md`、`r7-r03-red/green/fresh-verify.txt`。修復：先 stage 全部合法檔再從 `git ls-files` 重建 manifest，排除 SHA256SUMS 自身、cache、dist、私鑰/token；比對 tracked 集合一致，161 筆。 |
| R04-02 P1 | `~/Downloads/openpocket-r04-canonical-handoff.zip` | 指定路徑不存在（SHA256 `2ff0cc65…6275`）；未掃描整機，未建立假 `docs/canonical/`，未杜撰 START_HERE/REVIEW/PROVENANCE/canonical 原文。待 Owner 提供。 |
| R04-03 P0 | 手機端路徑 | `adb devices` 無裝置、Termux 無；Owner 未批准 C1。兩條活動路徑皆未啟動，DEVICE_BLOCKED，未重建 APK/IPA。 |

核心凍結（Go Bridge / Journal v2 / 共用前端）維持不變；本輪只做交付規格與 manifest 收束。

## R05-ANDROC-STANDALONE 增補（2026-11-30）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R05-01 P0 | Androc 隔離來源 | 固定 commit `bd019298…`、MIT 主專案；`opencode.version=2.4.2`；但 fetch-opencode/fetch-runtime 無 SHA256 驗證 → 本輪自建 `RUNTIME_LOCK.json`。 |
| R05-02 P0 | OC APK v0.7.5 | GitHub API digest 與本機 hash 一致（`6c3c1f9d…637c9`）；v2 簽章可驗證、16 個 arm64 native libs、14 個 64-bit `.so` 全數 16KB aligned；官方 musl binary PT_INTERP 為 musl loader，主 binary 無 Spectra010s glibc iroh 風險。rootfs 仍 UNVERIFIED。 |
| R05-03 P0 | ARM64 emulator spike | OC APK 安裝與 Activity 啟動成功；bounded 90s 內未見 proot/opencode 程序，logcat 無 runtime 啟動標記；emulator 被 harness 600s timeout 終止 → INCONCLUSIVE，不宣稱通過或失敗。真機 DEVICE_BLOCKED。 |
| R05-04 P1 | 第三方信任／授權 | 簽章正確不等於 publisher identity 驗證；proot GPL-2.0、talloc LGPL-3.0、GCC runtime exception 需履行分發義務；未建立 Preview APK，故尚未觸發分發。 |

ADR 接受候選 B 為研究方向，但未授權 P1 整合；C1 仍為草案。

## R06-RUNTIME-HOST 增補（2026-12-01）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R06-01 P0 | R05 Runtime Spike | R05 未點擊「本機」，不能推論 Runtime 失敗。R06 讀取 `MobileFrontendActivity:78-80`、`ConnectScreen.kt:103`、`LocalServerService:52-60` 確認兩階段流程；checkpoint 觀察到 `libproot.so`(PID 4042) 與 `libopencode2_bin.so`(PID 4045) 以 `u0_a208` 啟動，修正 R05 解讀。明確點擊與 authenticated health 未捕獲 → 部分定位。 |
| R06-02 P0 | `RUNTIME_LOCK.json` | rootfs 固定資產 SHA256 `b8fd57b6…ad2b2`、48,836,824 bytes、7,409 entries 已核對；官方 tar.gz 與解包 ELF hash 分欄，修正舊文件混用。Publisher identity 仍不視為可信。 |
| R06-03 P0 | `experiments/android-runtime-host` | 最小 host probe 實際 build/lint/signature/ABI/16KB/zipalign 通過，狀態 PROBE_BUILD_VERIFIED；未安裝執行 Start/Health/Stop，未冒充 EMULATOR_VERIFIED 或產品。 |

真機仍 DEVICE_BLOCKED；R01–R06 既有核心問題不重開。

## R07-STANDALONE 增補（2026-12-01）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R07-01 P0 | `SBOM.json` / `HOST_PROBE_REPORT.md` / APK hash | R06 文件含 71 字符錯誤 SHA256；以 `shasum -a 256` 重新取得 R06 APK 真實摘要 `ca6d8099…305`（64 字符），修正文件；`RELEASE.txt` 本來正確。 |
| R07-02 P0 | R06 rootfs zst | R06 重打包實際是 `zstd(tar.xz)` 而非先解 XZ，Probe 回報 `Corrupted TAR archive.`；R07 改為 `xz -dc | zstd -19 -T0 -f`，摘要 `64941a3f…24a8`，tar entries 7,409。 |
| R07-03 P0 | R07 Probe dynamic | 30 筆 checkpoint：APK 安裝、Activity、UI、Prepare/Start 按鈕 tapping 成功；rootfs/Start 狀態 timeout，HTTP auth/health、Stop/Restart、Bridge 執行未捕獲。Emulator 被 harness timeout 終止。狀態 PROBE_BUILD_VERIFIED，不冒充 EMULATOR_*_VERIFIED。 |
| R07-04 P0 | Go Bridge | `CGO_ENABLED=0 GOOS=linux GOARCH=arm64` 實際產出 ELF `60267f85…afb`，封裝進 R07 Probe；未執行，BRIDGE_PACKAGED_NOT_EXECUTED。 |

成品不是 Standalone Preview；等待修復/rootfs 與動態驗收後再提交 Reviewer Gate。

## R09-STANDALONE-PREVIEW 增補（2026-12-01）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R09-01 P0 | `server.go` handler 尾端、`policy.go` | 舊 Bridge 僅綁 loopback + 檢查 `Origin`/`Host`，在 Android 上同機任一程序都能連 127.0.0.1 並自造 Origin → 不是存取控制。新增 `policy_local.go` 的 `protectLocal`，`/pocket*` 全走 HTTP Basic（realm `OpenPocket local`），憑證由 App 端 `SecureRandom` 產生、存 app-private prefs、只經環境變數傳給 Bridge。驗證：`BRIDGE_AUTH_MISSING` 401、`BRIDGE_AUTH_WRONG` 401、`BRIDGE_AUTH_VERIFIED` 200、`WORKBENCH_POST_UNAUTH` 401 / `_AUTH` 404。 |
| R09-02 P1 | `MainActivity.onDestroy()`（R08 前身） | 旋轉螢幕導致 Activity 重建 → `stopStandalone()` 無條件拆掉 Runtime。修正：`configChanges` + `isFinishing()` 守衛。驗證：旋轉後 `libopencode2_bin` 仍為 1、工作台仍在；BACK 後三 process 歸零、兩 port refused。 |
| R09-03 P1 | `mobile/android/app/build.gradle` | 舊產品 module 無 `useAndroidX` 與 androidTest 依賴，`connectedDebugAndroidTest` 無法建置。修正後 `assembleDebug`+`lintDebug`+`connectedDebugAndroidTest` 全綠（`tests=1 failures=0`）。 |
| R09-04 P2 | `.toolchain/r09-*` | 冷啟動 rootfs 解包 89.6 s，主因 `TAR_LINK_FALLBACK`（app-private fs 不允許 hardlink，退化複製 bytes）。記錄為觀察，未優化（不裁必要資產）。 |
| R09-05 NOTE | emulator | 舊 emulator 的 system_server 反覆 `FATAL EXCEPTION` 並失去 `activity`/`input`/`meminfo` service，需 cold boot 重啟；記錄為 infra 事件，未歸因於產品程式。 |

未做：Journal turn-level（需推論授權）、真機 `DEVICE_BLOCKED`、16 KB page 實跑 `NOT_RUN`。不標 `LIVE_PROVIDER_VERIFIED` 或 `RELEASE_READY`。

## R10-INTERNAL-ALPHA 增補（2026-12-01）

| ID / severity | Source anchor | Finding / proof |
|---|---|---|
| R10-01 P2 | `StandalonePreviewE2ETest.java` | 原 `WORKBENCH_POST_AUTH` 對不存在 session 回 404，不能證明有效資料操作。補三 checkpoints：`WORKBENCH_POST_NOINFER HTTP 503`（admission 前拒絕、無推論）、`TASKS_AFTER_POST` journal 真實寫入 `state=failed`、`WORKBENCH_POST_REAL HTTP 200 {"reused":true,"state":"failed"}`（registered POST 完成 200/schema/persisted state）。RED 根因是 session 鎖（測試情境），非產品缺陷。commit `dbf15e4`。 |
| R10-02 NOTE | emulator | 依既有 long-lived emulator 動態操作，Launcher→工作台五 tab、旋轉/背景/前景/BACK、效能量測皆完成；未修改產品碼因此沿用 R09 APK，不複製改名。 |
| R10-03 BLOCKED | Provider/Device/16KB | LIVE turn、真機、16 KB page runtime、Connected 遠端、第三方授權皆未授權或無環境，保留 BLOCKED/NOT_RUN，不冒充 PASS。 |
