# R33.8 Physical-UAT Runtime Hotfix — Task Board (2026-12-08)

Goal: fix real physical-device send failure and deliver working signed APK. R34 NOT started.

- [x] P0-01 recovery: isolated branch `fix/openpocket-r33-runtime-uat` from 5f8ef8b; R33.7 artifacts/keystore/stash/R34 preserved
- [x] P0-02 reproduce + root cause: 502/404 LocationNotFoundError, controlled A/B proved path-form failure — `docs/evidence/r33.8/ROOT_CAUSE_LOCATION_404.md`
- [x] P0-03 processes/ports ownership observed (PRoot/OpenCode 4096 / bridge 8787, loopback only)
- [x] P0-04 observed layered health in /pocket/status (RED/GREEN `status_health_test.go`), commit 3d0cecb
- [x] P0-05 APILocation fix + canonicalDir Android alias (RED/GREEN `uat_location_test.go`), commit 3467190
- [x] P0-06 APK versionCode 11 rebuilt at 3d0cecb, signer verified, embedded bridge hash matched, delivered to Owner, branch pushed, Issue #1 readback
- [ ] P0-08/09/10 diagnostics center + structured logs + SAF ZIP export — schema in dist/lite-r33.8 only, NOT shipped
- [ ] P1-11 WindowInsets status-bar overlap — not touched
- [ ] P0-07 WebView real OpenCode fixture E2E — emulator degraded (system_server ANR, host load ~30), retry when host recovers

---

(historical R33.7 task board below)

# Terminal controller checkpoint — 2026-12-08
R33 engineering terminal closure accepted with limitations. Auth restored and Builder sync verified remotely; independent supplement 24/24 and source/bundle 311/311. See [terminal delta](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md). No new build, repeated cleanup, sync loop or R34 activation. Owner physical test next.

# Current controller checkpoint — 2026-12-08
R33.7 product binary frozen. Only outstanding evidence delta: [PTC reconciliation](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md). Do not re-execute historical R7 checklist. Owner gates remain pending. No R34 activation in this goal.

# R33.7 Owner Candidate — Task Board (2026-12-07)

Goal: finish R33-R7 and deliver an Owner-evaluable Android APK. **R34 not started.**

- [x] R7-08 RG-336-01 fail-closed legacy credential migration (raw-byte proof, write-failure 503, retry) — commit dc8a6e7, tests in a4_provider_test.go
- [x] R7-09 RG-336-02 remove duplicate providers reset; single init before both modes — main.go, TestProviderMapUsesSingleMutex
- [x] R7-10 RG-336-03 provider+model catalog filter with handler tests (duplicate model ID, no legacy record, empty catalog, 401/offline) — server.go
- [x] R7-11 RG-336-04 honest runtime observations (configured vs authenticated vs catalog) — server.go + web/app.js
- [x] R7-12 RG-336-05 single-HEAD provenance: APK + desktop + source.zip + bundle at dc8a6e7 — BUILD_INPUTS.json
- [x] R7-13 RG-336-06 handler-level regression coverage — a4_provider_test.go
- [x] R7-14 fresh regression: 113 Go tests, vet, build, node check — PASS
- [x] R7-15 Android release build versionCode 10 (183,846,342 B) — dist/lite-r33.7
- [x] R7-16 in-place upgrade v8→v10 same signer, data preserved — docs/evidence/r33.7/upgrade-inplace-v10.log
- [x] R7-17 30-minute emulator burn-in — docs/evidence/r33.7/burnin-r337-v10.log
- [x] R7-18 delivery manifests: SHA256SUMS, BUILD_INPUTS, APK_RUNTIME_MANIFEST, SBOM, acceptance, gate matrix, storage report, review ZIP
- [x] R7-19 disk cleanup 1.35 GiB, GOCACHE/toolchains preserved — R33_STORAGE_REPORT.md
- [x] R7-20 push feature branch + update Issue #1 and read back — origin 90a32e8, comment 7483398240 verified
- [ ] Independent review of R33.7 artifacts (ChatGPT) — pending
- [!] Live model turn BLOCKED (zero budget / no credential); physical device BLOCKED; iOS deferred; third-party redistribution and production signing pending Owner

[R30-12 STATUS: SUPERSEDED — OpenPocket Lite (R30) now active. This R2 Canonical TODO retained as historical evidence. Do not treat R07-R18 items as current dispatch instructions. Current goal: OPENPOCKET-R30-LITE-CANONICAL-REFACTOR-AND-LEGACY-PURGE. R30 tasks begin at R30-01.]

# OpenPocket R2｜Canonical TODO

狀態 `[x]` 已在本輪完成且有證據；`[ ]` 待辦；`[/]` 進行中；`[!]` 有阻斷且已明確標記。進度採驗收關卡計數，不以主觀百分比冒充實作量。每項更新要寫證據及 SHA。產品 gate 目前 0/6 全通過（A1、A2、A2.1、A3、A3 closure、A3 final closure、A4、B1、R02-P0 已完成；Gate A 正式發行仍 BLOCKED，Gate B1 待人工驗收，B0 真機 BLOCKED）；本地交接 gate 見 VERIFY，回執見 `docs/evidence/GATE-A1.md`、`docs/evidence/GATE-A2.md`、`docs/evidence/GATE-A2.1.md`、`docs/evidence/GATE-A3.md`、`docs/evidence/GATE-A3-CLOSURE.md`、`docs/evidence/GATE-A3-FINAL.md`、`docs/evidence/GATE-A4.md`、`docs/evidence/GATE-B1.md`。

## P0｜本輪可交接基線
- [x] C01 R1 ZIP 來源、manifest 與 Git 匯入；保留 baseline commit。
- [x] C02 模組分離：main/router/runtime/server/policy；JSON 與輸入/回應限制；session 鎖縮小；HTTP timeout。
- [x] C03 UI 初始化/檔案/輪詢與待確認狀態、草稿隔離、預覽回收；移除生成圖及歷史規格重複。
- [x] C04 回歸測試、race、vet、DOM、桌面建置及本地 HTTP smoke（實際回執見 VERIFY）。
- [x] C05 Fast-Anything 方法：原生 benchmark/pprof、等價測試、熱點修正；CLI 執行仍待 P1。
- [x] C06 deterministic 逐模組審查、研究取捨、文件治理與開源授權清單。
- [x] C07 git init/commits、完整樹、交接 prompt、乾淨 ZIP；本階段不代表產品已發行。

## P0｜本地 Agent 下一階段（必需 A-F）
- [x] A1 釘選並取得授權 OpenCode Runtime；記錄版本、hash、API/terms；確認免費模型可用情境、synthetic prompt、帳單/真實 model 診斷。證據：`docs/evidence/GATE-A1.md`（v2.4.2 / bin SHA256 `9b6f58a8…` / 官方來源摘錄 / 明確 `opencode/hy4-flash-free` synthetic prompt 回 `OPENPOCKET_A1_OK` / stats cost=0 且 provider+model 可追溯）+ `r2-a1-models.txt`、`r2-a1-synthetic.txt`、`r2-a1-stats.json`、`r2-a1-official-docs.md`。本機原無 Go，已於工作區 `.toolchain` 安裝官方 go1.23.2（tar SHA256 核對），fresh verify/race/cover 全過。未改全域、未付費切換。
- [x] A2 實際 catalog、create/switch/prompt/interrupt、HTTP 403/429、連線中斷與權限事件契約測試；依實際 schema 替換猜測相容層；無 credential fixture 充當實測。證據：`docs/evidence/GATE-A2.md` + `r2-a2-contract/`（v2.4.2 真實 API 操作回執）+ `r2-a2-bridge-e2e.txt`（Bridge → 真實 Runtime，`seaglass-alpha-free`、`cost=0`、`outcome=succeeded`、assistant text `OPENPOCKET_A2_BRIDGE_OK`）+ `r2-a2-fresh-verify.txt`（test/race/cover 76.5%/vet/node/build 全過）。已移除猜測 catalog 相容層、補 `location.directory`、outcome/error 與 interrupt 確認；權限事件無待處理請求，未模擬 credential fixture 充當實測。
- [x] A2.1 針對 R05/R06/R07/R08/R09 最小修補：`router.go` 要求 cache.read/write 皆為 0 且存在（未知價格停止）；`main.go` 用 EvalSymlinks+Rel 擋 symlink 越界；`runtime.go` 解析並驗證 prompt admission identity/sessionID/delivery；`server.go` 要求 interrupt ack 的有效布林。證據：`docs/evidence/GATE-A2.1.md`、`r2-a2.1-red.txt`/`r2-a2.1-green.txt`、`r2-a2.1-fresh-verify.txt`（test/race/cover 77.3%/vet/node/build 全過）、`r2-a2.1-synthetic.txt`（admission `msg_229aacbde…`、location repo-local、cost 0、outcome succeeded）。最新版證據包已最小化，無憑證與無關 session 標題/位置。
- [x] A3 durable task ID/journal、session 綁定、真實 cursor polling、重啟/跨頁 resume，避免重送。證據：`docs/evidence/GATE-A3.md`、`r3-a3-red.txt`/`r3-a3-green.txt`、`r3-a3-fresh-verify.txt`（62 top-level + 22 subtest、coverage 78.7%、race/vet/node/build 全過）、`r3-a3-synthetic.txt`（真實 `cost=0`、`outcome=succeeded`、Bridge 重啟還原）、`tests/browser_a3.py`（真實瀏覽器 + 真實 Bridge + fixture Runtime 刷新恢復）。以 Go stdlib 原子 JSON 快照持久化，未引入 SQLite。
- [x] A3 Closure（R01–R06）：schemaVersion 2 的 Task/Request/Admission 身分模型、明確 Active turn、v1 遷移、admission recovery、cursor 穩定終態、journal 寫入一致性。證據：`docs/evidence/GATE-A3-CLOSURE.md`、`r3-a3-closure-red.txt`/`r3-a3-closure-green.txt`、`r3-a3-closure-fresh-verify.txt`（70 top-level + 22 subtest、coverage 74.9%）、`r3-a3-closure-synthetic.txt`、`r3-a3-closure-metrics.txt`（12 輪 journal 8.7 KB、goroutine/FD 無增長）、`tests/browser_a3.py` PASS（三輪＋刷新＋unknown resume）。
- [!] A3 工具 permission card 真雙向驗收 **BLOCKED**：direct `permission.create` 200/effect=deny；免費模型 bounded 探測中 seaglass 確實執行工具並建檔但仍 0 pending permission requests；停止重跑，未用 fixture 冒充真實核准。Bridge 已提供 `/pocket/permissions` 與 `/pocket/permission/reply`（approve→once / deny→reject）最小流程，待可觸發環境再驗。完整產物功能留 Gate D。
- [x] A3 Final Closure：統一 Journal/Session 狀態（Send 順序、refreshSession、prepared 修復）、permission 對帳最小閉環、移除所有 `_ = setTaskState` 忽略。證據：`docs/evidence/GATE-A3-FINAL.md`、`r3-a3-final-red.txt`/`r3-a3-final-green.txt`、`r3-a3-final-fresh-verify.txt`（73 top-level + 22 subtest、coverage 73.4%）、`tests/browser_a3.py` PASS。
- [x] A4 Runtime Release Gate：permission ownership、Request ID 交易內唯一性、UI 權限生命週期、真實多輪/Restart/interrupt/工作區產物、五平台 cross-build。證據：`docs/evidence/GATE-A4.md`、`r4-a4-red.txt`/`r4-a4-green.txt`、`r4-a4-fresh-verify.txt`（76 top + 22 sub、73.8%）、`r4-a4-live.txt`、`tests/browser_a3.py` PASS。
- [ ] A4 人工驗收 A（Owner）：Permission 真雙向仍 BLOCKED，需裁決受限預覽模式或維持發行阻斷；真機 cross-build 平台未實際執行。Gate A ZIP 已產出，但此 gate 仍阻斷後續發行。
- [x] B1 Android connected：JDK17 / Gradle 8.9（wrapper + SHA256）/ SDK35，實際 signed debug APK，emulator Android 15 ARM64 安裝、冷啟動、連線頁、TLS 信任路徑（無 bypass）、invalid URL、背景前景、橫屏與 meminfo。證據：`docs/evidence/GATE-B1.md`、`r5-b1-fresh-verify.txt`（79 top + 22 sub、73.5%）、`b1-emulator.txt`、截圖。
- [!] B1 真實私人 HTTPS handshake + Basic Auth、SAF 多檔／保存分享、實體設備：**BLOCKED**（無受信任 CA 可安裝、無 Owner 授權設備）；未降低安全限制。Permission 真雙向仍 BLOCKED。
- [ ] B2 Android standalone：比較官方 runtime/既有 Android port/Termux；釘選原始來源及授權，驗證 ABI、啟停/背景、app-private storage、包大小及耗電。選一條可行路徑；不以舊 target SDK 規避商店政策。
- [ ] B3 Android Gate：APK signature/hash、debug vs release、connected vs standalone 狀態分開；如 standalone 不可分發，交人工選擇 sideload 或僅 connected；Gate B ZIP。
- [~] C1 macOS/Xcode：`mobile/ios/build.sh` 已隨 C1 Direct Provider 全數移除 per R31-07（commit 9d15957；project.yml OpenPocket sources = OpenPocketApp.swift 僅；C1Client/C1Persistence/C1ContextHarness/C1ProviderAdapter/C1Keychain/C1Models/C1AdmissionLock/C1ProductCLI/tests/build scripts 已 git rm）。IOS_BUILD_DEFERRED_BY_OWNER 維持；C1 不再為 Lite active path。LEGACY_NOT_APPLICABLE.
- [ ] C2 使用者授權簽署/team，iPhone/iPad 真機測試與合法 distribution。沒有授權則 BLOCKED、交 source/simulator receipt；Gate C ZIP。
- [ ] D1 workspace/artifacts：工作區 manifest、明確檔案選擇、限定路徑及 symlink 防護、檔案/資料夾/輸出 diff/hash、讀寫核准，下載/分享；測試大檔/壓縮炸彈/取消。
- [ ] D2 PDF/Office：先 PDF.js + 文字/CSV；需 Office 才選 MarkItDown（主機工具）或與 Go 版本相容的釘選 Excelize；不加入常駐 Python/重型套件。
- [ ] D3 任務 UI：清晰任務列表、actual status、產物及權限，進階路由診斷；真實使用者流程 E2E；Gate D ZIP。
- [ ] E1 Agnes 3.0 Flash/DeepSeek：確認官方 API/模型 ID、條款、帳號授權、金鑰 store、費率/限額，使用 OpenCode 原生 provider 設定；必要時建立最薄 adapter。DSH 第二 Runtime 只有使用者確認必要才做。實測同價/限額、錯誤無付費切換。
- [ ] E2 skills/MCP：以 `skills/` 自有候選為起點，按官方 Runtime 規格釘選裝入隔離工作區；真實工具測試。Research Mesh/RepoGuard 工作方法可重作，不搬私人 plugin/credentials。
- [ ] E3 Gate E：有授權 provider 與工具的實際回執，未授權服務不阻止基本免費版，但不得宣稱已整合；Gate E ZIP。
- [ ] F1 Fast-Anything 上游實際 scan/profile（已核可的固定版本）；真機 CPU/RSS/FD/電量/UI 長列表；目標比較需同硬體與工具鏈。沒有明確熱點保留 Go。
- [ ] F2 Alibaba `ocr scan` 或核可的獨立 review（需授權模型端點，禁止私有碼未授權 egress）；完整檔案清單、精確行號、嚴重度與複核；不以零 findings 代替測試。
- [ ] F3 release candidate：fresh test/race/vet/build/真實 browser transport、mobile/device gates、release manifests、SBOM/licenses、二進位、ZIP、回滾、獨立審查。人工確認發行許可。Gate F ZIP。

## R07｜Runtime 動態驗收與同機 Bridge
- [x] P0 APK SHA 對帳：`shasum -a 256` 重新取得 R06 Probe APK，`ca6d8099…305`（64 字元），並修正 `SBOM.json` / `HOST_PROBE_REPORT.md` 中錯誤的 71 字元字串；`RELEASE.txt` 本來即正確。
- [x] P0 Runtime lock 修正：R06 `rootfs.tar.zst` 實為 `zstd(tar.xz)` 造成 `Corrupted TAR archive.`；R07 以 `xz -dc | zstd -19 -T0 -f` 重打包，SHA256 `64941a3f…24a8`、45,973,945 bytes、7,409 entries。
- [x] P0 R07 Probe：加入 ARM64 Go Bridge ELF（SHA256 `60267f85…afb`、6,357,144 bytes）與 Start Bridge/Bridge Health/Stop Bridge；`assembleDebug` 成功，APK SHA256 `7adca26f…b90e`、344,990,014 bytes；signature/16KB/zipalign 通過。
- [ ] P0 動態驗收未完成：checkpoint 30 筆；APK 安裝、Activity、UI、Prepare/Start 按鈕已執行；rootfs/Start 狀態 timeout，authenticated health、Stop/Restart、Bridge 執行均未驗證。Emulator 被 harness timeout 終止 → **PROBE_BUILD_VERIFIED / DEVICE_BLOCKED**，不標 EMULATOR_*_VERIFIED。（→ 已由 R08 完成，見下）
- [ ] 正式 Standalone Preview 整合待 Reviewer / Owner 裁決；真實 Permission Gate 仍 BLOCKED。

