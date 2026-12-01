# R2 change ledger

R1 import baseline `7824b87`; history preserved. R2 is local engineering closure, not a product release.

| Changed paths | Scope |
|---|---|
| main.go, router.go, runtime.go, server.go, policy.go | Separate startup, model selection, transport, HTTP/session, private access; remove r1.go; preserve single Go package. |
| closure_test.go, policy_test.go, main_test.go | Red/green JSON and registry regressions, price/route equivalence, response size, no replay on HTTP errors; retain old tests. |
| web/app.js, web/index.html | Wait for status, explicit unknown state, bounded preview history/files, poll failure pause/resume, attachment lifetime, no fake output. |
| tests/browser_smoke.py | DOM interactions; generated screenshots now dist only. |
| scripts/verify.sh, .github/workflows/verify.yml, .gitignore | Single local verification entry, PR/manual CI, concurrency; no remote CI execution. |
| AGENTS.md, TODO.md, PROMPT.md, README.md, docs/ | Canonical specs/research/review/architecture/receipts; superseded R1 documents and screenshots remain accessible via Git history. |

No global cache cleanup, no dependencies added, no runtime bundle, no remote changes. No Rust port: synthetic hotspot fixed in Go; no full-app speed claim.

## Gate A1（2026-11-29）

| Changed paths | Scope |
|---|---|
| `TODO.md`, `docs/evidence/GATE-A1.md` | A1 標記完成並附完整證據：Runtime v2.4.2/SHA256、官方來源、免費模型 synthetic prompt、cost=0 診斷、環境與阻斷。 |
| `docs/ARCHITECTURE.md` | 新增 A1 全域資料流／依賴前後／里程碑三張 Mermaid 圖與邊界說明。 |
| `docs/evidence/r2-a1-models.txt`, `r2-a1-synthetic.txt`, `r2-a1-stats.json`, `r2-a1-official-docs.md` | 原始模型目錄、synthetic 回應、真實 provider/model/cost 讀數、官方文件與授權摘錄。 |
| `docs/evidence/r2-local-verify-20261129.txt`, `r2-local-race-20261129.txt`, `r2-local-cover-20261129.txt` | 本機 Go 1.23.2 的 fresh verify/race/coverage 回執。 |
| `.gitignore` | 排除 repo-local 工具鏈 `.toolchain/` 與 A1 隔離工作區 `.gate-a1/`；未改全域環境。 |

Go/Web/Mobile 原始碼未變動；沒有 Runtime 封包、沒有付費切換、沒有遠端操作。

## Gate A2（2026-11-29）

| Changed paths | Scope |
|---|---|
| `runtime.go` | 移除猜測 catalog schema 分支；`models()` 只接受真實 `data[]`；`create()` 送 `location.directory`／`agent`／`model{id,providerID}` 且只認 `data.id`；`Message` 補 `finish`／`error`／`outcome` 語意。 |
| `server.go` | `/pocket/messages` 回傳真實 outcome；`/pocket/stop` 回傳 Runtime 的 `interrupted` 確認，不宣稱已停止。 |
| `main.go` | live 模式要求 `POCKET_RUNTIME_WORKSPACE` 且必須位於目前 repo 內，避免 session 落到家目錄或其他專案。 |
| `web/app.js` | 補最小 assistant error 顯示（真實契約欄位，無假進度）。 |
| `a2_contract_test.go` | RED→GREEN：catalog 嚴格 schema、location、data.id、失敗 outcome/error、interrupt 確認、timeout/斷線 fixture 不重送。 |
| 既有 `*_test.go` | fixture 的 session create 回執改為真實 `data.id` 形狀。 |
| `docs/evidence/r2-a2-*` | 真實 API 契約回執（已遮罩憑證）、Bridge E2E、效能對照、fresh verify。 |

未新增第三方依賴；未初始化 Git；未改遠端；未使用付費模型。

## Gate A2.1（2026-11-30）

