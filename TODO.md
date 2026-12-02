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
- [ ] C1 macOS/Xcode：`mobile/ios/build.sh`，XcodeGen 版本與 simulator 測試；修實際編譯錯誤。驗證正確憑證、私有 HTTPS、外部導航、local network 權限、背景與檔案分享。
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
- [ ] iOS C1 實作 `OWNER_APPROVAL_PENDING`；待 Owner 明確授權與 cost cap 才另立 Gate C。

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