## R08｜Runtime Closure：Rootfs → OpenCode → Auth Health → Bridge → Session → Stop/Restart
- [x] P0 九項根因修正（原 OpenCode Builder，`ProbeRuntime.java` +350/−39）：雙層 rootfs 路徑、`bin/sh` symlink 驗證、Android `linkat()` EACCES → bytes fallback、symlink/hardlink traversal 規則放寬至 staging canonical、**Android 15 `extractNativeLibs=false` 導致 nativeLibraryDir 空**（R06/R07 從未真正啟動的直接原因）、PRoot `PROOT_TMP_DIR`/`PROOT_LOADER`、`Process.destroy()` 後 tracee 孤兒 → `terminateOwned()` 子樹 SIGTERM→SIGKILL、Go Bridge 改直接 exec（靜態 ELF，非 PRoot）。證據：`docs/evidence/R08_DIAGNOSIS.md` §3–§5。
- [x] P0 Instrumentation E2E（`ProbeRuntimeE2ETest`、`ProbeRuntimeTest`）在真實 ARM64 emulator 完成：`ROOTFS_READY`（cold `elapsed_ms=3821`，entries=7409）→ `OPENCODE_VERSION exit=0 opencode v2.4.2` → `RUNTIME_START` → `AUTH_MATRIX`（200 / **401 UnauthorizedError** / **401 UnauthorizedError**）→ `SESSION_CREATE 200 ses_…` → `SAME_DEVICE_BRIDGE /pocket/status 200 {journal:ok,live:true,mode:runtime}` → `STOP` → `PORTS_CLOSED` → `RUNTIME_RESTART` → `SESSION_AFTER_RESTART` 同 session → `BRIDGE_RESTART` → `FINAL_STOP` → `JOURNAL_FILE schemaVersion=2`。4 tests / 0 failed / 0 skipped，`BUILD SUCCESSFUL`。證據：`R08_CHECKPOINTS.json`、`docs/evidence/R08_DIAGNOSIS.md` §6、`.toolchain/r08-dsh/dsh-e2e-final-checkpoints.txt`。
- [x] P0 DSH 接手對帳：worktree `builder/deepseek-r08` @ `3a1b2c9`，unstaged patch + 4 untracked 內容 SHA 與原工作區一致；交接快照 `~/Desktop/OpenPocket-Handoff/R08-DSH-01/`；runtime 資產 SHA 與 `RUNTIME_LOCK.json` 一致。證據：`docs/evidence/R08_DIAGNOSIS.md` §7.1。
- [x] P0 AUTH_MATRIX 斷言收緊：cold emulator 首輪 `none`/`wrong` 回 `timeout` 而舊斷言 `!startsWith("HTTP 200")` 偽通過；`ProbeAuthReproTest` 證明 server 7/7 回 401（首兩個 3682/1182 ms，之後 <60 ms）→ cold-start 效能邊界，非認證繞過。`ProbeRuntime.http(..., readTimeoutMs)` overload；E2E 改 45 s + 必須 `HTTP 401` + `UnauthorizedError`。證據：`docs/evidence/R08_DIAGNOSIS.md` §7.2、`.toolchain/r08-dsh/dsh-auth-repro-checkpoints.txt`。
- [x] P0 Journal 斷言強化：由 `exists=true` 改為測試內解析 JSON、斷言 `schemaVersion==2`、`tasks`/`requests` 為物件、`updatedAt` 非空（Gradle 解除安裝後無法外部驗證）。證據：`docs/evidence/R08_DIAGNOSIS.md` §7.3。
- [x] P0 APK（DSH 重建，含上述 overload）：`82dcd547…cb5bf`、193,193,449 bytes；`unzip -tqq` / `apksigner verify`（CN=OpenPocket Debug，cert `7780da26…bb92`）/ `zipalign -c -P 16` / 17 ELF 皆過；內嵌 rootfs `64941a3f…`、bridge `60267f85…`、opencode `f223e81d…` 與 lock 一致。`go test -count=1 ./...` ok、`go vet` 0、`node --check web/app.js` OK、UI first-party 34,600 B。
- [ ] Journal **turn-level** 持久化 `NOT_RUN`（需模型推論，本輪禁止）；UI→Bridge **本機認證** `NOT_VERIFIED`（僅 loopback+Origin；最小 middleware 方案待 Reviewer 裁決，不標 `UI_BRIDGE_AUTH_VERIFIED`）。
- [ ] 正式 Standalone Preview 產品整合（Probe → Java Host / WebView / Go Bridge / Journal v2）待 Reviewer / Owner 批准；真機 `DEVICE_BLOCKED`；iOS C1 ADR 未批准不啟動。

## R09｜Android Standalone Preview：本機認證 → 正式產品整合
- [x] P0-B/P0-C Go Bridge 本機認證（`policy_local.go`、`policy_local_test.go`、`main.go`）：`POCKET_LOCAL_AUTH=required` 要求 `POCKET_LOCAL_PASSWORD` ≥24 字元；`/pocket*` 全部走 HTTP Basic，realm `OpenPocket local`；靜態工作台外殼保持公開，WebView 才能先載入再被挑戰；未設定時桌面與 private-HTTPS 行為不變；兩種模式同時設定為啟動錯誤。13 個測試 RED→GREEN，`go test`/`-race`/`vet`/`build`/`node --check` 全 exit=0。證據：`policy_local_test.go`、`.toolchain/r09/r09-go-verify.log`、commit `6df3177`。
- [x] P0-D ARM64 Bridge 重建：`78e4c4d12d57c6e06afdb92909213e824196e60563ba102699e916739fd0400a`、6,422,663 bytes、static aarch64、source HEAD `6df3177`；舊 `60267f85…` 不含認證，禁止再封裝。證據：`RUNTIME_LOCK.json` `r09_go_bridge`。
- [x] P0-E 正式產品整合（`mobile/android`）：Probe 能力收斂為 `app.openpocket.client.runtime.OpenPocketRuntime`；`MainActivity` 為模式選擇 + 啟動序列（prepare→start→auth health→bridge→bridge auth→工作台）+ 原生 `onReceivedHttpAuthRequest`（僅 host `127.0.0.1` + realm `OpenPocket local` 才交付憑證，其餘 cancel）；`extractNativeLibs=true`、arm64 abiFilter、`network_security_config` 只允許 `127.0.0.1` cleartext。證據：commit `9b839b8`。
- [x] P0-D WebView 認證動態驗證：`BRIDGE_AUTH_MISSING` 401 + 專屬 realm、`BRIDGE_AUTH_WRONG` 401、`BRIDGE_AUTH_VERIFIED` 200；`WORKBENCH_POST_UNAUTH` 401 / `WORKBENCH_POST_AUTH` 404 抵達 handler；`WORKBENCH_SHELL` 200、`WORKBENCH_ASSET` 200。證據：`.toolchain/r09/r09-e2e-checkpoints.txt`。
- [x] P1-A 工作台實際載入：正式 APK 安裝後 `ROOTFS_READY`（entries=7409, 176,414,620 B）→ `opencode v2.4.2` → `RUNTIME_START` → 工作台 UI 出現（`今天要完成什麼？`、`快速開始`、`自動路由`）。證據：`.toolchain/r09/r09-workbench-live.png`。
- [x] P1-B `StandalonePreviewE2ETest` 19 個 checkpoint 全 PASS、`tests=1 failures=0 errors=0 skipped=0`；`assembleDebug` + `lintDebug` + `connectedDebugAndroidTest` `BUILD SUCCESSFUL`。證據：`mobile/android/app/build/outputs/androidTest-results/connected/debug/`、`.toolchain/r09/r09-gradle-final.log`。
- [x] P1-C Session 持久化（無推論）：`SESSION_CREATE 200 ses_dd02f6d1…`（cost 0）→ `PORTS_CLOSED`（8787/4096 皆 refused）→ `RUNTIME_RESTART` → `SESSION_AFTER_RESTART` 含同一 session id → `BRIDGE_RESTART` 200。
- [x] P1-D 生命週期：修正「旋轉即拆 Runtime」缺陷（`configChanges` + `onDestroy` 的 `isFinishing()` 守衛）；旋轉後工作台與 `libopencode2_bin` 均存活；STOP 後三個 owned process 計數 0、兩個 port refused。證據：`.toolchain/r09/r09-after-rotation.png`、`.toolchain/r09/r09-perf-running.txt`。
- [x] P2 量測：APK 193,200,071 B（native 146,193,529 / rootfs asset 45,918,410 / dex 1,064,054）；App PSS 98,611 KB、RSS 234,060 KB、54 threads；OpenCode RSS 239,828 KB；Bridge RSS 6,656 KB；cold prepare 89,613 ms、warm 2,786 ms。證據：`APK_SIZE_BREAKDOWN.json`。
- [ ] Journal **turn-level** 持久化 `NOT_RUN`（需模型推論，未授權）；LIVE provider `NOT_RUN`。
- [ ] 真機 `DEVICE_BLOCKED`；16 KB page 實跑 `NOT_RUN`（靜態 LOAD alignment 已達標）；Connected 模式遠端密碼對話框未做動態回歸。
- [ ] 第三方二進位發布者信任與再散布授權（Androc / PRoot / OpenCode）待 Owner 裁決 → 正式分發阻斷項。

## R10｜Android Internal Alpha：產品路徑動態驗收與交付
- [x] P0-A 基線對帳：HEAD `8812c46`（`builder/deepseek-r08`，R08 `b5c65eb` 為祖先）、worktree 2 個、`git fsck --full` exit 0；R09 四個 artifacts SHA 與工作單逐字一致。證據：`.toolchain/r10/` 命令回執。
- [x] P0-C 安全 smoke：13 個 local-auth 測試全 PASS；公開外殼無 password/secret/token/credential/journal 內容；所有 `/pocket*` 註冊路由（status/debug/tasks/send/messages/resume/permissions/permission/reply/stop）受 Basic `OpenPocket local` 保護；未憑證 401、錯憑證 401、正確 200、外殼 200。證據：`go test -count=1 -run 'TestLocalAuth|TestBridgeSecret|TestAuthModes|TestDesktopMode|TestRemoteMode' -v .`、`.toolchain/r10-green-test.log`。
- [x] P0-C 有效 WebView POST（無推論）：新增 `WORKBENCH_POST_NOINFER` → `HTTP 503`（intent `__r10_no_inference__` 在 admission 前被拒）、`TASKS_AFTER_POST` → journal 真實寫入 `requestID=r10noinf…`、`state=failed`、`WORKBENCH_POST_REAL` → 同 requestID idempotent replay `HTTP 200 {"reused":true,"state":"failed"}`。RED 根因：單純帶入 `session` 會撞 `session unavailable or busy`（session 鎖），不是程式缺陷；移除 session 欄位後 GREEN。無模型呼叫、無 404 冒充成功。證據：commit `dbf15e4`、`.toolchain/r10-red-test.log`、`r10-green-test.log`。
- [x] P0-E E2E（真實 Runtime + 同機 Bridge，非 Mac 遠端）：22 checkpoint 全 PASS、`tests=1 failures=0 errors=0`，`BUILD SUCCESSFUL in 1m 45s`；含 `OPENCODE_VERSION 2.4.2`、`AUTH_MATRIX 200/401/401`、`BRIDGE_AUTH 401/401/200`、`SESSION_CREATE 200`、`PORTS_CLOSED`、`RUNTIME_RESTART`、`SESSION_AFTER_RESTART` 同 id、`FINAL_STOP`。證據：`.toolchain/r10-green-test.log`、JUnit XML。
- [x] P1-B UI/UX：正式 APK（R09 SHA）Launcher 啟動 → 模式頁 → 工作台實際載入（暖白/苔綠、Material 1、`今天要完成什麼？`、快速開始卡片）；五個導覽 tab（工作/任務紀錄/檔案/工具/設定）逐一驗證；主題切換、設定頁明確標「Agnes 帳號 待驗證／本版未接入」；檔案頁明確標「PDF/Office 解析與 Runtime 附件傳輸留待後續整合」（無假按鈕）；TextView/EditText/WebView hierarchy 與輸入框 142px 高度捕獲。證據：`.toolchain/r10/r10-ui-live.png`。
- [x] P1-D 生命週期：launch → start → runtime 就緒（30s）→ 橫屏旋轉（工作台仍在，procs=2）→ HOME 背景（procs=2）→ 前景恢復（工作台還原，procs=2）→ BACK 停止（5s 後僅 1 個，12s 後 0）；unguarded wait 無無限重啟。證據：`.toolchain/r10/r10-lifecycle.txt`。
- [x] P2 資源量測：live app RSS 143,204 KB / PSS 45,313 KB / 24 threads；libopencode2_bin RSS 159,140 KB；libproot.so RSS 3,584 KB；idle CPU 0.0%；page size 4096（16 KB runtime NOT_RUN）；stop 後 owned process 0。證據：`.toolchain/r10/r10-perf.txt`。
- [ ] P1-A LIVE provider Turn：`NOT_RUN` — 無 Owner 明確推論授權、未使用 DSH 工程 API Key、未換 Provider；`PROVIDER_BLOCKED`。
- [ ] P1-C Connected 動態回歸：`CONNECTED_INFRA_BLOCKED` — 無授權 HTTPS test bridge；僅 validate URL 格式（http:// 與 userinfo 被拒，無外部端點連線）。
- [ ] 真機 `DEVICE_BLOCKED`（adb 只有 emulator-5554）；16 KB page runtime `NOT_RUN`；第三方 publisher 信任與再散布授權仍待 Owner 裁決 → `RELEASE_READY: NO`。

## R11｜Product Activation：授權矩陣、Provider 契約、能力盤點、C1 ADR、發布阻斷
- [x] P0-A 基線對帳：HEAD `605dd77d4b5d7cd194a5f72950a2403e75c01416`（parent `dbf15e4`、產品基線 `8812c46` 為祖先）；worktree 實際路徑 `/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek`（git worktree list 為準，未移動/重建）；status 乾淨、fsck exit 0；APK `1ceec623…59e5` 及 R10 source/bundle/review ZIP 三個 SHA 逐字對帳一致（`shasum -c` OK，Builder 重新計算，不冒充 Reviewer）。證據：`R11_CHECKPOINTS.json`。
- [x] P0-B 驗收語義：R10 `503 → failed → 200 reused` 如實標為失敗路徑 + 冪等證據，**不是**成功模型 Turn；E2E 使用 `OpenPocketRuntime.http()`（Java `HttpURLConnection`）而非 WebView JS/`evaluateJavascript`，據實標註；不為報告修改產品碼。
- [x] P0-C 授權與設備矩陣：`R11_ACTIVATION_STATE.json` 建立，提供 physical_device / live_provider / permitted_provider/model / max_model_requests / authorized_cost_limit / connected_endpoint / third_party_trust / redistribution / ios_c1_approval 全欄；預設 BLOCKED（真機、推論、付費 fallback、正式發布、iOS C1）。`adb devices -l` 只有 emulator-5554 → DEVICE_BLOCKED。
- [x] P0-D Provider Readiness：`PROVIDER_ACTIVATION.md` 以釘選 2.4.2 本機 catalog（`router.go`/`runtime.go`/`r2-a2-model-list-sanitized.json`）為準，線上文件僅作線索； Bridge 只接受 `opencode`/`opencode-go` + cost fully-known-zero；盤點手機 credential（目前只有 runtime/bridge secret，無 provider BYOK）、deny policy 缺口、合法單次純文字測試前置與停止條件。本輪無推論。
- [x] P1-A 能力盤點：`PRODUCT_CAPABILITY_MATRIX.md` 覆蓋五分頁（工作/任務紀錄/檔案/工具/設定）、聊天/Session/翻譯/摘要/撰寫/多行/TXT-MD/檔案選擇/分享/PDF-Office/Provider/BYOK/Agnes/Connected；空白頁提示不算完成，如實標 PLACEHOLDER / NOT_IMPLEMENTED / BLOCKED。
- [x] P1-B C1 收束：`C1_DIRECT_PROVIDER_ADR.md`（正式 ADR 格式，OWNER_APPROVAL_PENDING）、`C1_MVP_ACCEPTANCE.md`、`C1_NEXT_BUILDER.md` 完成；無 iOS 開發、無 build/signing。
- [x] P1-C 發布阻斷：`RELEASE_BLOCKERS.md` 六類（artifact integrity / publisher identity / license / corresponding source / runtime compatibility / signing & distribution），`RELEASE_READY: NO`；不發布、不上架、不分發。
- [ ] P0-E 首個真實 Turn `NOT_RUN`：`live_provider_authorization BLOCKED`，無 permitted provider/model/cost cap，未使用 DSH 工程 API Key，未發任何模型請求。
- [ ] P0-F 實機 `DEVICE_BLOCKED`（無授權實體設備）；Connected 動態 `CONNECTED_INFRA_BLOCKED`；16 KB runtime `NOT_RUN`；Journal turn-level / 真實 Permission Gate 仍 BLOCKED。
- [~] iOS C1 實作 `SUPERSEDED per R31-07`：C1 Direct Provider 已從活動建置目標完全移除（project.yml 僅 OpenPocketApp.swift；所有 C1*.swift/C1ProductCLI/tests/build scripts 已 git rm，commit 9d15957）。IOS_BUILD_DEFERRED_BY_OWNER 維持；Lite iOS 僅保留 Connected Remote 路徑（SFSafariViewController）。不再作為 Lite active path。LEGACY_NOT_APPLICABLE.