| Changed paths | Scope |
|---|---|
| `router.go` | `numericZero` + `zeroCache` 要求 `cache.read` 與 `cache.write` 皆存在且為 0；缺欄位/null/未知價格停止。 |
| `main.go` | 新增 `resolveWorkspace`：EvalSymlinks + Rel 拒絕 symlink 越界與無效 workspace；路徑邊界不宣稱等同 sandbox。 |
| `runtime.go` | `Admission` 真實 response fixture 解析；prompt 回傳 admission 身分並驗證 id/sessionID/delivery。 |
| `server.go` | 保存 admission ID 給 A3 關聯；interrupt ack 必須有合法 `interrupted` 布林；admitted 不等於成功。 |
| `a2_1_test.go` | RED→GREEN：R05/R06/R07/R08 與隔離 HTTP fixture 重現 Reviewer 案例。 |
| 既有 `*_test.go` | prompt fixture 改為真實 admission 回執。 |
| `docs/evidence/r2-a2-*-sanitized.json`, `r2-a2-contract/` | 最小化為本次 synthetic session 的必要診斷欄位；移除無關 session 標題/位置、baseURL/憑證。 |
| `docs/evidence/GATE-A2.1.md`, `r2-a2.1-*` | 精簡交接回執、RED/GREEN、fresh verify、真實 synthetic 關聯。 |

Runtime 仍為 v2.4.2，未升級、未新增常駐服務、未改寫 history、未推遠端。

## Gate A3（2026-11-30）

| Changed paths | Scope |
|---|---|
| `main.go` | 新增 `resolveRepoRoot`：live 強制 `POCKET_REPO_ROOT`、EvalSymlinks 規範化；Runtime 增加 `Repo`/`Journal` 欄位。 |
| `runtime.go` | `promptWithID` 使用呼叫端提供的訊息 id（v2.4.2 冪等契約）；`create`/`verifySessionLocation` 核對真實 location；抽出 `convertMessages` 供分頁共用。 |
| `journal.go` | 新增版本化 JSON 快照、原子替換、mutex、寫入失敗回滾、毀損明確 fail-closed；無第三方依賴。 |
| `recovery.go` | 新增真實 cursor 分頁（只帶 `cursor`）與 `reconcileTimeline`（只接受 admission 之後的 idle）。 |
| `server.go` | `/pocket/tasks`、`/pocket/resume`；send/stop/messages 全接入 journal；clientRequestID 冪等與 payload 衝突 409；重啟還原 session。 |
| `web/app.js` | 任務列表讀取持久化資料、刷新對帳、真實 `running/unknown/awaiting_permission/stop_requested`、停止請求與終態分離；無假進度或假回覆。 |
| `a3_*_test.go`、`journal_test.go`、`recovery_test.go` | RED→GREEN：契約、journal、cursor、crash window、103 筆分頁、並行、resume、caller id。 |
| `tests/browser_a3.py`、`tests/browser_smoke.py` | 真實瀏覽器 + 真實 Bridge + fixture Runtime 的刷新恢復；既有 DOM ftest 加上非同步等待。 |
| `docs/evidence/GATE-A3.md`、`r3-a3-*` | 交接回執、RED/GREEN、fresh verify、最小真實 synthetic、permission BLOCKED 探測。 |

未引入 SQLite／第三方依賴、未升級 Runtime、未改寫 history、未推遠端。Permission/form 真雙向測試 BLOCKED。

## Gate A3 Closure（2026-11-30）