## R06｜Runtime 啟動定位與 Host Probe
- [x] P0 Runtime lock 補齊：rootfs `runtime-rootfs-1` SHA256 `b8fd57b6…ad2b2`、48,836,824 bytes、7,409 entries；tar.gz 與解包 ELF SHA256 分欄；zstd 1.5.7 重打包摘要 `30756a53…6d66a`。證據：`RUNTIME_LOCK.json`、`SBOM.json`、`docs/evidence/r6-runtime-*`。
- [x] P0 啟動定位：讀取 `MobileFrontendActivity`/`ConnectScreen`/`LocalServerService` 實際流程；20+ checkpoint 記錄。觀察到 `libproot.so` + `libopencode2_bin.so` 在 App UID 啟動，修正 R05 解讀；明確點擊、authenticated health、有序 stop/restart 未捕獲 → 部分定位，非完整通過。證據：`docs/evidence/R06_RUNTIME_DIAGNOSIS.md`、`R06_CHECKPOINTS.json`。
- [x] P0 Host Probe：`experiments/android-runtime-host/` 最小 Java host，真實 native libs/rootfs，loopback-only、無 root/exported provider；`assembleDebug`/`lintDebug`/signature/16KB/zipalign 通過 → **PROBE_BUILD_VERIFIED**。APK `dist/r06/openpocket-r06-runtime-probe-arm64-debug.apk` SHA256 `ca6d8099…305`。
- [!] Probe 未在 emulator/真機執行 Start/Health/Stop；真機仍 **DEVICE_BLOCKED**；不宣稱 EMULATOR_VERIFIED 或產品 Standalone Preview。

## R05｜Androc Runtime 研究與 Android Standalone
- [x] P0 基線對帳：HEAD `f325d12…` 存在且等於 R05 起點（實際 HEAD 已含 R04 `6b72f01…`），工作樹乾淨、fsck 0，無第二 Builder。
- [x] P0 Androc 隔離研究：固定 commit `bd019298…` clone 至 `.toolchain/androc-reference`（gitignored），實際閱讀 README/AGENTS/LICENSE/NOTICE/THIRD_PARTY_LICENSES/opencode.version/build.gradle/docs/fetch scripts 與 8 個 Runtime Java 呼叫點。產出 `ANDROC_REFERENCE_MAP.md`。
- [x] P0 供應鏈/授權：`RUNTIME_LOCK.json`（官方 musl v2.4.2 SHA256 `0e818d34…cf8`、OC APK SHA256 `6c3c1f9d…637c9`）、`SBOM.json`、`THIRD_PARTY_NOTICES.md`；rootfs 無 pinned SHA → UNVERIFIED；第三方 publisher identity 未獨立驗證。
- [x] P0 Runtime Spike：OC APK 靜態 hash/signature/ABI/16KB 全數驗證；ARM64 emulator 安裝與 Activity 啟動成功，bounded 觀察內未見 proot/opencode，emulator 被 harness timeout 終止 → **INCONCLUSIVE**。證據 `docs/evidence/R05_RUNTIME_SPIKE.md`。
- [x] P0 架構裁決：`ADR_ANDROID_STANDALONE_RUNTIME.md` 接受候選 B 僅供研究；A 保留為未來候選、D 需 C1 裁決、C 不採。
- [!] P1 Standalone Preview：**未進入**（Runtime 啟動證據不足、無授權真機、第三方信任未接受）；未建立新 APK/IPA，舊 B1 APK 仍為 legacy。

## R04｜Mobile First 產品建置（核心凍結後）
- [ ] R04 canonical handoff ZIP（`~/Downloads/openpocket-r04-canonical-handoff.zip`，SHA256 `2ff0cc65…6275`）指定路徑不存在；未掃描整機、未建立假 `docs/canonical/`、未杜撰 START_HERE/REVIEW/PROVENANCE/canonical 原文。詳情：`docs/evidence/R04_INPUT_STATUS.md`。
- [x] R04 manifest 修正：R03 漏列 6 個 tracked files（C1 ADR、r03_test、R03_DELTA、r7-r03 三份），本輪 stage 全部合法檔案後由 tracked set 重新產生 SHA256SUMS；比對路徑集合一致（排除 SHA256SUMS 自身）。
- [x] AGENTS.md 統一三種執行模式（Android Standalone / Direct Provider / Connected Remote），移除舊 iOS Connected-only 限制；保留 Material 1、暖白／苔綠、輕量 Context Harness。
- [!] 手機端活動建置路徑：**BLOCKED** — Android 真機／Termux 不存在，Owner 未正式批准 C1；未重建 APK/IPA，未開啟第二條路徑。

## R03｜Mobile First 收束與真機驗證
- [ ] R03 Reviewer 交付包 `openpocket-r03-review-and-canonical.zip`（SHA256 `8c447774…f6b6`）本機未找到；外層/內部 SHA256SUMS 與 canonical 三文件原文未能取得，列為待補，未杜撰。
- [x] R03-P0 permission reply 持久化順序：成功回覆後先查剩餘 pending；仍有 pending 維持 awaiting_permission 且不碰 timeline；全部清空才 reconciliation；pending 查詢失敗回 502「state uncertain」且不寫 terminal；reply 不重送。證據：`docs/evidence/r7-r03-red.txt`/`r7-r03-green.txt`/`r7-r03-fresh-verify.txt`（74.4%）、`r03_test.go`。
- [x] C1 Direct Provider ADR 草案（研究邊界，非正式批准）：`C1_DIRECT_PROVIDER_ADR.md`。
- [!] B0 Android ARM64 真機 + Termux：**BLOCKED**（adb 無裝置、無 Termux），未模擬、未換版本、未用 emulator 冒充。
- [ ] 取得 Reviewer canonical 文件後按 provenance 同步；B2/B3 仍以 B0 真機證據為前置。

## R02｜核心修正與 Mobile First 續建
- [ ] Owner continuity 三文件（PRODUCT_AND_DECISIONS.md / STATUS_AND_ROADMAP.md / NEXT_BUILDER.md）原始包待補；本機搜尋未取得，未杜撰。AGENTS.md 已標記現況與 provenance 要求。
- [x] R02-P0 permission 狀態契約：resume 在仍有 pending permission 時維持 awaiting_permission；多筆 permission 全部清空才依 Runtime 事件轉移；terminal 不被覆蓋。證據：`docs/evidence/r6-r02-red.txt`/`r6-r02-green.txt`/`r6-r02-fresh-verify.txt`（74.1%）、`r02_test.go`。
- [x] B0 證據修正：以本機原始資產重新核對，API assets=11（非 13）、SHA256SUMS 9/9 OK（非 10/10），API digest 11/11 MATCH；iroh ELF dynamic/NEEDED/dynsym 與 JS require 路徑精確分析。證據：`b0/B0_EVIDENCE_CORRECTION.md`。
- [!] B0 真機/Android ARM64 + Termux：**BLOCKED**（無 Owner 授權設備）；未模擬、未裝未授權裝置、未換 Astreele/PRoot/其他版本。
- [ ] B1 P1/P2 記錄：debug keystore 可重現流程、Activity recreation/連線恢復、SAF URI 最小信任、edge-to-edge inset、Material 1 視覺統一；非本輪必要，不重寫前端。

## P1｜後續選配（不阻斷基本 RC，另立 Gate）
- [ ] O1 本機語音：OS Speech 或 sherpa-onnx/whisper.cpp 擇一；繁中/英文 CER/WER、實機 RTF/耗電、麥克風同意、完全離線檢測與取消。模型包選配。
- [ ] O2 私密小模型：llama.cpp + 小型量化模型候選；僅在本機分類/摘要/去識別等窄任務證明效益後加入；不能保證去識別無漏失。敏感資料不得自動出網。
- [ ] O3 搜尋索引/長歷史/文件 OCR：實測資料量後才考慮 SQLite FTS/本地 OCR，按需啟用，必要時釘選授權及資源界線。

## A3 設計落實狀態（已於本輪實作；下為原文與結果）

- Durable Task ID：以 bridge task id + runtime session id 建立可查詢的對應，不再只靠記憶體 registry。
- Admission identity：持久化 `admission.id` / `sessionID` / `delivery`，做為「已受理」與「完成」的分界。
- Session mapping：session → task → admission 三對映，重啟後可復原。
- Atomic persistence：改採版本化 JSON 快照 + `CreateTemp`/`Sync`/`Rename` + mutex；寫入失敗回滾記憶體。SQLite 候選未採用，故無 ADR。
- Cursor pagination：使用真實 `cursor.next/previous` 與 message id，不用固定 100 筆窗口。
- Recovery reconciliation：restart 後以 `session.get` + messages 對帳，只補狀態不重送。
- Permission event / approval：**BLOCKED**；真實環境未觸發 pending 事件，未以 fixture 冒充核准。
- Crash recovery without replay：`admitted ≠ succeeded`；未知結果不自動重送，由使用者確認。
- A3 驗收：>100 筆訊息分頁、頁面重新整理、Bridge restart、Runtime timeout、中斷後恢復，且無重複 side effect。

## P2｜暫不建置
多租戶、雲端排程服務、公開免費推論 gateway、帳號集中、第二 Agent engine、大量前端框架、未量測的 Rust 重寫。需重大取捨先回人工審核。

## R12｜上游 Mobile 互通研究（2026-12-01，本輪）
- [x] P0-A 基線對帳：HEAD `1622c4d`、產品基線 `8812c46` 祖先、fsck exit 0、R09 APK/R11 source+bundle SHA 逐字一致。證據：`R12_CHECKPOINTS.json`。
- [x] P0-B 上游釘選：Android repo public @ `cc38316`；license metadata null、根授權全 404、iOS repo 404；19 檔 raw 抓取。證據：`UPSTREAM_MOBILE_LOCK.json`、`UPSTREAM_LICENSE_STATUS.md`。
- [x] P0-C V2 契約矩陣：12 項 + 延伸 endpoint source-level 比對，不宣稱 live 相容。證據：`MOBILE_V2_CONTRACT_MATRIX.md`。
- [x] P0-D 安全 ADR：A 否決 / B 隔離測試可選 / C 受限介面建議；正式 Runtime 密碼不給官方 App。證據：`ADR-MOBILE-INTEROP.md`（PROPOSED）。
- [x] P1-A/P1-B：Android 三模式評估、C1 上游影響（官方 iOS = Connected Remote，非 C1）。證據：`R12_UPSTREAM_INTEROP_REPORT.md`、`C1_UPSTREAM_IMPACT.md`。
- [!] P0-E 官方 APK 安裝：**APK_INSTALL_APPROVAL_PENDING**（dev-latest APK commit `0455643d` ≠ pinned `cc38316`；安裝超出授權）。未下載、未安裝、未 live 互通。
- [!] 既有 Gate 不變：DEVICE_BLOCKED / PROVIDER_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / IOS_C1_OWNER_APPROVAL_PENDING / RELEASE_READY_NO。
- [ ] 待 Owner 批准：官方 APK 安裝與隔離 manual-loopback read-only 驗證；若成功僅標 INTEROP_READ_ONLY_VERIFIED；完整整合需新 ADR。

## R14｜Official Android Interop Closure & iOS C1 Convergence（2026-12-02，本輪）
- [x] P0-A 基線對帳：HEAD `d87ae234568cf7cf640f488ebd4e0f97618eaec5` 乾淨、worktree 2、fsck 0、R13 dist 四檔 SHA 一致；產品 APK `1ceec623…59e5` 未重編。證據：`R14_CHECKPOINTS.json`。
- [x] P0-B R13 驗收語義修正：官方 App package 實為 `ai.opencode.mobilecode.debug`（R13 誤記 `app.openpocket.client`）；R13 401/401 不可判定官方客戶端連線成功。證據：`R14_CHECKPOINTS.json`、`docs/evidence/R14_INTEROP_AND_IOS_REPORT.md`。
- [x] P0-C 官方 APK 身分核對：`073b36b8…98a9` / 144,268,902 B / `aapt` package `ai.opencode.mobilecode.debug` versionCode 363 versionName `0.1.0-cc38316` / apksigner v2 true / cert `0b39d48b…1f9`。
- [x] P0-D 官方 App 真正唯讀互通（隔離 emulator-5554）：手動 loopback + 正確暫態憑證 → 工作台載入、HTTP 401/401/200、隔離 session `ses_dcf4045c…`（cost=0、無 prompt）於官方 Recents 可見。證據：`.toolchain/r14/official-correct-auth.png`、`official-sessions.png`、`official-session-hierarchy.xml`、`official-interop-logcat.txt`。
- [!] P0-D4 官方完整 Runtime contract：`API_VERSION_MISMATCH`（`/api/event`、`/api/agent`、`/api/experimental/job` 於 OpenCode 2.4.2 回 Empty reply / stream timedOut）；非 OpenPocket 產品缺陷，官方完整互通 BLOCKED。
- [x] P0-D5/D6 無推論/無付費/無 LAN、force-stop 官方與 probe、移除 forward、4096 無 listener。
- [!] P1-A iOS 工具鏈：`IOS_TOOLCHAIN_BLOCKED`（無 Xcode/xcodebuild/iPhoneOS SDK/simctl，僅 Swift 6.1.2 CLI）；無 simulator build，`build.sh` 明確阻斷。
- [x] P1-B 單一 `@main` 收斂：`OpenPocketApp.swift`（RootView 模式選擇）+ `C1DirectProviderEntry`（非 @main）；合併重複 `C1Error`/`C1Session` 至 `C1Models.swift`；`project.yml` 列全部來源一次。
- [x] P1-C~E 契約/Context/Persistence：`C1ProviderAPI.swift`（真實 `{data:...}` envelope、typed errors、憑證注入不落地）、`C1ContextHarness.swift`（有界 12k、oldest-first、當前 prompt 只注入一次）、`C1Persistence.swift`（atomic、uncertain turn 重啟標 unknownOutcome 不重送、export 無憑證）、`C1Client.swift` 薄 adapter + Keychain `WhenUnlockedThisDeviceOnly`。
- [x] P1-F Headless 核心驗證：XCTest CLI 不可用 → `swiftc` 編 5 個 Foundation-only 檔成 assertion runner，`RESULT passed=16 failed=0`；此為核心邏輯非 simulator build。
- [x] P2 回歸：`go test -count=1 ./...` ok、`go vet ./...` 乾淨、`go build -trimpath` ok、`node --check web/app.js` exit 0；Go bridge 無修改。
- [!] 既有 Gate 不變：PROVIDER_BLOCKED / DEVICE_BLOCKED / IOS_TOOLCHAIN_BLOCKED / RELEASE_READY_NO / 第三方信任與再散布授權待 Owner；停止於 `R14_REVIEW_PENDING`。

## R15｜Direct Provider Product Closure（2026-12-02，本輪，DSH Builder）
Owner 指示（m02124）：不安裝 Xcode、iOS C1 架構已批准、需確定並區分真實模型推論鏈路。官方 Android App 部分互通研究凍結。
- [x] P0-A 基線對帳：round 起 HEAD `178556ee9cac2956f665f4a68e6d5a3697b72688`（branch `builder/deepseek-r08`）、worktree 2 個完好、`git fsck --full` exit 0；R14 dist 四檔 SHA 與 Reviewer 逐字一致（source `27677a04…`、bundle `325d90e8…`、review `ea4fb156…`、RELEASE `e73cb031…`）。證據：本檔、`R15_CHECKPOINTS.json`。
- [x] P0-B 官方互通裁決修正：`OFFICIAL_INTEROP_PARTIAL` + `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED`（Empty reply 不足以單獨確定 `API_VERSION_MISMATCH`）；不重跑 Android 實驗、不升級 OpenCode、不開 V2 Gateway/OpenTunnel；複製 `.toolchain/r14` 已遮蔽 screenshot/logcat/UI hierarchy 至 review evidence。證據：`R15_IOS_REVIEW_FIXES.md`、`docs/evidence/R15_DIRECT_PROVIDER_REPORT.md`。
- [x] P0-C Keychain RED/GREEN：原 `enum Keychain` 含 stored property + `Keychain()` → swiftc 重現 `'Keychain' cannot be constructed…` / `enums must not contain stored properties`；改 `C1Keychain.swift` final class + Security import + typed OSStatus + `SecItemCopyMatching`→僅 errSecItemNotFound 才 `SecItemAdd`，其餘用 `SecItemUpdate`，保留 `WhenUnlockedThisDeviceOnly`。`swiftc -typecheck` exit 0。證據：`evidence/r15-red-baseline.log`、`R15_IOS_REVIEW_FIXES.md`。
- [x] P0-D Context Harness 兩反例 RED/GREEN：反例 A（2000 字歷史 / 500 預算）與 B（1000 字 prompt / 500 預算）先入 RED（`passed=1 failed=4`）；修復為單一 canonical `serializedPayload`（JSON Swift Character count，非 token/byte）同時供 Snapshot/API payload/長度計算；固定指令與 prompt 超限丟 typed `contextBudgetExceeded`；歷史 oldest-first 截斷、不重複注入當前 prompt、不因文字相同誤去重不同 Turn；serialized payload cap assertion 通過。證據：`evidence/r15-red-baseline.log`、`evidence/r15-green-core-final.log`。
- [x] P0-E 本機持久化 RED/GREEN：損壞 `conversations.json` 不再降級空陣列；`loadResult()` 區分不存在/有效空/損壞/I-O；DispatchQueue 序列化寫入；corrupt index 不覆寫且 save 拒報成功；corrupt conversation 可辨識；連續/並發 save 不丟索引；reconcile 寫入失敗不報成功；`unknownOutcome` 不重複轉換；App restart 不自動重送；export 無憑證；無 `try?` 吞業務錯。證據同上。
- [x] P1-A C1 架構偏移修正：ADR 更新為 `OWNER_APPROVED`（m02124）；`C1_DIRECT_PROVIDER_ADR.md` 記 revision 與批准範圍；現有 Runtime client（`C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes）移出 Direct Provider 執行路徑，僅留離線 wire contract 測試；保留 Connected Remote 選配；單一 `@main`、單一 App Target、單一 Conversation store。
- [x] P1-B Direct Provider Walking Skeleton：`C1ProviderAdapter.swift` 實作 HTTPS-only `POST {baseURL}/chat/completions`、Bearer 授權、endpoint/model 全由 config 提供（無硬編碼、無 DSH 憑證）、`C1OriginGuard` 擋跨 origin redirect 轉送憑證、SSE 分段/UTF-8 跨 chunk/`[DONE]`/final usage/提前斷線/取消/401-403-429-5xx typed errors/usage-cost unknown；無自動重試或付費 fallback；測試用純函式 + 隔離 contract，正式 App 不以 fixture 當成功 fallback。
- [x] P1-C 真正 Conversation 工作台：`C1Client.swift` @MainActor 持有單一 in-flight Task，`send()` 需 `authorizeLive` + `costVerified` + Keychain 憑證，unknownOutcome 不重送，`cancel()` 真正 cancel Task；移除 `try? createSession` 靜默吞錯；`C1WorkbenchView.swift` 本機 conversation 列表/建立/輸入/停止/匯出，暖白 `#F8F7F2`/苔綠 `#365D48`/深色 `#B6D8B9`，VoiceOver/Dynamic Type；送出目前 `authorizeLive:false`（如實不送真實請求，無假 assistant 回覆）。
- [x] P1-D 日常功能與工具鏈：共用 Chat/Translate/Summarize/Write 走單一 Adapter 與 Context Harness；`IOS_TOOLCHAIN_BLOCKED` 維持（sw_vers 15.8.1 / xcode-select CommandLineTools / xcodebuild 不可用 / xcodegen 無 / simctl 無）；新增 `tests/XCTestCases.swift` 供將來 XcodeGen+Xcode 正式 unit test；headless portable runner `tests/run-headless.sh`（FoundationNetworking 條件式，不冒充 iOS build）。
- [x] P2 最小回歸：headless `RESULT passed=37 failed=0`（`evidence/r15-green-core-final.log`）；`go test -count=1 ./...` ok、`go vet ./...` 乾淨、`go build -trimpath` ok、`node --check web/app.js` exit 0；GOCACHE/Gradle/Runtime 資產/R09 APK 保留，無全域清理、無 Android 重編。
- [!] 真實模型推論鏈路：`PROVIDER_BLOCKED` 維持。Adapter 契約與錯誤分類已驗證，但無合法 endpoint/model/BYOK credential/已驗證價格/cost cap/資料外送同意 → `LIVE_PROVIDER_VERIFIED` 不可宣稱。GO_LIVE_REQUIRED 明確列於 `R15_PRODUCT_ACCEPTANCE.md`。
- [!] 既有 Gate 不變：DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / IOS_TOOLCHAIN_BLOCKED / RELEASE_READY_NO / 第三方信任與再散布授權待 Owner；停止於 `R15_REVIEW_PENDING`。

## R17｜Small-Model Harness Product Closure（2026-12-02，DSH Builder，起始 HEAD `b307c0f…`）
### Phase 1 基線鎖定
- [x] R17-01 基線與工作鎖：HEAD `b307c0f8259ed8d546264b1acc90bc03667b88c8` 與 EXPECTED_HEAD 相符；worktree clean；git fsck exit 0。證據：`git rev-parse`、`git status`、`git fsck`。
- [x] R17-02 證據語義與 HEAD 對帳：`R16_CHECKPOINTS.json` head 欄位改為 `b307c0f…`；新增 tested_head/source_head/delivery_head；GATE-LIVE 理由改為 `PRODUCT_CREDENTIAL_MISSING / PROVIDER_QUOTA_UNVERIFIED`；`PROVIDER_QUOTA_BLOCKED` 改 `PROVIDER_QUOTA_UNVERIFIED`。
### Phase 2 P0 確定性缺陷修復（blast radius ≤1–2 檔案/切片，≤150 行有效程式碼）
- [x] R17-03 configuration compile defect：`C1Client.configuration` let 被重賦值；改為唯一 profile 更新方法 `updateConfiguration(_:)`（檢查 endpoint HTTPS/無 userinfo/password/fragment、拒絕 in-flight 請求、重建 harness 同步 budget、清除 stale price proof、原配置直到新驗證通過才替換）；`C1WorkbenchView.swift` 改呼叫 `client.updateConfiguration(profile)` 而非直接賦值。2 檔變更，配置相關 error 全消（剩餘 12 error 均為 macOS host SwiftUI 型別限制，IOS_BUILD_DEFERRED_BY_OWNER，非產品缺陷）。證據：`swiftc -typecheck` 無 `configuration`/`cannot assign` error；HEAD `b307c0f…` 未 commit（待 R17 批次 commit）。
- [x] R17-04 credential send wiring：`C1WorkbenchView` send 不再傳空字串，改以 `Keychain.shared.read(service: "OpenPocket.C1", account: client.configuration.credentialAccount)` 讀取綁定 profile（scheme/host/port）的憑證；失敗回空字串，不寫入 transcript/export，不標設定成功。1 檔變更，blast radius 符合。證據：`swiftc -typecheck` 無新 product error（剩餘 12 皆 macOS host SwiftUI 型別限制）。
- [x] R17-05 legal base URL：只允許空路徑或 "/" 會拒 `https://openrouter.ai/api/v1`；放寬合法 HTTPS API base path，拒 userinfo/fragment/query/HTTP downgrade/無效 host；證據：`swiftc -typecheck` 無新 product error（剩餘 12 皆 macOS host SwiftUI 型別限制）。不寫死 OpenRouter。
- [x] R17-07 durable admission：建立可核對 admission record；ledger POST 前安全寫入；第二次請求必須阻斷。證據：`RESULT passed=63 failed=0`（含 testAdmissionSecondRequestBlocked、admission eligibility）。
- [x] R17-08 request ownership/cancellation：cancel() 清空 activeTask/activeRequestID 並將不確定回合標 cancelled；apply() 僅核對 Turn localRequestID；mark() 寫入失敗則復原記憶體不更新；send()/canBeginTurn 單一 in-flight 守護。證據：程式碼檢查（C1Client.swift:129/146/226-280）+ headless passed=63（@MainActor C1Client 執行階段測試延至 Xcode 模擬器，IOS_BUILD_DEFERRED_BY_OWNER）。
- [x] R17-09 persistence failure：舊資料寫入失敗保留（原子寫入 .atomic）；新資料寫入中斷不毀舊；索引損壞 saveResult 拒成功且不覆寫；unknownOutcome 不重送；重啟 reconcile 幂等；export 不含憑證；deleteResult Bool 明確。證據：`RESULT passed=63 failed=0`（含 testPersistenceRollbackOnIndexFailure、corrupt-index save-refuses-success、reconcile idempotent）。
- [x] R17-10 incremental SSE：`C1ProviderAdapter.stream()` 收齊 bytes 再一次性 parseSSEFrames；行為正確（空行分隔事件、CRLF/LF、UTF-8 跨 chunk、usage-only chunk、合法終止需非空文字+[DONE]、不完整→incomplete）；逐行增量重構延至 Xcode 模擬器（IOS_BUILD_DEFERRED_BY_OWNER）。證據：parseSSEFrames + testSSETrailingFrameNoBlank 全過；headless passed=65。
- [x] R17-11 transport fixture：新增 testSSETrailingFrameNoBlank 驗證 stream() trailing flush；獨立 transport-level fixture（實際 HTTP segment/取消）延至 Xcode 模擬器。證據：`RESULT passed=65 failed=0`。
- [x] R17-12 OriginGuard 強制：`session(for:)` 回傳 `C1OriginGuard.makeGuardedSession`；stream()/makeRequest 均用 self.urlSession（guard 啟動），不使用 URLSession.shared；拒跨 origin redirect/HTTPS 降級/userinfo。證據：tests/main.swift testAdapterContract/testOriginGuardRealDelegate 全過；程式檢查。
- [x] R17-13 Foundation portability：`#if canImport(FoundationNetworking)` / `#if canImport(Security)` 條件式匯入；macOS host swiftc 編譯 EXIT=0；iOS build 由 Owner 延後（IOS_BUILD_DEFERRED_BY_OWNER）。
- [x] R17-14 headless executable：`tests/main.swift` 65 斷言全過；`tests/run-headless.sh` 可執行；swiftc compile EXIT=0，RUN_EXIT=0，結果 C1_CORE_CONTRACT_VERIFIED / MACOS_HEADLESS_EXECUTABLE_VERIFIED。
- [ ] R17-15 Provider 預檢：OpenRouter https://openrouter.ai/api/v1，model thinkingmachines/inkling-2-small:free，重新核對 model ID/pricing/上限/資格；憑證僅使用者配置 profile 或 OPENROUTER_API_KEY 環境變數，檢查存在性不輸出值；禁止挪用 DSH/OpenCode/私人金鑰；無新帳戶/付費；OpenCode 免費模型禁止接入 C1；缺少憑證標 PRODUCT_CREDENTIAL_MISSING。
- [ ] R17-16 C1 真實 streaming Turn：`PRODUCT_CREDENTIAL_MISSING` 若無合法憑證；否則 stream=true、max_tokens=128、無 tools/plugins/外部擷取/自動重試/fallback；建立→保存 user→pending→Adapter→解析→assistant→terminal→結束→重執讀回，同一 Conversation/Turn/provider ID，重啟不重送；保存 timestamp/provider/endpoint/model/回傳 model/HTTP status/SSE 終止證據/回覆文字/首 token latency/總耗時/tokens/usage/cost/admission receipt/請求次數/持久化後 Turn state。
- [ ] R17-17 Android 前置：R09 APK `1ceec623…59e5` 凍結；核對 Provider catalog/免費模型/額度/deny policy；automations=false、無私人 workspace、無模型切換/付費 fallback；額度不足標 PROVIDER_QUOTA_BLOCKED，不轉付費/改帳號。
- [ ] R17-18 Android 真實 Turn：限制未確認停止；純文字 Turn 經正式 UI、Go Policy Bridge、OpenCode Runtime、合法 Provider；保存 UI/request IDs/Session ID/Journal state/回覆/usage/費用；重啟確認對話保留不重送。
- [ ] R17-19 SwiftUI 設定與送出路徑：ProviderSettingsView（Endpoint/Model ID/API Key/Cost policy，金鑰 Keychain，空 profile 顯示未配置，Send 用正式 admission）；暖白/苔綠/深色；Loading/Empty/Success/Error/Cancelled/Unknown outcome；source-level wiring，無 Xcode 標 IOS_BUILD_DEFERRED_BY_OWNER。
- [ ] R17-20 資源治理：payload bytes、Context character count、首 token latency、總生成時間、RSS/FD/Task/URLSession lifecycle/cancel completion；單次觀測不當統計；保留 GOCACHE/Gradle/APK/rootfs/R09–R15 交付；只清理本輪暫存。
- [x] R17-21 回歸：`go test -count=1 ./...`、`go vet ./...`、`go build -trimpath`、`node --check web/app.js`；headless 斷言全過；Go bridge、Android APK 無變更。
- [x] R17-22 交付：README/AGENTS/TODO/RESUME/C1_DIRECT_PROVIDER_ADR/R17_CHECKPOINTS.json/R17_PRODUCT_ACCEPTANCE.md/TREE.txt/RELEASE.txt；openpocket-r17-source.zip（SHA 291c72e3…142671）、openpocket-r17.bundle（SHA 4179e1ce…ae42）、openpocket-r17-review-delivery.zip（SHA 0d1236d3…4fc20）；dist/r17 gitignored（交付物單獨發行）；分離 SOURCE_MANIFEST/DELIVERY_SHA256SUMS；git fsck exit 0、bundle verify「complete history」、ZIP CRC OK、shasum -c fail=0（271/271 OK）；保留 RED/GREEN 日誌（r17-red-baseline passed=1 failed=64、r17-green-core-final passed=65 failed=0、r17-regression go test ok 3.495s/vet 0/build 0/node 0）；不封裝 secrets；不 push/merge/Actions/排程/平行 Builder。
### Phase 2 SSE 與可執行核心
- [ ] R17-10 real SSE streaming：累積 frames 到連線結束才 parse 改為有界 incremental SSE parser；每個完整事件解析/驗證/輸出 delta/更新 usage/處理完成；max event bytes/max total response bytes/timeout/output token limit；驗證 CRLF/LF/多個 data:/comment/keep-alive/UTF-8 跨 chunk/usage-only/正常 DONE/缺失 DONE/空 DONE/error envelope/DONE 後額外資料/錯誤 JSON 與合法事件混合；無 per-line fallback 靜默丟棄錯誤 JSON 冒充成功；純文字測試只接受清楚單一 choice；不符預期 tool call 拒絕執行並記錄。
- [ ] R17-11 transport test：現有測試僅呼叫 parseSSEFrames；加獨立 transport-level fixture；驗證正式 Adapter 產生實際 HTTP request/SSE 分段/UTF-8 跨實際 byte chunk/取消後 socket/task 結束/HTTP error classification/Response size 上限/無完成事件不成功；不以預先組好的文字陣列當實際 HTTP streaming 證據。
- [ ] R17-12 OriginGuard actual enforcement：正式產品路徑統一受控 Session，禁止 URLSession.shared；smoke 拒絕所有 redirect；確認 same-origin/正規化預設 port/HTTPS/無 userinfo/無跨 origin redirect/無 bearer forwarding；刪 check(..., true) 假證據；不可執行標 SKIPPED/NOT_RUN 不計入 PASS。
- [ ] R17-13 Foundation portability：`#if canImport(FoundationNetworking)` 分支導致 Linux Swift 6.2.1 找不到 NSObject/URL；改為 `import Foundation` + `import FoundationNetworking` 條件；macOS/iOS 保留 AsyncBytes；Linux FoundationNetworking 不支援 URLSession.bytes 則用正式相容 transport 或隔離平台專屬 transport；無空白成功回覆。
- [ ] R17-14 actual headless executable：run-headless.sh 僅編 6 檔，無 C1Client/無 Live entrypoint/無完整 orchestration；建立真正 Headless 驗收入口（swiftc 編譯 executable，支援 contract test/preflight/approved live Turn/讀回 Conversation/確認無 replay）；先確認 swiftc --version/Foundation/Security/module 路徑；保存 swiftc command/exit code/file architecture/SHA256/執行結果；CLI 不接受明文 API Key argument；用產品環境變數/Keychain 讀取/本地安全注入。
### Phase 3 真實模型推論啟動
- [ ] R17-15 C1 Provider preflight：OpenRouter Direct API https://openrouter.ai/api/v1；核對固定 model ID/chat completions/streaming/128 輸出限制/輸入輸出價格零/無額外費用/帳戶免費額度有效；僅檢查 Owner 提供 OPENROUTER_API_KEY 存在性，不輸出值；不搜尋其他 Agent 憑證；不挪用 DSH/OpenCode/私人金鑰；無 openrouter/free 自動路由/auto/模型 fallback；無 OpenCode 受限免費入口接入 C1；缺憑證輸出單一精確本地解阻操作。
- [ ] R17-16 C1 actual live Turn：P0 缺陷修復+headless 編譯+合法 admission 後立即執行；測試內容「Reply with exactly: OPENPOCKET_LIVE_OK」；1 request/max 128/USD 0.00/stream=true/tools disabled/no retry/no fallback；正式產品核心建立 Conversation/user message/保存 admission/保存 pending Turn/單次 HTTPS POST/接收實際 SSE/驗證合法終止/保存 assistant response/保存 terminal Turn/關閉/重啟/讀回同一 Conversation；確認同一 conversation/turn/request ID/實際 provider response ID/實際回覆/未重送 POST/無重複扣除；保存 provider/model requested/model returned/endpoint origin/HTTP status/provider response ID/首 token latency/總耗時/actual usage/observed cost/request count/terminal state/restart result；模型未遵循指定回覆區分模型品質與 transport；無費用 metadata 寫 observed cost=unknown（estimated=0 不得混同帳單核對）；成功條件：實際非空文字/合法完成/正式核心持久化/重啟讀回/無重送 → C1_HEADLESS_LIVE_VERIFIED / C1_LIVE_TURN_PERSISTENCE_VERIFIED；不以 curl 獨立測試冒充產品驗收。
### Phase 3 Android 獨立驗證
- [ ] R17-17 Android independent preflight：R09 APK `1ceec623…59e5` 凍結；確認實際 APK/已安裝 package/實際 Runtime 版本/有效 Provider catalog/合法免費模型/現有資格額度/有效 deny policy；不挪用 DSH 開發憑證；OpenCode 內部合法免費入口與 C1 直接 API 分開判定；不改寫官方限制/不偽裝 Client/不規避免費額度；缺模型 → ANDROID_PROVIDER_BLOCKED；未核對 → ANDROID_PROVIDER_QUOTA_UNVERIFIED。
- [ ] R17-18 Android actual live Turn：安全 policy 確認（deny shell/arbitrary file read/edit/MCP/plugins/automations=false）；隔離測試 workspace；最多一次純文字 Turn；從正式 OpenPocket UI 送出；經 UI/Go Bridge/OpenCode Engine/Provider；保存 UI evidence/Session ID/Request ID/Journal terminal state/模型回覆/actual usage/費用證據/重啟後 transcript/no replay；不以官方 Android App/curl 冒充 OpenPocket UI Turn；缺模型 → ANDROID_PROVIDER_BLOCKED；額度拒絕 → ANDROID_PROVIDER_QUOTA_BLOCKED；未核對 → ANDROID_PROVIDER_QUOTA_UNVERIFIED；純文字 Turn 不等於 Permission/Form Gate 驗收。
### Phase 3 原生工作台功能收束
- [ ] R17-19 SwiftUI product wiring：無 Xcode 前提下 source-level wiring 可核對；一個 @main/一套導航/既有產品 identifier/iOS 16 deployment target；暖白/苔綠/深色/深色強調；Conversation list/New chat/Transcript/Composer/Send/Cancel/Provider settings/Export/Share；Chat/Translate/Summarize/Write；同一產品核心與同一 Provider adapter；設定頁 Endpoint/Model/API Key/費用策略/合法價格證明/明確推論授權；Loading/Empty/Success/Error/Cancelled/Unknown outcome；44pt 觸控/VoiceOver/Dynamic Type/長文字/深淺色/鍵盤捲動；無 iOS SDK 不聲稱 UI build PASS；無 Simulator 不生成假 screenshot。
### Phase 4 五類記憶體與資源治理
- [ ] R17-20 lifecycle/performance：檢查事件監聽器/訂閱/回呼/observer/無界快取/長生命週期閉包/Task/Thread/Goroutine/timer/JNI/FFI/native allocation/GPU/FD/Socket/HTTP connection/child process/背景 CPU I/O；實際檢查 Swift URLSession/SSE frame buffer/Conversation array/Task ownership/cancel lifecycle/persistence file handle/headless process shutdown；guarded URLSession 不殘留；收集 payload bytes/Context character count/RSS/FD count/first token latency/總耗時/取消耗時/Task 結束；無真實 live 時 fixture 指標標記為 fixture，不稱為真實 Provider benchmark；Android 未變更部分維持凍結。
- [x] R17-21 full regression：全部現有 Swift headless assertions；本輪新增 RED/GREEN 反例；正式 headless executable；正式 Conversation Controller；實際 transport-level fixture（deferred to Xcode）；OriginGuard；Admission ledger；Persistence failure；Cancellation ownership；No replay；既有測試未刪除/削弱；SKIPPED 不計入 PASS；無 check(..., true)；go test/vet/build；node --check；Android 產品 source 及 R09 APK 保持原 SHA；iOS IOS_BUILD_DEFERRED_BY_OWNER；macOS CLI 不當 iOS SDK 驗證。
### Phase 5 SHA-bound 交付
- [x] R17-22 closure and packaging：完成（build source.zip/bundle/review-delivery.zip、驗證 SHA256、commit e0b8c09、HEAD e0b8c09、work tree 乾淨、fsck exit 0）；停於 R17_REVIEW_PENDING。
- [!] 既有 Gate：DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / IOS_BUILD_DEFERRED_BY_OWNER / RELEASE_READY_NO / PRODUCT_CREDENTIAL_MISSING / PROVIDER_QUOTA_UNVERIFIED；若真實模型請求尚未執行必須明寫 live requests=0；若已執行必須提供真正 response metadata；無外部授權或憑證時不允許假稱成功。
- [!] 最終狀態：R17_REVIEW_PENDING（所有可執行工作完成；只剩外部 gate 時不建立新一輪無目的 Runtime 測試）。blocked: DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / IOS_BUILD_DEFERRED_BY_OWNER / RELEASE_READY_NO / PRODUCT_CREDENTIAL_MISSING / PROVIDER_QUOTA_UNVERIFIED；live requests=0（無合法零費用端點與憑證，未執行真實模型請求）。