| Changed paths | Scope |
|---|---|
| `journal.go` | schemaVersion 2：Tasks（taskID）／Requests（requestID）／Active（session→requestID）；v1 明確遷移；`validTransition`；`journalDirSync` 注入點與 rename 後一致性。 |
| `runtime.go` / `recovery.go` | prompt 前持久化 expected admission；回傳 id 核對；`findAdmission`；cursor 停止條件只看 admission。 |
| `server.go` | 多輪 send/taskID/turn；Active 明確查找；admission recovery；terminal 不倒退；journal 錯誤明確回報；`/pocket/debug`；`/pocket/permissions` 與 `/pocket/permission/reply`（approve→once、deny→reject）。 |
| `web/app.js` | 每輪新 requestID、Task/Turn 關聯、只依 task state 判定終態、權限卡 approve/deny、resume 傳 requestID。 |
| `a3_closure_test.go`、`a3_permission_test.go` | Reviewer R01–R06 反例 RED→GREEN、v1 遷移、dir-sync 故障注入、permission 端點。 |
| `tests/browser_a3.py`、`tests/journal_longcycle.py` | 三輪＋刷新＋unknown resume；12 輪 journal/RSS/FD/goroutine 基線。 |
| `docs/evidence/GATE-A3-CLOSURE.md`、`r3-a3-closure-*` | 交接回執、RED/GREEN、fresh verify、真實 synthetic、permission BLOCKED 證據、長週期基線。 |

Permission/form 真雙向仍 BLOCKED；NOT RUN：Fast-Anything / OpenCodeReview。

## A3 Final Closure（2026-11-30）

| Changed paths | Scope |
|---|---|
| `server.go` | Send 順序改為冪等→Session 解析/鎖定→pending 檢查→reserve；`refreshSession` 以 Journal Request 同步 in-memory 狀態；`repairDanglingPrepared` 明確標記舊 prepared 為 failed；移除所有 `_ = setTaskState` 忽略；permission pending 納入 messages/resume 對帳；reply 綁定 Session/request 且只接受 once/reject。 |
| `a3_final_test.go` | 兩項獨立 restart regression（succeeded 後重啟、502 resume 後重啟）與 permission pending→approve→succeeded 驗證。 |
| `docs/evidence/GATE-A3-FINAL.md`、`r3-a3-final-*` | 最終回執、RED/GREEN、fresh verify；長週期基線重跑。 |

Journal v2 schema 未變；未加 SQLite／第三方依賴；Permission 真雙向仍 BLOCKED。

## Gate A4（2026-11-30）

| Changed paths | Scope |
|---|---|
| `server.go` | permission list/reply 加入 Journal Session + workspace ownership gate；Request ID 唯一性與 payload conflict 移入 `store.update` 交易並以 value copy 避免 pointer race。 |
| `web/app.js` | `replyPermission` 使用 reply 回傳狀態＋既有 resume/messages 對帳，移除硬寫 running。 |
| `a4_test.go` | 三項 Reviewer 反例 RED→GREEN（foreign session、24 並行相同 reqID、拒絕後無 prepared）。 |
| `a3_permission_test.go` | 補上 owned session 種子與 message fixture，配合所有權檢查。 |
| `docs/evidence/GATE-A4.md`、`r4-a4-*` | A4 回執、RED/GREEN、fresh verify、真實 runtime 驗收與 cross-build 狀態。 |

五平台 cross-build 成功（darwin/arm64 實際執行，其餘 NOT RUN）；Permission 真雙向仍 BLOCKED，交 Owner 裁決。

## Gate B1（2026-11-30）

| Changed paths | Scope |
|---|---|
| `server.go` | `/pocket/messages` 依真實 pending permission 決定 awaiting/running/terminal；permission list/reply 加入 Runtime session location 核對；`refreshSessionLocked` 消除未持鎖寫入。 |
| `web/app.js` | `replyPermission` 使用真實回傳狀態並恢復既有單一 polling loop，移除硬寫 running。 |
| `b1_test.go` | RED→GREEN：approve 後狀態不倒退、Runtime location 不符拒絕、並行 messages/reply 無 race。 |
| `a3_permission_test.go`、`a4_test.go` | 補 owned session 與 session.get fixture，配合新增所有權檢查。 |
| `mobile/android/gradle/`、`gradlew`、`gradlew.bat`、`app/build.gradle` | 正式 Gradle 8.9 wrapper（distributionSha256Sum）、project-local debug signing config，無新 UI 框架。 |
| `docs/evidence/GATE-B1.md`、`r5-b1-*`、`b1-emulator.txt`、`screenshots/` | B1 回執、RED/GREEN、fresh verify、emulator/APK/signature 證據。 |

真實 Permission、私人 HTTPS handshake、SAF 完整流程與實機仍 BLOCKED；未加第三方依賴、未改全域 Java/Gradle 設定。

## OPENPOCKET-R02-P0（2026-11-30）

| Changed paths | Scope |
|---|---|
| `server.go` | `resume` 在仍有 pending permission 時提前回 `awaiting_permission`，不再落入 timeline reconciliation；permission reply 後重新檢查剩餘 pending，全部清空才依 Runtime 事件轉移；terminal 不被覆蓋。 |
| `r02_test.go` | RED→GREEN：Reviewer `TestReviewerResumeKeepsPendingPermission` 等價重現、多筆 permission 逐筆回覆、resume 重複讀取與終態。 |
| `AGENTS.md` | 更新 Mobile First 現況；continuity 三文件標為待補、不杜撰。 |
| `TODO.md` / `docs/ARCHITECTURE.md` / `docs/CHANGELOG.md` / `docs/REVIEW.md` / `docs/evidence/VERIFY.txt` | R02 狀態、三張 Mermaid、證據與限制同步。 |
| `b0/B0_EVIDENCE_CORRECTION.md` | B0 分母更正（11 assets、9/9 SHA256SUMS）、完整 SHA256SUMS、GPG 指紋、iroh ELF dynamic/dynsym 與 JS require 路徑精確分析；原始 log 未修改。 |

未重做 A1–A4、未另開 Builder、未改 Journal v2／Go stdlib／vanilla JS／Material 1／OpenCode v2.4.2；真機仍 BLOCKED。

## OPENPOCKET-R03-B0-DEVICE（2026-11-30）

| Changed paths | Scope |
|---|---|
| `server.go` | permission reply 成功後先查剩餘 pending；仍有 pending 維持 awaiting_permission 且不碰 timeline；全部清空才 reconciliation；pending 查詢失敗回 502「state uncertain」且不寫 terminal。 |
| `r03_test.go` | 兩個不同 Permission ID 的 approve/deny、剩餘 pending + idle/succeeded、全部清空、查詢失敗、重複讀取與終態不倒退。 |
| `AGENTS.md` / `TODO.md` / `docs/ARCHITECTURE.md` / `docs/CHANGELOG.md` / `docs/REVIEW.md` / `docs/evidence/VERIFY.txt` | R03 產品方向、delta、三張 Mermaid 與證據同步。 |
| `docs/evidence/R03_DELTA.md` / `docs/evidence/r7-r03-*` | Reviewer 包缺失、canonical 待補、RED/GREEN/fresh verify。 |
| `C1_DIRECT_PROVIDER_ADR.md` | 研究草案，非正式批准、不實作。 |

Reviewer ZIP 與 Android 真機皆未取得，如實標記；未新增 closure gate、未換 Runtime 版本、未 push。

## OPENPOCKET-R04-MOBILE（2026-11-30）

| Changed paths | Scope |
|---|---|
| `AGENTS.md` | 統一三種執行模式（Android Standalone / Direct Provider / Connected Remote），移除 iOS Connected-only 限制；明確本機/遠端/不依賴 home server/完全離線邊界。 |
| `TODO.md` / `docs/ARCHITECTURE.md` / `docs/CHANGELOG.md` / `docs/REVIEW.md` / `docs/evidence/VERIFY.txt` / `docs/TREE.txt` / `SHA256SUMS` | R04 狀態、三張 Mermaid、manifest 修正與驗證同步。 |
| `docs/evidence/R04_INPUT_STATUS.md` | canonical handoff ZIP 缺失、真機與 C1 授權缺失如實記錄；未建立假 canonical 文件。 |

Manifest：先 stage 全部合法交付檔，再由 tracked set 重新產生 SHA256SUMS；排除 SHA256SUMS 自身、cache、dist、私鑰與 token；路徑集合比對一致。未重建 APK／IPA。