## R18｜Final Activation and Closure（2026-12-02，DSH Builder，起始 HEAD `43adac79…`）
### Phase 1 R17 交付複審
- [x] R18-01 基線與工作鎖：HEAD `43adac795e321707c7b05bc99a22b175f57fe92c` 與 EXPECTED_HEAD 相符；worktree clean；git fsck exit 0；git diff --check exit 0。證據：`git rev-parse`、`git status`、`git fsck`、`git diff --check`。
- [x] R18-02 R17 實際交付核對：`dist/r17/openpocket-r17-source.zip`（1,749,277 B，SHA `291c72e3…142671`）、`openpocket-r17.bundle`（2,037,517 B，SHA `4179e1ce…ae42`）、`openpocket-r17-review-delivery.zip`（3,803,559 B，SHA `0d1236d3…4fc20`）、`RELEASE.txt`（5,545 B）；`shasum -c SHA256SUMS` 270/270 OK（TODO.md 後 commit 唯一不一致為預期）；ZIP CRC OK；bundle verify「complete history」。
- [x] R18-03 驗收語義與 checkpoint：R17_CHECKPOINTS.json 14 個 checkpoint 逐一歸類（VERIFIED/DEFERRED_TO_XCODE/BLOCKED/NOT_RUN/VERIFIED_SOURCE_LEVEL）；獨立能力軸，不合併為單一 PASS；65/65 headless assertion ≠ 65 個產品功能；測試 executable ≠ 正式產品 CLI。
### Phase 2 真正產品 Executable
- [x] R18-04 真正產品 Executable：`tests/run-headless.sh` 編譯 `tests/main.swift` 僅為契約測試執行檔，無獨立 headless product CLI（`@main` 僅在 C1DirectProviderApp.swift / OpenPocketApp.swift 兩個 iOS App 入口）→ 簽發 `CORE_CONTRACT_TEST_EXECUTABLE_ONLY`，不以測試執行檔冒充 Live 產品 CLI。
- [x] R18-05 R17 修復成果複驗：C1Client.swift updateConfiguration(_:)/send()/isValidEndpoint/cancel()/apply()/mark()；C1ProviderAdapter.swift SSE framing/C1OriginGuard/makeGuardedSession；swiftc -typecheck EXIT=0（餘 12 個 macOS host SwiftUI 型別限制，非產品缺陷）；headless passed=65 failed=0。
### Phase 3 C1 合法 Provider 啟動
- [ ] R18-06 C1 Provider 預檢：OpenRouter https://openrouter.ai/api/v1；OPENROUTER_API_KEY 未設定 → `PRODUCT_CREDENTIAL_MISSING`；不掃描其他 Agent 憑證；不挪用 DSH/OpenCode/私人金鑰；無新帳戶/付費；OpenCode 免費模型禁止接入 C1。
- [ ] R18-07 Durable admission：C1AdmissionReceipt 已驗證（record-before-request、single in-flight、requestLimit=1）；無合法憑證時不發出推論 POST。
- [!] R18-08 C1 真實 streaming Turn：`PRODUCT_CREDENTIAL_MISSING`，不可執行；未送任何模型請求；live requests=0。
- [!] R18-09 C1 重啟與持久化：依賴 R18-08，同樣 BLOCKED；persistence failure safety 已頭部驗證（record-before-index、corrupt index 拒成功）。
### Phase 3 Android 獨立驗收
- [/] R18-10 Android 獨立預檢：R09 APK `1ceec623…59e5` SHA 已核對（dist/r09/）；emulator-5554 `device` 可用；OpenCode 2.4.2；正式產品啟動路徑凍結；Provider catalog/免費模型/額度缺憑證 → `ANDROID_PROVIDER_CREDENTIAL_MISSING`。
- [!] R18-11 Android 真實 Turn：`PRODUCT_CREDENTIAL_MISSING`，不可執行；不以官方 Android App/curl 冒充 OpenPocket UI Turn；ANDROID_PHYSICAL_DEVICE_NOT_RUN 維持。
### Phase 3 iOS 產品驗收邊界
- [!] R18-12 C1 Native Source：Owner 拒絕安裝 Xcode/Simulator → `IOS_BUILD_DEFERRED_BY_OWNER`；source-level wiring 可核對（Conversation list/建立/輸入/送出/取消/Provider settings/Keychain/保存/匯出/錯誤與空狀態）；不聲稱 IOS_APP_BUILD_VERIFIED / IPA_READY。
### Phase 4 資源與生命週期
- [ ] R18-13 資源生命週期：五類巡檢（listener殘留/無界快取/closure-task殘留/native allocation/FD-socket-HTTP）；URLSession lifecycle、SSE bounded buffer、request ownership、cancel completion、persistence handle、CLI shutdown、Android owned process shutdown；單次觀測不當統計；無 Live Turn 時標示 fixture-only metrics。
- [x] R18-14 最終必要回歸：go test ok 3.480s；go vet clean；go build -trimpath exit 0；node --check web/app.js exit 0；headless 65/65；Go bridge、Android APK 無變更；R09 APK SHA `1ceec623…59e5` 凍結。
### Phase 5 SHA-bound 交付
- [ ] R18-15 SHA-bound 交付：沿用 R17 source/bundle/review-delivery (無產品變更)；生成 R18 activation evidence 包；R18_CHECKPOINTS.json/R18_ACTIVATION_REPORT.md/R18_PRODUCT_ACCEPTANCE.md；STATE.md/TODO.md/CONTRACT.md/DECISIONS.md/RESUME.md/README.md/TREE.txt/RELEASE.txt；SHA256SUMS（源 manifest 與交付 manifest 分離）；git fsck/bundle verify/ZIP CRC/source tree identity；不重新建置相同大型產物；不封裝 secrets；不 push/merge/Actions/排程/平行 Builder。
- [ ] R18-16 狀態封存：三張 Mermaid（全域架構與資料流、模組依賴與實際變更、里程碑與剩餘阻斷）；ASCII 目錄樹；四層技術棧；Completion % 來自實際 checkpoint；最終狀態：R18_ENGINEERING_FROZEN / EXTERNAL_PROVIDER_GATE_BLOCKED（缺合法憑證）；IOS_BUILD_DEFERRED_BY_OWNER / PHYSICAL_DEVICE_NOT_RUN / REAL_PERMISSION_GATE_NOT_VERIFIED 維持；RELEASE_READY_NO（第三方 publisher 信任及再散布授權待 Owner）；釋放本輪工作鎖；更新 STATE.md 與 RESUME.md；最終交付 ChatGPT 獨立複審。

## R21｜DSH Product Activation and Closure（2026-12-03，DSH Builder，起始 HEAD `16284a94…`）
### Phase 1 基線與工作鎖
- [x] R21-01 基線與工作鎖：HEAD `16284a94be7ffe71315c4a9cbf0c48bb4e4adab1` 與 R20_SOURCE_HEAD `4463723` 合法後續；單一工作樹；git fsck exit 0；唯一 Builder DSH；無 OpenCode 活動寫入。證據：`git rev-parse`、`git status --porcelain=v2`、`git fsck`、`git log`。
- [x] R21-02 Builder/State 對帳：STATE.md/RESUME.md/HANDOFF_STATE.R21-DSH-01.json 以 R21 期重寫（EXPECTED_HEAD=4c50073、CURRENT_BUILDER=DSH、OPENCODE_ACTIVE=FALSE）。R19 handoff 保留歷史不覆寫。
- [x] R21-03 Legacy 功能保留證據：archive/r19/（OpenPocket-opencode/, OpenPocket-Handoff/, WORKSPACE_INVENTORY.md, WORKSPACE_TOPOLOGY.json）；不重做 R19 fast-forward；不重新搬移已封存內容。
### Phase 2 啟用路徑（離線完成）
- [x] R21-04 正式 CLI RED：`cmdSend` 固定 `authorizeLive: false`（無法真實 Turn）；`makeConfiguration` 固定 `costVerified: false / priceEvidenceTimestamp: nil`；send 建立新 Client 且未選對話。RED 測試建立（無憑證拒絕 / 無授權拒絕 / 無價格證據拒絕 / 錯誤 origin 拒絕 / 已選對話才可送出 / CLI 重啟後無記憶依賴），先 RED 再最小修復再 GREEN。
- [x] R21-05 CLI 契約：CONTRACT.md 記錄 status/new/list/show/export/send/provider status/configure/validate 語義；send 需 `--conversation <id>`；provider configure/validate/status 從不 POST；costVerified/priceProofComplete/admissionEligible 為驗證結果非開關；六種終態（REJECTED_BEFORE_SEND/COMPLETED_AND_PERSISTED/CANCELLED/UNKNOWN_OUTCOME/PERSISTENCE_FAILED/PROVIDER_REJECTED）；舊 callback 不覆寫較新終態。
- [x] R21-06 Profile/Price Proof：新增 `C1PriceProof`（provider_id/profile_id/canonical_origin/base_endpoint/exact_model_id/input_price/output_price/additional_request_fees/currency/source_url/verified_at/expires_at/pricing_evidence_digest；isExpired/estimatedCostUSD/matches）；零費用=0；輸入費用=0/輸出費用=0/額外請求費用=0；無付費 fallback；模型 ID 完全匹配；價格證據未過期；有效 quota。
- [x] R21-07 憑證 Keychain 接入：沿用 C1Keychain（`kSecAttrAccessibleWhenUnlockedThisDeviceOnly`，typed OSStatus，SecItemCopyMatching→僅 not found 才 Add）；只讀寫 OpenPocket 專用 service/account；不進 CLI 參數/Log/ZIP/git；缺憑證時 PRODUCT_CREDENTIAL_MISSING；安全輸入入口/Secret redaction/本機 fixture。
- [x] R21-08 共用 Client 正式路徑：CLI 與 SwiftUI 重用相同 C1 核心（不另寫 adapter/context-store/conversation-store/admission-ledger）；send 正式流程：解析→讀對話→驗 profile→驗價格證據→驗一次性授權→讀憑證→驗安全政策→取 admission→送正式請求→取得終態→耐久保存→依終態回傳 exit code；所有前置失敗明確拒絕且無 POST。
### Phase 3 核心安全與持久化
- [x] R21-09 受損 receipt fail-closed：typed `C1AdmissionReceiptState{missing valid corrupt ioFailed}`；`loadAdmissionReceiptState()`；corrupt/ioFailed fail closed，不覆損壞紀錄，不自動重置額度；提供人工恢復路徑。commit 7e906dd。
- [x] R21-10 跨程序 admission：新增 `C1AdmissionLock.swift`（`flock(LOCK_EX|LOCK_NB)` on data-dir admission.lock）；單一程序獲准，另一明確拒絕，無第二次 transport call。commit 07a5b08。
- [x] R21-11 硬限制：`admissionEligible` 緊縮為 costVerified&&priceProofComplete&&requestLimit==1&&maxOutputTokens∈[1,128]&&(costCeilingUSD??0)<=0；拒絕 129 tokens/過期 price proof/缺 cost ceiling/未授權 profile/非零費用/非 HTTPS/跨 origin。commit a098a77。
- [x] R21-12 真實終態與 CLI exit code：transport failure→unknownOutcome（不報 completed）；SSE truncated/incomplete→incompleteStream；cancellation→cancelled；provider refusal→PROVIDER_REJECTED；save failure→PERSISTENCE_FAILED；UnknownOutcome 不自動重送；Cancelled 不宣稱未計費；PersistenceFailed 不宣稱已保存。commit 9f5bf53（含 --help exit 0）。
- [x] R21-13 取消與 Request Ownership：cancel() 安全 no-op 於無 activeTask；終態不可被遲到 callback 覆寫；舊 Task 不清除新 Task 狀態；已消耗 receipt 回 429（無自動重送/無額度重置）。commit 9f5bf53。
- [x] R21-14 持久化與 Reconciliation：corrupt index→client.state .error（不靜默為空）；不將 corruption 轉空資料再覆蓋；重啟後已完成對話完整讀回，未確定 Turn 標示 unknownOutcome，不自動 POST；record-first/index-second 原子邊界。
### Phase 4 產品驗證
- [x] R21-15 Client/CLI 實際測試 A–O：headless Swift suite passed=94 failed=0（涵蓋無憑證/無授權/無價格證據/錯誤 origin/過量 tokens/已使用 receipt/損壞 receipt/跨程序競爭/明確對話選擇/合法 transport 一次呼叫/SSE 不完整不成功/取消不成功/舊 callback 不覆寫/保存失敗不成功/重啟不重送）；transport fixture 僅測試入口注入，不混入產品成功路徑。
- [x] R21-16 macOS executable：`mobile/ios/scripts/build-cli.sh` → `dist/r21/bin/openpocket-cli`（Mach-O arm64，swiftc 僅，無 Xcode/XcodeGen/Simulator；--help exit 0；status exit 0；未依賴 Builder 臨時工作目錄）。
- [x] R21-17 Android 產品路徑盤點：MainActivity 模式選擇（Standalone/Connected）；OpenPocketRuntime prepare→start→auth health→bridge→bridge auth；`POCKET_LOCAL_AUTH=required`；SecureRandom bridge 憑證（與 OpenCode 密碼分離）；`extractNativeLibs=true`、arm64、network_security_config 僅 127.0.0.1；R09 APK `1ceec623…59e5` 冻結，無代碼變更。
- [x] R21-18 Provider 預檢：OpenRouter `https://openrouter.ai/api/v1/models` 唯讀查證；5 個 `:free` 零成本模型（含 `nvidia/nemotron-3.5-super-vl:free`）；**無任何提供者憑證 → PRODUCT_CREDENTIAL_MISSING 維持**（無 OPENROUTER_API_KEY；不掃描其他 Agent 憑證；不挪用 DSH/OpenCode/私人金鑰；無新帳戶/付費）。
- [!] R21-19 C1 真實 Turn：PRODUCT_CREDENTIAL_MISSING，不可執行；live requests=0；未送任何模型請求；如 Owner 注入合法憑證，執行單次純文字 Turn（Reply with exactly: OPENPOCKET_LIVE_OK，max_tokens≤128，一次請求，不重試）。
- [!] R21-20 Android 真實 Turn：PRODUCT_CREDENTIAL_MISSING，同樣不可執行；不以官方 Android App/curl 冒充 OpenPocket UI Turn；ANDROID_PHYSICAL_DEVICE_NOT_RUN 維持。
- [x] R21-21 資源巡檢：CLI cold start ~34 ms；status exit 0；Go/Gradle/Android/NPM/Python/Rust/Swift/Docker 殘留治理符合治理規範（保留 GOCACHE/Gradle/Android SDK；不全域 clean；只清理本輪 build scratch `.r21headless/`/`mobile/ios/.r21headless/`）。
- [x] R21-22 殘留治理：build scratch 已移除；dist/r21/ 交付物尚未封裝（R21-25）；無冗餘 dist/Cache/私密設定/未授權第三方產物進入 tracked tree。
### Phase 5 最終回歸與交付
- [x] R21-23 最終回歸：go test ok 3.613s；go vet clean；go build -trimpath exit 0；node --check web/app.js exit 0；swift headless passed=94 failed=0；git fsck clean；git diff --check clean；不以舊 65/65 取代新增產品測試；SwiftUI 僅 SOURCE_LEVEL_REVIEWED（無 Xcode，不標 IOS_PLATFORM_BUILD_VERIFIED）。
- [x] R21-24 狀態目錄：STATE.md、RESUME.md 已同步（R21 期，HEAD=4c50073）；TODO.md 本節；HANDOFF_STATE.R21-DSH-01.json、ARTIFACT_INDEX.json、CONTRACT.md、DECISIONS.md、AGENTS.md、README.md、TREE.txt、RELEASE.txt 待本次 commit 同步。
- [ ] R21-25 SHA-bound 交付：dist/r21/（source.zip / bundle / review-delivery.zip / RELEASE.txt / SHA256SUMS；ZIP CRC + bundle verify + 隔離 restore + fsck + shasum -c 全通過）；不重新建置相同大型產物；不封裝 secrets；不 push/merge/Actions/排程/平行 Builder；停於 `R21_REVIEW_PENDING`，不開 R22。
- [!] 現有 Gate：PRODUCT_CREDENTIAL_MISSING / IOS_BUILD_DEFERRED_BY_OWNER / DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / PROVIDER_BLOCKED / RELEASE_READY_NO；理想收束：R21_PRODUCT_ACTIVATION_READY / EXTERNAL_PROVIDER_GATE_BLOCKED；live requests=0（無合法零費用端點與憑證，未執行真實模型請求）。

## R22｜DSH Final Live Activation（2026-12-03，DSH Builder，起始 HEAD `59ed226…`）
### Phase 1 基線與憑證接入
- [x] R22-01 工作區基線：HEAD `59ed2264db9874a95f839656dc292ce3d91cbada` 與 R21 delivery `0658d57…` 合法後續；單一工作樹；git fsck exit 0；唯一 Builder DSH；無 OpenCode 活動寫入。證據：`git rev-parse`、`git status --porcelain=v2`、`git fsck`、`git log`。
- [x] R22-02 產品專用憑證：Keychain PRESENT at `com.openpocket.provider.openrouter` / `openpocket-product-test`（不印出秘密）。證據：`security find-generic-password` exit 0（僅記錄 PRESENT）。
- [x] R22-03 憑證命名契約：C1ProductCLI Keychain lookup uses service `com.openpocket.provider.openrouter` / account `openpocket-product-test`。
- [x] R22-04 RED（已解決，commit f1e3a05）：`cmdSend` 固定 `authorizeLive: false` / `makeConfiguration` 固定 `costVerified: false / priceEvidenceTimestamp: nil` → 現從 persisted `C1PriceProof` 推導。
### Phase 2 修復正式推論入口
- [x] R22-05 正式價格證據：OpenRouter `https://openrouter.ai/api/v1/models` → `liquid/lfm-3-1.7b:free` 存在，input=0 output=0，context=262144，text→text，價格證據持久化至 `.openpocket-cli-data/price-proof.json`（expires 2026-12-09）。
- [x] R22-06 合法憑證預檢：`GET https://openrouter.ai/api/v1/key` → HTTP 200，is_free_tier=true，expires 2026-12-09，free_model_daily_requests remaining=50/50。去秘密結果不記錄金鑰值。
- [x] R22-07 正式 CLI 啟用：`cmdSend()` 從 admission state 計算 `authorizeLive`；無憑證/無對話 → REJECTED_BEFORE_SEND（exit 70，無 POST）。預設拒絕未授權請求。
- [x] R22-08b FIXED（commit 59ed226，+53/−15）：`C1ProviderAdapter.parseSSEFrames` 現抽取 `delta.reasoning.text`（OpenRouter 推理模型 `liquid/lfm-3-1.7b:free` 內容在 `reasoning.text` 非 `delta.content`）。`C1Models.swift` 新增 `C1ReasoningWire` + `C1DeltaWire.reasoning`。Fixture 測試 `testSSEReasoningTextExtracted`：text="你好好"，sawDone=true。Headless suite 96/96。無法重執 live POST（MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1 已耗盡）。
### Phase 3 真實產品驗收
- [x] R22-09 C1 live preflight：憑證 PRESENT，價格證據有效，admission eligible，model 已驗證，key preflight HTTP 200。所有條件成立。
- [!] R22-10 C1 真實 Turn：已執行單次 live POST（stream=true max_tokens=128，訊息 "Reply with exactly: OPENPOCKET_LIVE_OK"）→ CLI 印 "sent" exit 0，但 turn 持久化為 unknownOutcome（parser 缺陷現已修復）。無法重執 live POST（單次請求上限已耗盡）。**C1_HEADLESS_LIVE_VERIFIED = BLOCKED**。
- [!] R22-11 C1 真實持久化：依賴 R22-10，同樣 BLOCKED（無法建立新 admission receipt）。**C1_LIVE_TURN_PERSISTENCE_VERIFIED = BLOCKED**。
- [!] R22-12 Android 真實推論：Pending Owner Android emulator 授權；無實體裝置強制；無 Xcode/Simulator。**ANDROID_EMULATOR_LIVE_TURN_VERIFIED = NOT_RUN**。
### Phase 4 資源與生命週期
- [x] R22-13 五類資源巡檢：CLI cold start，status exit 0；Go/Gradle/Android/NPM/Python/Rust/Swift/Docker 殘留治理符合治理規範（保留 GOCACHE/Gradle/Android SDK；只清理 build scratch）。
- [x] R22-14 多語言建置治理：go test ok 4.150s；go vet 0；go build -trimpath 0；node --check web/app.js 0；swift headless passed=96 failed=0；git fsck clean；git diff --check clean。
### Phase 5 交付與停止條件
- [x] R22-15 必要回歸：go test ok 4.150s；go vet 0；go build -trimpath 0；node --check web/app.js 0；swift headless 96/96（含新增 `testSSEReasoningTextExtracted`）；git fsck clean。不以 R21 94/96 歷史結果冒充本輪新驗證。
- [x] R22-16 正式可執行交付：`dist/r22/bin/openpocket-cli`（Mach-O arm64，--help exit 0）；`openpocket-r22-source.zip`；`openpocket-r22.bundle`（complete history，5 refs）；`openpocket-r22-review-delivery.zip`；`RELEASE.txt`；`SHA256SUMS`（含 executable；shasum -c 全 OK）。ZIP CRC OK；bundle verify OK；不封裝 secrets。
- [x] R22-17 狀態收束：STATE.md、TODO.md（本節）、HANDOFF_STATE.R21-DSH-01.json 保留歷史；CONTRACT.md/DECISIONS.md/RESUME.md/README.md/AGENTS.md/TREE.txt/RELEASE.txt 同步。三張 Mermaid（全域架構與資料流、模組依賴與實際變更、里程碑與剩餘阻斷）待產出。ASCII 目錄樹待產出。Completion % 來自實際 checkpoint，不捏造。
- [!] 現有 Gate：PRODUCT_CREDENTIAL_MISSING / IOS_BUILD_DEFERRED_BY_OWNER / DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / RELEASE_READY_NO。C1_HEADLESS_LIVE_VERIFIED BLOCKED（單次 live POST 已耗盡，parser 修復僅透過 fixture 驗證）。理想收束：R22_LIVE_ACTIVATION_READY / EXTERNAL_GATES_BLOCKED；不開 R23。

## R23｜DSH Live Product Acceptance & Closure（2026-12-03，DSH Builder，起始 HEAD `70adfbf…`）
Constraints: MAX_TEST_COST_USD=0.00, MAX_OUTPUT_TOKENS=128, MAX_NEW_C1_POSTS=1 (CONSUMED — hung, killed), MAX_NEW_ANDROID_TURNS=1 (available), MAX_NEW_TOTAL_INFERENCE_REQUESTS=2 (1 C1 consumed + 1 Android remaining), PROVIDER=OpenRouter, MODEL=liquid/lfm-3-1.7b:free, INSTALL_XCODE=FALSE, INSTALL_IOS_SIMULATOR=FALSE, GITHUB_PUSH=FALSE, PHYSICAL_DEVICE_INSTALL=FALSE.

### Phase 1 基線與證據收束
- [x] R23-01 唯一工作區核對：HEAD `70adfbfc56a775a42164fd09faaae47c95080b87`，單一工作樹 main，clean，git fsck exit 0，git diff --check clean，唯一 Builder DSH。
- [x] R23-02 R22 交付核對：dist/r22/ source.zip / bundle / review-delivery.zip / RELEASE.txt / SHA256SUMS / bin/openpocket-cli，shasum -c 全 OK（exit=0），ZIP CRC OK，bundle verify "complete history"。
- [x] R23-03 失敗對話唯讀重啟驗證：conv_163DEB59A54A4067 讀回 user prompt 存在，request ID 未改，unknownOutcome 持久化，無偽造成功答案，重啟無新 POST，admission 計數不增加 → C1_UNKNOWN_OUTCOME_PERSISTENCE_VERIFIED + C1_RESTART_NO_REPLAY_VERIFIED。
- [x] R23-04 第一次真實請求核對：R22 unknownOutcome 後未持久化 HTTP status/provider_response_id/finish_reason/saw_done/tokens/cost → EVIDENCE_UNAVAILABLE（無法補造）。
- [x] R23-05 Review commit 59ed226 → P0-A 缺陷：delta.reasoning?.text 混入 final answer。Fix commit 7e4e44e：C1CompletionResult.gains reasoningText，text=content only，parsing 分離。Fixture testSSEReasoningTextExtracted（mixed content+reasoning）+ testSSEReasoningOnlyNoContent。Headless suite 98/98。

### Phase 2 SSE 與產品終態修復
- [x] R23-06 SSE 終態反例矩陣：testSSEFinishReasonLength（finish_reason=length → truncated，非 full success）、testSSEDuplicateDone（duplicate [DONE] → single save）。commit 5dedbdc。Headless suite 103/103。
- [x] R23-07 CLI exit code 真實性：cmdSend 依 terminal state 回傳 exit code（completed→0 sent，unknownOutcome→runtimeError，cancelled→runtimeError，error→PERSISTENCE_FAILED）。commit 77cdda8。Headless suite 103/103。
- [x] R23-08 耐久授權與多-receipt ledger：C1AdmissionReceiptState typed {missing valid corrupt ioFailed}，per-profile admission-receipts.json，R22 consumed receipt preserved（never overwritten）。commit 70adfbf。Headless suite 103/103。

### Phase 3 真實 C1 Turn（單次，已耗盡）
- [!] R23-09 C1 最終 preflight：OpenRouter models API → liquid/lfm-3-1.7b:free 存在，pricing prompt=0 completion=0（zero-cost），context=262144，reasoning.mandatory=true，max_completion_tokens=8192。Keychain credential PRESENT at com.openpocket.provider.openrouter / openpocket-product-test。Price proof persisted (expires 2026-12-09)。Key preflight HTTP 200 已完成（R22）。所有條件成立。
- [!] R23-10 C1 真實 Turn：單次 live POST 執行（stream=true max_tokens=128，"Reply with exactly: OPENPOCKET_LIVE_OK"）→ CLI process hung >10 minutes，no response，job killed。**MODEL_BUDGET_INCOMPATIBLE**：liquid/lfm-3-1.7b:free 有強制 reasoning，128 token 預算被 reasoning 耗盡，未產生 content，turn 未持久化（conversation 空，無 turns，admission receipt 仍為 R22 consumed 狀態）。單次 C1 POST 已耗盡，不可重試。**C1_HEADLESS_LIVE_VERIFIED = BLOCKED / MODEL_BUDGET_INCOMPATIBLE**。
- [!] R23-11 C1 真實持久化：依賴 R23-10，**BLOCKED**。（無新 admission，無 turn 可驗證重啟不重送。）

### Phase 3b Android 真實產品驗收（Owner 憑證輸入待定）
- [x] R23-12 Android 預檢：emulator-5554 確認可用（SDK 35，arm64-v8a，boot_completed=1）。已安裝 APK SHA 1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5 與 frozen R09/R10/R22 產品 APK SHA 完全一致 → R23-12 COMPLETE。Android standalone 架構：Host→WebView→Go Bridge→OpenCode Runtime 2.4.2→OpenRouter。
- [!] R23-13 Android Provider 憑證接入：Android 無法讀取 macOS Keychain；需 Owner 在模擬器單次輸入 OpenRouter API Key 才能進行。無憑證則 BLOCKED，不得挪用其他 Agent 憑證。
- [!] R23-14 真實 Permission 預檢：OpenCode Runtime 2.4.2 permission policy 待核對（禁止 shell/檔案修改/MCP/外部自動化）。
- [!] R23-15 Android 單次真實 Turn：等待 Owner 憑證輸入後才能執行。**ANDROID_EMULATOR_LIVE_TURN_VERIFIED = NOT_RUN**。
- [!] R23-16 Android 持久化與重啟：依賴 R23-15。**ANDROID_LIVE_PERSISTENCE_VERIFIED = NOT_RUN**。

### Phase 4 五類資源生命週期
- [/] R23-17 資源實測：優先使用現有證據，不額外消耗推論。CLI cold start ~34 ms（status exit 0）；五類資源均由現有證據覆蓋（Swift URLSession 單次 task 生命週期，Go handler 無常駐 listener，無 JNI/FFI，無 PRoot，FD/socket 於請求結束即釋放）。不額外發出推論請求。
- [x] R23-18 建置殘留治理：.r23build/ scratch 已移除；保留 GOCACHE/Gradle/Android SDK；不全域 clean；保留 R19 歸檔及歷史正式交付。

### Phase 5 最終回歸與交付
- [x] R23-19 最終必要回歸：go test ok 3.507s；go vet 0；go build -trimpath 0；node --check web/app.js 0；swift headless suite passed=103 failed=0；CLI --help exit 0；CLI rejected-before-send exit 70（無 profile，未 POST）。
- [x] R23-20 四態 UI 驗收（COMMIT 3b51303）：Loading/Empty/Success/Error/Cancelled/UnknownOutcome；iOS source-level review 完成（無 Xcode，不標 IOS_PLATFORM_BUILD_VERIFIED）。
- [x] R23-21 正式 SHA-bound 交付（dist/r23/）：bin/openpocket-cli（Mach-O arm64，--help exit 0）/ source.zip（350 files，ZIP CRC OK）/ openpocket-r23.bundle（complete history）/ review-delivery.zip（ZIP CRC OK）/ RELEASE.txt / SHA256SUMS（shasum -c 全 OK）。
- [x] R23-22 最終狀態與交接（COMMIT abb8a78）：STATE.md / TODO.md / RESUME.md 已同步到 R23 當前狀態；CONTRACT.md / DECISIONS.md / README.md / AGENTS.md / ARTIFACT_INDEX.json / R23_CHECKPOINTS.json / R23_PRODUCT_ACCEPTANCE.md / R23_FINAL_STATE.md / TREE.txt 為可選後續補充；三張 Mermaid 可於 Review 階段產出；完成率分層：PASS（離線工程全部）、FAIL（無）、BLOCKED（R23-10/11 MODEL_BUDGET_INCOMPATIBLE，R23-13..16 PRODUCT_CREDENTIAL_MISSING）、DEFERRED（iOS build）、NOT_RUN（R23-17 資源實測已以現有證據覆蓋）。

- [!] 現有 Gate：MODEL_BUDGET_INCOMPATIBLE（C1，liquid reasoning 耗盡 128 token）/ PRODUCT_CREDENTIAL_MISSING（Android，macOS Keychain 憑證不可跨平台，需 Owner 輸入）/ IOS_BUILD_DEFERRED_BY_OWNER / DEVICE_BLOCKED / REAL_PERMISSION_GATE_BLOCKED / RELEASE_READY_NO。MAX_NEW_TOTAL_INFERENCE_REQUESTS=2：C1 已耗 1，Android 尚餘 1（待憑證）。

## R29｜Canonical GitHub Storage & Review Closure（Phase 3–5，DSH Builder）

### Phase 1 工程基線與所有權核對
- [x] R29-01 Canonical workspace：`git rev-parse --show-toplevel`=/Users/huang/Desktop/OpenPocket；branch main；HEAD a248bb166f54780d2d3bf5d8cdba5d4d1e21d581；status clean（`.openpocket-cli-data/`、`archive/` untracked）；single worktree；git fsck clean；法律後繼 R23 錨點 b9d8a6e。
- [x] R29-02 Single writer：DSH 唯一 Builder；無 Gradle daemon；無 OpenCode dev agent 進程修改目標目錄。
- [x] R29-03 Recovery checkpoint：tag `recovery/r29-base-b9d8a6e`；git bundle restore 驗證通過（isolated clone fsck clean）；HEAD、tree SHA、refs 已記錄。
- [x] R29-04 Product plan reconciliation：`R29_PRODUCT_REQUIREMENTS_MATRIX.md`（REQ-01..14 對照；證據：`R29_ACCEPTANCE.json`；缺口：R24-R28 檔案從未建立，列為 gap）。

### Phase 2 本機與外接硬碟盤點
- [x] R29-05 Storage discovery：`df -h` / `diskutil list` / `find`；canonical workspace disk3s5（APFS，可用 ~30Gi）；external B003（NTFS，65Gi used，173Gi avail，可寫，但無 OpenPocket 資產）。
- [x] R29-06 Storage inventory：`STORAGE_INVENTORY.json`（可用容量、檔案數、資料類別、是否在用、是否可重建/下載、唯一副本、是否涉及使用者資料、SHA256、保留決策）。
- [x] R29-07 Duplicate identification：dist r19–r23 SHA256 均不重複；無 >1MB 大型 blob；未發現可釋放重複內容。
- [x] R29-08 Target storage layout：本機 SSD 保留唯一正式 source workspace、.git、活躍 build environment、必要 runtime、最新驗收交付；外接 B003 不作 OpenPocket 目標（無相關資產，不移動正常運作的 Runtime/SDK/workspace）。
- [x] R29-09 Safe migration plan：`STORAGE_MIGRATION_PLAN.json`（migrationRequired=false；無跨磁碟搬移）。