## OPENPOCKET-R05-ANDROC-STANDALONE（2026-11-30）

| Changed paths | Scope |
|---|---|
| `ANDROC_REFERENCE_MAP.md` | 固定 commit `bd019298…` 的隔離原始碼研究、呼叫關係、KEEP/REUSE/ADAPT/REJECT、授權與驗證現況。 |
| `ADR_ANDROID_STANDALONE_RUNTIME.md` | 候選 B（PRoot + Alpine musl + 官方 OpenCode 2.4.2）僅供研究；A/D/C 取捨、風險、回退與重評條件。 |
| `RUNTIME_LOCK.json` / `SBOM.json` / `THIRD_PARTY_NOTICES.md` | 固定版本、URL、SHA256、大小與信任狀態；rootfs UNVERIFIED；GPL/LGPL 義務如實記錄。 |
| `docs/evidence/R05_RUNTIME_SPIKE.md`、`r9-r05-*`、`screenshots/r05-*` | OC APK hash/signature/ABI/16KB 驗證、emulator 安裝與 Activity 啟動、Runtime 未觀察到的 bounded 證據。 |
| `AGENTS.md` / `TODO.md` / `docs/ARCHITECTURE.md` / `docs/CHANGELOG.md` / `docs/REVIEW.md` / `docs/evidence/VERIFY.txt` | R05 狀態、五組 Mermaid、驗證與阻斷同步。 |

未建立 Standalone Preview APK、未替換 OpenCode 版本、未使用 root/SELinux/W^X 例外、未 push。

## OPENPOCKET-R06-RUNTIME-HOST（2026-12-01）

| Changed paths | Scope |
|---|---|
| `RUNTIME_LOCK.json` / `SBOM.json` / `THIRD_PARTY_NOTICES.md` | 補 rootfs 固定 SHA256/bytes/tar entries、tar.gz 與解包 ELF 分欄、zstd 重打包摘要、Probe 实验依赖。 |
| `experiments/android-runtime-host/**` | 新增最小 Android ARM64 Runtime Host Probe（版本/Prepare/Start/Health/Stop），真實 native libs/rootfs，loopback-only，無 root/exported provider/自動更新。 |
| `docs/evidence/R06_RUNTIME_DIAGNOSIS.md`、`R06_CHECKPOINTS.json`、`HOST_PROBE_REPORT.md`、`r6-*` | 20+ checkpoint、proot/opencode 程序觀察、Probe build/lint/signature/ABI/16KB/zipalign 證據。 |
| `ADR_ANDROID_STANDALONE_RUNTIME.md`、`AGENTS.md`、`TODO.md`、`docs/ARCHITECTURE.md`、`docs/CHANGELOG.md`、`docs/REVIEW.md`、`docs/evidence/VERIFY.txt` | R06 delta、狀態圖與限制同步。 |
| `dist/r06/openpocket-r06-runtime-probe-arm64-debug.apk` | 實際 signed debug probe APK，明確不是產品 APK。 |

Probe 狀態 PROBE_BUILD_VERIFIED；未在 emulator/真機完成 Start/Health/Stop，真機 DEVICE_BLOCKED。

## OPENPOCKET-R07-STANDALONE（2026-12-01）

| Changed paths | Scope |
|---|---|
| `experiments/android-runtime-host/**` | 修正 rootfs 重打包；新增 Go Bridge ELF 封裝與 Start Bridge / Bridge Health / Stop Bridge；重新 assembled R07 Probe APK。 |
| `RUNTIME_LOCK.json` / `SBOM.json` / `APK_SIZE_BREAKDOWN.json` / `THIRD_PARTY_NOTICES.md` | 修正 R06 錯誤的 zst 摘要與 Probe APK 摘要字串；記錄 R07 APK、Go Bridge、rootfs 鎖與 APK 成份分解。 |
| `BRIDGE_ANDROID_REPORT.md` / `R07_CHECKPOINTS.json` / `docs/evidence/HOST_PROBE_REPORT.md` | 同機 Bridge 合約與建置、30 筆 checkpoint、動態阻斷與最後成功點。 |
| `AGENTS.md` / `TODO.md` / `docs/ARCHITECTURE.md` / `docs/CHANGELOG.md` / `docs/REVIEW.md` / `docs/evidence/VERIFY.txt` | R07 狀態、三張 Mermaid、RED/阻斷同步。 |