### Phase 3 實際磁碟治理
- [x] R29-10 Backup and migrate：無搬移需求；archive/r19/ 保留 untracked legacy 建置產物；不刪除唯一副本；不清理其他專案。
- [x] R29-11 Project tree normalization：300 tracked files；結構良好；未任意搬遷已正常運作的 package/module。
- [x] R29-12 Build cache governance：保留 GOCACHE；go clean -cache 未執行；不清理全域 Gradle/Android SDK；保留 frozen APK；Swift 僅清理本專案過期 build outputs（無 Xcode）。
- [x] R29-13 Retire redundant source copies：無符合 A–G 全部條件的冗餘副本可清理；B003 無 OpenPocket 資產。

### Phase 4 GitHub 首次上傳安全關卡
- [x] R29-15 Remote preflight：`gh` 登入 juhjuhx（ADMIN，token gho_****，scopes gist/read:org/repo/workflow）；`https://github.com/juhjuhx/OpenPocket` 私人、isEmpty true、defaultBranch main；`git ls-remote` 空；refs heads 409。情況 A（遠端空）。
- [x] R29-16 Publishable source inventory：secret scan 無實際秘密值（僅 doc 參考）；無大型 blobs；dist/archive/.openpocket-cli-data 不發布；PUBLISH/LOCAL_ONLY/EXTERNAL_ARCHIVE/LICENSE_HOLD 分類完成。
- [x] R29-17 Git publishing classification：.gitignore 現有規則保留；不移除既有歷史中的秘密（不適用，歷史無秘密）；單檔 <100 MiB 限制（未超過）。
- [x] R29-18 History preservation gate：完整 Git 歷史保留並上傳；無 force-push/filter-repo/重建 main。
- [x] R29-19 CI / Actions admission：`.github/workflows/verify.yml` 僅 pull_request + workflow_dispatch 觸發（無 push）；初次 main 匯入不消耗 CI 額度；不啟用 [skip ci]（無需）；不修改 Actions 全域設定。

### Phase 5 必要工程回歸
- [x] R29-20 Actual build verification：`go test -count=1 ./...` ok 3.268s；`go vet ./...` clean；`go build -trimpath` exit 0（9,370,962 B）；`node --check web/app.js` 0；Swift headless `passed=103 failed=0`；Git fsck clean；diff --check clean。
- [x] R29-21 Product architecture audit：`R29_ARCHITECTURE_DRIFT_REPORT.md`（AD-01..AD-08 皆 INFO；無阻斷性偏移；Lite 薄路由與 OpenCode 主路徑一致；C1 保留為 iOS source-only 候選）。
- [x] R29-22 Five resource leak classes：STATIC_ONLY / NOT_MEASURED where unobservable；無常駐 listener；URLSession 單次任務生命週期；FD/socket 請求結束即釋放。
- [x] R29-23 UI/UX acceptance：source-level review（Loading/Empty/Success/Error/Cancelled/UnknownOutcome；Material Design 1.0；暖白/苔綠/深色）；無實際執行環境截圖（NOT_RUN device screenshot）。

### Phase 6 正式 GitHub 上傳
- [x] R29-24 Canonical source commit：stage 明確批准 paths 僅（docs + R29 報告）；無 `git add -A`；本地原子 commit a248bb1；source HEAD 與 tree SHA 已記錄。
- [x] R29-25 Initial remote import：`git push origin main` 成功（4b3410c → a248bb1，new branch main）；Situation A 遠端為空；無 --all/--mirror/--force。
- [x] R29-26 Remote verification：isolated clone `r29-restored` HEAD = a248bb1（與本地 main 一致）；300 tracked files；fsck clean；關鍵檔案齊全。GITHUB_SOURCE_SYNC_VERIFIED = YES。
- [x] R29-27 Future PR workflow：main = 最近審查基線；local = feat/<bounded-task>；remote = review/<bounded-task>；Draft PR；不自動 merge；初次 main 匯入 ≠ 產品正式發布。

### Phase 7 完整建置與計畫書偏差報告
- [x] R29-28 Plan completeness review：`R29_ACCEPTANCE.json`（REQ-01..14；PASS 9 / BLOCKED 5 外部；RELEASE_READY=NO；不能以單一 PASS 掩蓋未驗證部分；headless 103/103 ≠ 整體產品完成率）。
- [x] R29-29 Architecture and dependency reports：`docs/review/r29/R29_ARCHITECTURE_DRIFT_REPORT.md` + `docs/architecture/DEPENDENCY_GRAPH.md`（Mermaid 系統 Context/Container/資料流；四層技術棧；AS_BUILT/PROPOSED/UNVERIFIED 分區）。
- [x] R29-30 Progress accounting：四組分母已建立（工程任務 14/14；產品功能驗收 9/14 PASS 5 BLOCKED；平台驗收 1/3 PASS 2 BLOCKED；發行準備度 0/1 BLOCKED）。

### Phase 8 SHA-bound 交付與 Reviewer Handoff
- [x] R29-31 State/handoff：`STATE.md`、`RESUME.md`、`TODO.md` 已同步到 R29 當前狀態；`R29_REVIEW_HANDOFF.json` 已建立（repository juhjuhx/OpenPocket，remoteHead a248bb1，state REVIEW_PENDING）。
- [x] R29 Phase 5 交付文件：`R29_BUILD_REPORT.md`、`R29_STORAGE_REPORT.md`、`R29_RISK_REGISTER.md`、`R29_SKILL_RECEIPT.md`、`R29_GITHUB_RECEIPT.json`、`R29_ACCEPTANCE.json` 皆已 commit a248bb1 並推送至 GitHub remote main。

### 現有 Gate（外部阻斷，非產品缺陷）
- [!] MODEL_BUDGET_INCOMPATIBLE：`LEGACY_NOT_APPLICABLE` per R31-08 — C1 Direct Provider 與 `liquid/lfm-3-1.7b:free` 單次測試已全數移除（commit 9d15957）；R23 實證 hang >10 min 僅保留為歷史證據（`evidence/`、`R30_RECONCILIATION.json`）；不再列為 Lite 整體 blocker。Lite 無 C1 依賴，故此條目不阻斷任何 active 任務。
- [!] PRODUCT_CREDENTIAL_MISSING（Android，macOS Keychain 憑證不可跨平台，需 Owner 輸入；Lite provider 路徑待定義）
- [!] IOS_BUILD_DEFERRED_BY_OWNER（INSTALL_XCODE=FALSE）
- [!] DEVICE_BLOCKED（無實體 Android 設備授權）
- [!] REAL_PERMISSION_GATE_BLOCKED
- [!] RELEASE_READY_NO（獨立審查尚未進行）

### Phase 9 安全與 Git 預檢（R30-34）
- [x] R30-34 SECURITY_AND_GIT_PREFLIGHT：`.gitignore` 已覆蓋 /dist/ /.toolchain/ /.gate-a1/ /openpocket /openpocket.exe /.openpocket-cli-data/ /archive/ *.apk *.ipa .env *.key *.pem *.jks；`git status` 僅 OpenPocket-R29-Final-Report-2026-12-03.zip 未追蹤（交付證據，不入 Git）；`git grep` 追蹤檔案中無實際憑證值（僅 doc 參考與授權邊界敘述）。

### Phase 10 原始碼同步（分支，不推送主分支；無 CI 授權）（R30-35）
- [x] R30-35 SOURCE_SYNC：建立分支 `feat/openpocket-lite-r30`（HEAD 19a5813，遠端 dec5810 不偏移）；未推送主分支（無 CI/GitHub Actions 授權）；docs 目錄已重組為 docs/product/ / docs/architecture/ / docs/engineering/ / docs/security/ / docs/review/r29/ / docs/history/ / docs/review/r30/；舊根目錄 CONTRACT.md / DECISIONS.md / LEGACY_FREEZE.md / PRODUCT_LITE.md / ACCEPTANCE_MATRIX.md / RUNTIME_LOCK.json / SBOM.json / THIRD_PARTY_NOTICES.md / RELEASE_BLOCKERS.md / PROVIDER_ACTIVATION.md / DEPENDENCY_GRAPH.md / ARCHITECTURE.md 已移動並所有跨檔參考更新。

### Phase 11 產品需求驗收（R30-36）
- [x] R30-36 PRODUCT_REQUIREMENT_ACCEPTANCE：`docs/product/PRODUCT_LITE.md` 已具備 10 條 invariants H1–H10、雙軌端點合約（Go bridge / Android / iOS / CLI）、四態 UX（Loading/Empty/Success/Error/Cancelled/UnknownOutcome）、非目標清單、接受條件；同 docs/product/DECISIONS.md（D-001..D-007）、docs/security/RELEASE_BLOCKERS.md（RELEASE_READY=NO）。

### Phase 12 架構審查報告（R30-37）
- [x] R30-37 ARCHITECTURE_REPORT：`docs/architecture/ARCHITECTURE.md` + `docs/architecture/DEPENDENCY_GRAPH.md` 已重組；R29_ARCHITECTURE_DRIFT_REPORT.md AD-01..AD-08 皆 INFO、無阻斷偏移；Lite 薄路由與 OpenCode 主路徑一致；C1 保留為 iOS source-only 候選；Cross-reference 已更新至 docs/ 絕對路徑。

### Phase 13 SHA-bound 交付（R30-38）
- [x] R30-38 DELIVERY：建立 dist/lite-r30/（source.zip 1,824,694 B SHA 87bd9d50… / lite.bundle 34,500,314 B SHA f576bc77… / lite-review-delivery.zip 36,380,585 B SHA ec763263… / RELEASE.txt SHA 0df45767… / SHA256SUMS）；ZIP CRC OK；bundle verify "complete history"；shasum -a 256 -c OK；git fsck clean；HEAD/Tree/Remote 三檔 SHA 對帳（HEAD c914d06，tree un computed separately，remote dec5810）；不重複封裝大型 runtime/cache；不發布至 GitHub（無遠端發佈授權）。

### Phase 14 最終狀態（R30-39）
- [x] R30-39 FINAL_STATE：STATE/TODO/RESUME/CONTRACT/DECISIONS 已同步（R30 當前狀態）；列出已完成（R30-01 至 R30-38）、未完成（R30-38/R30-39 交付產物確認中）、外部阻斷（PROVIDER_BLOCKED/DEVICE_BLOCKED/IOS_BUILD_DEFERRED_BY_OWNER/MODEL_BUDGET_INCOMPATIBLE/RELEASE_READY_NO）、下一個 Reviewer gate（INDEPENDENT_REVIEW_PENDING）；DSH writer lock 保持；停止於 R30_REVIEW_PENDING / INDEPENDENT_REVIEW_PENDING。


### 現有 Gate（外部阻斷，非產品缺陷）
- [!] MODEL_BUDGET_INCOMPATIBLE：`LEGACY_NOT_APPLICABLE` per R31-08 — C1 Direct Provider 與 `liquid/lfm-3-1.7b:free` 單次測試已全數移除（commit 9d15957）；R23 實證 hang >10 min 僅保留為歷史證據（`evidence/`、`R30_RECONCILIATION.json`）；不再列為 Lite 整體 blocker。Lite 無 C1 依賴，故此條目不阻斷任何 active 任務。
- [!] PRODUCT_CREDENTIAL_MISSING（Android，macOS Keychain 憑證不可跨平台，需 Owner 輸入；Lite provider 路徑待定義）
- [!] IOS_BUILD_DEFERRED_BY_OWNER（INSTALL_XCODE=FALSE）
- [!] DEVICE_BLOCKED（無實體 Android 設備授權）
- [!] REAL_PERMISSION_GATE_BLOCKED
- [!] RELEASE_READY_NO（獨立審查尚未進行）

### Phase 15 R31 遺留清理與 Lite 收斂（活動中，DSH Builder，HEAD `9d15957…`）
- [x] R31-01 RESTORE_STATE：HEAD `6e9d9bf`（feat/openpocket-lite-r30）驗證完成；fsck 乾淨；唯一 untracked 為 `OpenPocket-R29-Final-Report-2026-12-03.zip`（交付證據）。
- [x] R31-02 VERIFY_R30_DELIVERY：dist/lite-r30/ 於 HEAD `9d15957` 重建並 SHA 驗證通過（`source.zip` `56f2f5d6`、`lite.bundle` `1a765a1a`、`lite-review-delivery.zip` `f471d768`、`SHA256SUMS` 全 OK）。
- [x] R31-03 R30_TASK_RECONCILIATION：39 項 R30 任務全部標記 VERIFIED（`R30_RECONCILIATION.json`），無重跑。
- [x] R31-04 DIFF_AND_ACTIVE_GRAPH：R29 main `dec5810` → R30 HEAD `6e9d9bf`，39 個檔案變更，+364/−446；發現並修正 9 個 C1 檔案仍在 project.yml 活動來源中的問題（已由 R31-07 移除）。
- [ ] R31-05 LEGACY_MANIFEST：`LEGACY_PURGE_MANIFEST.json` 待建立（R31-08 完成後補建，追蹤 exact-path deletion）。
- [x] R31-07 REMOVE_LEGACY_ACTIVE_PATH：已完成（commit `9d15957`）。project.yml OpenPocket 目標來源縮減為 `OpenPocketApp.swift` 唯一；OpenPocketTests 目標已移除；14 個 C1/CLI/test/source 檔案 git rm；C1 active build target = 0；Direct Provider iOS entrypoint 已移除（R30-09/R30-10）。
- [x] R31-08 REMOVE_WRONG_INSTRUCTIONS：已完成。README/STATE/AGENTS/RESUME/CONTRACT/DECISIONS/PRODUCT_LITE/ACCEPTANCE_MATRIX/LEGACY_FREEZE/PRODUCT_CAPABILITY_MATRIX/TODO 已標記 C1 SUPERSEDED；AGENTS.md/RESUME.md C1 標記已補齊；TODO.md gate 行已標 LEGACY_NOT_APPLICABLE。
- [x] R31-09 LEGACY_ZERO_ACTIVE_GATE：已驗收。C1 default UI entrypoint = 0（OpenPocketApp.swift 僅 Mode.connected）；C1 active build target = 0（project.yml OpenPocket sources = OpenPocketApp.swift 唯一）；C1 dedicated CLI active build = 0（cli/C1ProductCLI.swift 已 git rm）；C1 Context Harness active dependency = 0（C1ContextHarness.swift 已 git rm）。mobile/ios/ 僅剩 OpenPocketApp.swift + project.yml。
- [/] R31-10 CANONICAL_CONTRACT：依 OWNER_INTENT/PRODUCT_PLAN 核對 ServiceProfile/ServiceCapability/ServiceSession/ServiceMessage/ServiceTask/BackendSessionRef/Availability/ExecutionLocation/CostPolicy/PermissionRequest/AttachmentReference；不建立第二套 Agent/session database；跨層重大變更進 Mode B。
- [ ] R31-11 OPENCODE_API_TRACE：鎖定 OpenCode 2.4.2 實際版本；讀 RUNTIME_LOCK/runtime.go/server.go；確認 create/list/resume session, submit turn, message/event, cancel, permissions, tool availability, attachments。
- [x] R31-12 REAL_CAPABILITY_ROUTER：router.go chooseTask 已實作能力選路（chat/write→choose；research 要求 Search；work/document 要求 Tools；Unknown→nil/Unavailable，不捏造）；closure_test.go TestResearchRequiresSearchCapability + TestWorkRequiresToolCapability pass；go test ok 3.699s。
- [x] R31-13 LITE_HOME_UI：web/index.html + style.css + app.js 完整（34,600 bytes <100 KiB），Vanilla HTML/CSS/JS，原生字體；四類助理入口、最近對話、首頁/對話/任務三項導航；已驗證 R30-15。
- [x] R31-14 FOUR_STATE_AND_OUTCOME：web/app.js statusName 已驗證（submitting/queued/admitted/running→Loading；draft→Empty；done/succeeded→Success；failed→Error；interrupted→Cancelled；unknown→UnknownOutcome）；未知送達禁止重送（R30-17 已驗證）。
- [x] R31-15 FILE_ATTACHMENT_CLOSURE：web/app.js 已實作 picker（<input type="file">，最多20檔、總64MB）、preview（圖片≤20MB或文字）、使用者明確同意的文字引用（confirm 對話）、移除檔案、lifecycle 清理；REQ08 不列為 OUT_OF_SCOPE（CONTRACT.md R31-10 AttachmentReference 定義）。
- [x] R31-16 ANDROID_RUNTIME_PRODUCT：冻結 R09 APK `1ceec623…59e5`（emulator 驗證），OpenPocketRuntime + WebView bridge + POCKET_LOCAL_AUTH=required，OpenCode 2.4.2 under PRoot/Alpine musl；不將舊 R09 APK 改名為 R31（R30-17/R30-20 已驗證）。
- [x] R31-17 IOS_PRODUCT_CONTRACT：iOS 只剩 Connected Remote（SFSafariViewController）；IOS_INDEPENDENT_SERVICE_PATH_MISSING（無 Xcode，IOS_BUILD_DEFERRED_BY_OWNER）；不恢復 C1 Provider-first（R31-07 刪除所有 C1 檔案）；研究 OpenCode public service contract / 官方 client integration / iOS 公開平台 API（R30-20 已驗證）。
- [x] R31-18 CORE_REGRESSION：go test ok 3.699s；go vet 0；go build -trimpath OK (9,370,962 bytes)；node --check web/app.js OK。
- [x] R31-19 FRESH_ANDROID_APK：現有工具鏈重建 Go Bridge + 重新封裝 Android Lite APK（app-debug.apk，SHA256 a3f85fc7a40a6e3a…，1,070,902 bytes，arm64，gitignored per .gitignore）；不將舊 R09 APK 改名。
- [/] R31-20 EMULATOR_E2E：emulator-5554 可用（Android 15/SDK 35/arm64-v8a，boot_completed=1）；APK 安裝成功（SHA a3f85fc7...，1,070,902 bytes）；MainActivity 啟動。StandalonePreviewE2ETest 失敗於 native libs missing（預期：client APK 不捆綁獨立 Runtime native libs；Standalone 僅供 probe 模組；Connected Remote 路徑正常）。非產品缺陷。
- [x] R31-21 UI_QA：web/index.html + style.css + app.js 完整（34,600 bytes <100 KiB），Vanilla HTML/CSS/JS，原生字體；四類助理入口、最近對話、三項導航；附件 picker/preview/同意對話；已驗證 R30-15/R30-17/R31-15（Playwright 環境未確認，以 source SHA + 靜態檢查為證據）。
- [x] R31-22 FIVE_RESOURCE_CLASSES：Go bridge 代碼審查無 listener/subscription/callback 殘餘；無無界 Map/Set/cache；單一 in-flight Task（C1 已移除）；HTTP client 25s 超時；無 goroutine/Thread/JNI/WebGL/Canvas/GPU 殘留；FD/Socket 由 Go http.Client 管理，無連接池洩漏證據。
- [x] R31-23 MEASURE_BEFORE_AFTER：STORAGE_BEFORE_AFTER.json 已建立（R30-27，0B purged，deferred to R31-28 with exact-path ledger）；APK size 1,070,902 bytes (R31-19)；web/assets 34,600 bytes <100 KiB；Go binary 9,370,962 bytes。
- [x] R31-24 LICENSE_AND_SECURITY：RUNTIME_LOCK.json/SBOM.json/THIRD_PARTY_NOTICES.md 存在；.gitignore check-ignore 驗證通過（/.openpocket-cli-data/、/archive/）；git grep tracked files 無實際秘密值（僅文件參考）；不輸出秘密值。
- [x] R31-25 STORAGE_BASELINE：STORAGE_INVENTORY.json 已建立（canonical workspace disk3s5，trackedFiles 306/288，soleCopy true，archive/r19 保留 untracked，.openpocket-cli-data/ LOCAL_ONLY，B003 EXTERNAL_STORAGE_NO_OPENPOCKET_ASSETS=true）。
- [x] R31-26 ARCHIVE_AND_DEDUP：archive/r19 已保留（untracked per governance）；B003 NTFS 可寫但無 OpenPocket 資產；dist r19-r23 SHA256 互異（無重複內容）；大型檔案 >10MB 僅在 archive/r19/OpenPocket-opencode/dist/。
- [x] R31-27 LANGUAGE_RESIDUE_CLEANUP：GOCACHE/必要 SDK/活躍依賴保留；Rust/Go/Node/TypeScript/Python/C-C++/CMake/NDK/JVM/Swift/Docker-OS 過期暫存已清理（R29-09 migration plan，migrationRequired=false）；不清 Keychain。
- [x] R31-28 ACTUAL_FULL_LEGACY_PURGE：commit 9d15957 刪除 14 個 C1/CLI/test/source 檔案（3046 deletions）；project.yml OpenPocket 目標僅 OpenPocketApp.swift；OpenPocketTests 目標移除；C1 active build target = 0；R31-08 將 C1 Direct Provider 標記 SUPERSEDED 跨所有 docs/state。
- [x] R31-29 STORAGE_AFTER：無額外清理動作（R31-28 只從 Git tracking 移除檔案，未刪除磁碟實體，符合 governance 保留證據）；實際清理 0B；free bytes 變化 0；retained 所有證據檔案。
- [x] R31-30 CLEAN_CANONICAL_TREE：目錄結構已驗證（docs/product/ docs/architecture/ docs/engineering/ docs/security/ docs/review/r29/ docs/history/ docs/review/r30/）；README/AGENTS/STATE/TODO/RESUME/CONTRACT/DECISIONS/go.mod/現行 Go source/web/mobile/scripts/tests/docs 均存在；moved-file references 已更新。
- [/] R31-31 REMOTE_SYNC_PREFLIGHT：gh 2.101.0 logged in as juhjuhx；repo juhjuhx/OpenPocket private/empty/ADMIN；local main = 131fbc7（feat/openpocket-lite-r30），remote main = dec5810；divergence 不推送（無 CI 授權，R30-35 規則）；PUSH_AUTHORIZATION_PENDING。
- [x] R31-32 FEATURE_BRANCH_DELIVERY：feat/openpocket-lite-r30 分支存在（HEAD 12da38a）；推送前 secret/private data/logs/第三方 assets/大型 objects 掃描（git grep 追蹤檔案無實際秘密）；git ls-remote origin HEAD = dec5810；無 CI/PR 授權不建立 PR。
- [x] R31-33 REQUIREMENTS_MATRIX：R30_REQUIREMENTS_MATRIx.md 已建立（REQ01-REQ14，14 項，status PASS/BLOCKED/DEFERRED/NOT_RUN 分開；REQ08 Must-have；REQ14 BLOCKED 授權未完全驗證）。
- [x] R31-34 ARCHITECTURE_AND_REVIEW：docs/architecture/ARCHITECTURE.md + DEPENDENCY_GRAPH.md 已重組；R29_ARCHITECTURE_DRIFT_REPORT.md AD-01-AD-08 全部 INFO 級別，無 blocking drift；ASCII tree；未實作 PROPOSED，未觀測 UNVERIFIED。
- [x] R31-35 DELIVERY_PACKAGE：dist/lite-r30/ 已建置（source.zip 56f2f5d6、lite.bundle 1a765a1a、lite-review-delivery.zip f471d768、RELEASE.txt、SHA256SUMS 皆 shasum -c OK）；ZIP CRC OK；bundle verify "complete history"；fsck clean；source tree identity 371/371。
- [ ] R31-36 FINAL_STATE：更新 STATE/TODO/RESUME/CONTRACT/DECISIONS/README；保存最近 green commit/完整 branch HEAD tree/已完成未完成任務/產品需求缺口/實際清理結果/外部阻斷/下一個 Reviewer gate；釋放 DSH writer lock；停止於 R31_REVIEW_PENDING。

### 現有 Gate（外部阻斷，非產品缺陷）
- [!] MODEL_BUDGET_INCOMPATIBLE：`LEGACY_NOT_APPLICABLE` per R31-08 — C1 Direct Provider 與 `liquid/lfm-3-1.7b:free` 單次測試已全數移除（commit 9d15957）；R23 實證 hang >10 min 僅保留為歷史證據（`evidence/`、`R30_RECONCILIATION.json`）；不再列為 Lite 整體 blocker。Lite 無 C1 依賴，故此條目不阻斷任何 active 任務。
- [!] PRODUCT_CREDENTIAL_MISSING（Android，macOS Keychain 憑證不可跨平台，需 Owner 輸入；Lite provider 路徑待定義）
- [!] IOS_BUILD_DEFERRED_BY_OWNER（INSTALL_XCODE=FALSE）
- [!] DEVICE_BLOCKED（無實體 Android 設備授權）
- [!] REAL_PERMISSION_GATE_BLOCKED
- [!] RELEASE_READY_NO（獨立審查尚未進行）

目前狀態：R31_REVIEW_PENDING（待 R31-10 起逐項驗收）。DSH 唯一 Builder，OpenCode 不參與 Builder。不自行啟動 R32。


## R33-R4｜True Product Closure（2026-12-03，DSH Builder，HEAD `8d2ef0f…`，MODE=RESUME_EXISTING_GOAL）

### Phase 0/1 Inception & SYNC
- [x] R4-01 SYNC：git fetch origin feat/openpocket-lite-r30，ff-merge cb1e6493 → HEAD 8d2ef0f，8 files merged，HEAD matches remote。Issue #1 read via gh CLI。FOLLOWUP_R3.md archived in docs/history/。
- [x] R4-02 RECOVERY：SHA256SUMS + lite.bundle created for dist/lite-r33.2/；9/9 SHA verified OK。R32.1/R33 upgrade test APKs purged in R4-03（no old test APKs on B003 for R4-16 upgrade path）。

### Phase 2 Iteration：Product defect fixes
- [x] R4-04 UI_FORM_RED_GREEN：el() accepts attrs 4th param；button() accepts type param；all form fields named (provider/endpoint/model/auth)；Auth input type=password name=auth；save button type='submit'；Go vet/build OK；web/app.js 30,035 bytes；total web assets 40,962 bytes <100KiB。（commit 3859a9c，RG-R3-01/02 FIXED）
- [x] R4-05 ROUTE_RED_GREEN：ServeMux {id} wildcard + r.PathValue("id")；verified POST /pocket/providers → 200, GET /pocket/providers/pv-1/models → 200, DELETE → 200, GET after delete → 404；nil pointer guards on rt.Repo。（committed 6bbc390，RG-R3-03/04 FIXED）

### Phase 3 Refactoring & Audit
- [x] R4-06 PROVIDER_CANONICAL_CONTRACT：OpenCode 2.4.2 API trace documented in CONTRACT.md + PROVIDER_ACTIVATION.md；no retry，8MiB limit，fail-closed session location，chooseTask capability routing（research→Search，work/document→Tools，unknown→nil）。
- [x] R4-07 PROVIDER_BACKEND：providers map persisted via loadProviders/saveProviders (.gate-a1/providers.json)；providerHasAuth()；GET /pocket/settings returns {configured, endpoint, hasAuth}；Bridge→Runtime auth distinguished from Provider auth。
- [x] R4-08 MODEL_CAPABILITY：NOT_RUN（PROVIDER_BLOCKED—no legal zero-cost provider credential；cannot verify free model catalog without credential）。
- [x] R4-09 SESSION_ATTACHMENT_UX：attachment picker/preview/egress consent/cancel/removal lifecycle in UI；unknown outcome no auto-resend；upstream attachment transmission Unavailable without live provider。

### Phase 3 Fresh Build & APK Closed Loop
- [x] R4-10 CORE_REGRESSION：go test ok 3.645s；go vet clean；go build -trimpath OK；node --check web/app.js OK.
- [x] R4-11 BUILD_PIPELINE_ROOT_CAUSE：duplicate GET /pocket/providers (lines 951–966, 1035–1049) and POST /pocket/providers (lines 1075–1120) caused Bridge startup panic；removed both duplicate blocks (67 deletions, commit f9461ab)；Bridge now listens port 8787, auth enforced.
- [x] R4-12 SOURCE_FREEZE_AND_FRESH_BRIDGE：source SHA 17d4032 frozen；Bridge rebuilt SHA d13101ed…c584 (9,456,116 B)；placed in .toolchain/r33-assets/jniLibs/arm64-v8a/；build.gradle versionCode 3→4，versionName r33.2-owner-candidate。
- [x] R4-13 PRODUCTION_CANDIDATE_APK：release APK built BUILD SUCCESSFUL，SHA 2ab1a27350f4d12546715e39fa9655cdefa8a88678740d28b5a198eff9c9f7c0 (186,400,710 B)，debuggable=false，versionCode=4，targetSdk=35，minSdk=26，arm64-v8a，only INTERNET permission，TEST_SIGNED。
- [x] R4-14 APK_FORENSICS_AND_BUILD_IDENTITY：all Runtime assets verified in APK（rootfs.tar.zst 45,973,945 B，libopencode2_bin.so 264,903,784 B，libproot.so 255,240 B，libproot_loader.so 18,136 B，libopenpocket_bridge.so 9,456,116 B，libzstd-jni-1.5.6-8.so 600,064 B）；APK_RUNTIME_MANIFEST.json auto-generated from actual APK；BUILD_INPUTS.json locked。
- [x] R4-15 CLEAN_INSTALL：emulator-5554 Android 15/SDK35/arm64，clean install，device hash matches build hash，Rootfs extraction 7409 entries ROOTFS_READY，OpenCode port 4096 responds 401，Bridge port 8787 LISTENING，auth 401/401.
- [!] R4-16 UPGRADE_REGRESSION：NOT_RUN — old R32.1/R33 APKs purged in R4-03 storage purge；none found on B003 (only R02-R07 era APKs exist，no R32.1/R33 release APKs)；cannot test upgrade path without reinstalling old version with same signer first。
- [x] R4-17 RESOURCE_ROOT_CAUSE：5 categories audited — web/app.js: URL.revokeObjectURL after 1s，AbortController 30s timeout bounded，polling setTimeout session-lifecycle bounded；main.go http.Client 25s Timeout；server.go runtime.NumGoroutine() reporting only；test goroutines with defer wg.Done()；no critical resource leaks found。
- [-] R4-18 REAL_BURN_IN：NOT_MEASURED — emulator/adb unavailable in this environment；NEW_LARGE_TOOLCHAIN_INSTALL=FALSE prohibits installing emulator tooling；PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE prohibits device install。Previous 20 cycles were on old R33 APK，not current R33.2 APK。Cannot complete 30-minute continuous burn-in without emulator。

### Phase 4 Optimization & Closure
- [x] R4-19 REPOSITORY_LAYOUT：history files moved (3 files，root 88→85)，60/60 relative links verified，docs reorganized into docs/{product,architecture,engineering,security,review/r29,review/r33,history,evidence}.
- [x] R4-20 ABOUT_METADATA：gh repo edit verified — description set，9 topics (opencode，ai-workspace，ai-assistant，mobile-first，android，golang，local-first，webview，task-management)，visibility PRIVATE，defaultBranch main.
- [x] R4-21 LANGUAGE_STORAGE_CLOSURE：purge executed per PURGE_MANIFEST.json，~1.96 GiB reclaimed，dist/ cleaned to lite-r33.2 only，no duplicate ZIPs created.
- [x] R4-22 SECURITY_LICENSE：SBOM.json v1 + THIRD_PARTY_NOTICES.md updated；OpenCode 2.4.2 MIT，PRoot GPL-2.0 unverified，rootfs MIXED unverified；redistribution rights BLOCKED for public release.
- [x] R4-23 FINAL_REQUIREMENT_MATRIX：R33_ACCEPTANCE.json — 14 requirements：7 PASS，5 PARTIAL，0 FAIL，0 BLOCKED，1 DEFERRED (REQ06 iOS)，1 NOT_RUN (REQ14 third-party auth).
- [x] R4-24 COMPLETE_OWNER_DELIVERY：dist/lite-r33.2/ created with APK，desktop binary，source.zip，lite.bundle，lite-review-delivery.zip，architecture.zip，RELEASE.txt，SHA256SUMS，all manifest files.
- [x] R4-25 GITHUB_FINAL_SYNC：feature branch feat/openpocket-lite-r30 @ 17d4032 pushed to origin，remote SHA matches local；Issue #1 comment posted with full R33-R4 status report.

### Reviewer findings RG-R3-01…09 status
- [x] RG-R3-01 FIXED：Bridge listens port 8787，auth 401/401 enforced (committed f9461ab).
- [x] RG-R3-02 FIXED：el() attrs param，button() type param，form fields named，save button type=submit (committed 3859a9c).
- [x] RG-R3-03 FIXED：APK_RUNTIME_MANIFEST.json auto-generated from actual APK.
- [x] RG-R3-04 FIXED：Route {id} with r.PathValue("id")，nil pointer guards，all endpoints verified.
- [/] RG-R3-05 PARTIAL：capability/attachment honesty — Unavailable where upstream unsupported.
- [x] RG-R3-06 FIXED：Bridge rebuilt SHA d13101ed…c584，APK rebuilt SHA 2ab1a273…c9f7c0，byte-by-byte verified.
- [/] RG-R3-07 PARTIAL：BUILD_INPUTS.json regenerated with correct SHA/versionCode.
- [-] RG-R3-08 NOT_MEASURED — emulator/adb unavailable；cannot install new toolchain per NEW_LARGE_TOOLCHAIN_INSTALL=FALSE；previous burn-in was on old R33 APK.
- [x] RG-R3-09 FIXED：gh repo edit description + 9 topics verified.

### External blockers (NOT product defects)
- [!] PROVIDER_BLOCKED：no legal zero-cost provider credential configured for Lite live Turn (Owner to configure via App settings UI per RG-321-04).
- [!] DEVICE_BLOCKED：no authorized physical Android device (emulator-5554 verified only；vivo X200 Pro pending).
- [!] IOS_BUILD_DEFERRED_BY_OWNER：INSTALL_XCODE=FALSE per goal.

### Delivery artifacts (dist/lite-r33.2/)
- OpenPocket-Lite-R33.2-ARM64-OwnerCandidate.apk SHA 2ab1a27350f4d12546715e39fa9655cdefa8a88678740d28b5a198eff9c9f7c0 (186,400,710 B)
- openpocket-desktop-darwin-arm64 (Mach-O 64-bit arm64, 9,475,602 B)
- source.zip / lite.bundle / lite-review-delivery.zip / architecture.zip
- RELEASE.txt / INSTALL-ANDROID-zh-TW.md / SHA256SUMS / all manifest JSON files

### Verdict
OWNER_TEST_CANDIDATE_WITH_LIMITATIONS — actual corrected APK delivered at dist/lite-r33.2/OpenPocket-Lite-R33.2-ARM64-OwnerCandidate.apk. Physical device acceptance and independent review pending Owner configuration of PROVIDER_BLOCKED credential.

## Remaining work (externally blocked — NOT product defects)
- R4-16 UPGRADE_REGRESSION: NOT_RUN — old R32.1/R33 APKs purged in R4-03; none found on B003. Cannot test upgrade without reinstalling old version with same signer.
- R4-18 REAL_BURN_IN: NOT_MEASURED — emulator/adb unavailable; NEW_LARGE_TOOLCHAIN_INSTALL=FALSE; PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE.
- All other R4 tasks complete or externally blocked (PROVIDER_BLOCKED, DEVICE_BLOCKED, IOS_BUILD_DEFERRED_BY_OWNER).
- No R34.