動態驗收未完成；狀態 PROBE_BUILD_VERIFIED / BRIDGE_PACKAGED_NOT_EXECUTED / DEVICE_BLOCKED。未 push、未 merge、未改產品核心。

## OPENPOCKET-R09-ANDROID-STANDALONE-PREVIEW（2026-12-01）

| Changed paths | Scope |
|---|---|
| `policy_local.go` / `policy_local_test.go` / `main.go` | 新增本機認證模式：`POCKET_LOCAL_AUTH=required` + `POCKET_LOCAL_PASSWORD`（≥24）→ `/pocket*` 全部 HTTP Basic，realm `OpenPocket local`；靜態外殼公開；與 private-HTTPS 模式互斥；未設定時桌面行為位元不變。13 個測試 RED→GREEN。 |
| `mobile/android/**` | 正式產品整合：`app.openpocket.client.runtime.OpenPocketRuntime`（由 Probe 轉換）、`MainActivity` 改為模式選擇 + 啟動序列 + 工作台 WebView + 原生 HTTP 認證；`extractNativeLibs=true`、arm64 abiFilter、`network_security_config`、`configChanges`；`StandalonePreviewE2ETest`。 |
| `.toolchain/r09-bridge/libopenpocket_bridge.so` | 重建 ARM64 Bridge（含本機認證）：`78e4c4d1…400a`、6,422,663 B、static aarch64。舊 `60267f85…` 禁止再封裝。 |
| `RUNTIME_LOCK.json` / `SBOM.json` / `APK_SIZE_BREAKDOWN.json` | 記錄 R09 bridge、產品 APK、成份分解與不變的 locked assets。 |
| `R09_CHECKPOINTS.json` / `docs/evidence/R09_STANDALONE_REPORT.md` / `RESUME.md` / `TODO.md` | 28 筆 checkpoint、完整技術報告、恢復點與 R09 進度區段。 |
| `dist/r09/**` | `openpocket-r09-standalone-preview-arm64-debug.apk`、source.zip、bundle、review-delivery.zip、RELEASE.txt。 |

19 個 E2E checkpoint 全 PASS；本機認證（401 + 專屬 realm）、工作台 POST 認證、Session 重啟持久化、旋轉不拆 Runtime 均經實機驗證。
未做：Journal turn-level（需推論）、真機、16 KB page 實跑、Connected 遠端密碼動態回歸。
狀態 `ANDROID_STANDALONE_PREVIEW_REVIEW_PENDING` / `DEVICE_BLOCKED`。未 push、未 merge、未改 Journal schema、未改 Permission FSM。

## R10 Android Internal Alpha（2026-12-01）

| Changed paths | Scope |
|---|---|
| `mobile/android/app/src/androidTest/java/app/openpocket/client/StandalonePreviewE2ETest.java` | 新增三个 checkpoint：真實 journal-backed POST（503 → journal failed → 200 reused），無推論；RED 根因 session 鎖為測試情境，GREEN commit `dbf15e4`。 |
| `R10_CHECKPOINTS.json`、`docs/evidence/R10_INTERNAL_ALPHA_REPORT.md`、`TODO.md`、`RESUME.md` | 42 checkpoint（35 PASS / 3 NOT_RUN / 3 BLOCKED / 1 INFRA_NOTE）；如實記錄 PROVIDER_BLOCKED / DEVICE_BLOCKED / CONNECTED_INFRA_BLOCKED / 16KB_RUNTIME_NOT_RUN。 |
| 其餘產品碼 / Go / Runtime assets / Gradle | 本輪**未修改**；沿用 R09 APK `1ceec623…59e5`，不複製改名。 |
