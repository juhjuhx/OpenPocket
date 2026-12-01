# R08_DIAGNOSIS.md — Runtime 根因定位與同機驗收

狀態：RUNTIME_CLOSURE_VERIFIED_ON_EMULATOR（DSH Builder 2026-12-01 fresh 重跑確認；§1–§5 為原 OpenCode Builder 診斷記錄，§6 為 DSH 接手後的最終 E2E 證據，§7 為接手對帳與一項測試修正）；本文只記錄已實際執行的命令與結果。

## 1. P0-A 基線對帳

- HEAD（本輪起點）：`3a1b2c92b8bd95d61f5726e4cf2ae7550faccccb`，parent `647413482c15b1613b0ad41f1498ab025ae8adbf`。
- `git status --short` 起點為空；`git fsck --full` exit 0。單一 Builder。
- 授權範圍：既有 emulator（Android 15 / SDK 35 / arm64-v8a）；真機仍 DEVICE_BLOCKED。

## 2. P0-B 既有 APK 直接檢查（未先 rebuild）

| 項目 | 預期 | 實測 |
|---|---|---|
| R07 Probe APK SHA256 | `7adca26f…b90e` | `7adca26f0a27266f49ef2b46ff65a75631dc8d17a468e40fa177d682a076b90e`（64 字元） |
| bytes | 344,990,014 | 344,990,014 |
| APK CRC | — | `unzip -tqq` 0 |
| `assets/runtime/rootfs.tar.zst` | `64941a3f…24a8` / 45,973,945 | 完全一致 |
| `lib/arm64-v8a/libopenpocket_bridge.so` | `60267f85…afb` / 6,357,144 | 完全一致 |
| 原始 `runtime-rootfs.tar.xz` | `b8fd57b6…ad2b2` | 一致（隔離暫存核對） |
| `zstd -t` | OK | OK（181,596,160 bytes） |
| `xz -dc` TAR SHA256 | 與 APK 內 zst 相同 | `d52fd95a…e21f`（兩者相等） |

TAR inventory：7,409 entries = 1,015 directory + 5,594 regular file + 540 symlink + 260 hardlink；uncompressed regular bytes 175,906,182。必要檔案 `rootfs/bin/sh`、`rootfs/lib/ld-musl-aarch64.so.1`、`rootfs/usr/bin/node`、`rootfs/usr/bin/python3` 皆在。無 `zstd(xz(tar))` 雙重封裝。

## 3. P0-C Rootfs 解包根因（依實際 evidence，非推測）

| # | 根因 | 證據 | 修正 |
|---|---|---|---|
| 1 | R06 `rootfs.tar.zst` 實為 `zstd(tar.xz)` | Probe 回報 `Corrupted TAR archive.`；R07 改 `xz -dc \| zstd -19 -T0 -f` 後 zstd -t 與 tar listing 通過 | R07 已修（本輪沿用） |
| 2 | **雙層 rootfs 路徑**：TAR entry 自帶 `rootfs/` 前綴，Probe 卻解到 `runtime-core/rootfs`，產生 `rootfs/rootfs/...`；`requiredFilesPresent(root)` 檢查 `root/bin/sh` 永遠失敗 | Androc `RuntimeAssets.ensure()` 解到 `runtime-core/` 並回傳 `runtime-core/rootfs`；host 模擬重現 | 改為解到 `runtime-core/`，`rootfs(c)` 仍指向 `runtime-core/rootfs` |
| 3 | `rootfs/bin/sh` 是符號連結 → `/bin/busybox`；Java `File.isFile()` 會跟隨連結，在 host 側判定不存在 | TAR entry 實際型態：symlink，`linkname=/bin/busybox` | 改用 `Files.exists(..., NOFOLLOW_LINKS)`，並同時驗證 busybox 本體 |
| 4 | Android app-private filesystem 對 `linkat()` 回 `EACCES` | entry 5787 `rootfs/usr/share/zoneinfo/Europe/Jersey → Belfast`（目標已於 5785 建立）仍 `link failed: EACCES (Permission denied)`；重現於 cold/warm 兩次 | 先嘗試真 hardlink；失敗時複製相同 bytes，記錄 `TAR_LINK_FALLBACK`。不跳過 entry、不產生空檔；inode 共享遺失已明確標註為偏差 |
| 5 | Builder 首版過嚴 symlink 驗證，誤擋 192 個 `../` 與 187 個絕對連結 | instrumented 回報 `unsafe symlink target ../../lib/libcrypto.so.3` | 相對目標對連結所在目錄解析、絕對目標對 rootfs 解析，兩者皆以 staging canonical confines；實際建立的 link 保留原始 target 字串供 PRoot 翻譯 |
| 6 | **Android 15 預設 `extractNativeLibs=false`**：`nativeLibraryDir` 是空目錄，PRoot / OpenCode ELF / Go Bridge 都無法以檔案路徑 `exec` | `pm path` 後 `ls <apk-dir>/lib/arm64` 為空；`start()` 與 `versionCheck()` 皆回 `native libs missing`；此為 R06/R07 Runtime 從未真正啟動的直接原因 | Manifest 明確 `android:extractNativeLibs="true"`；重建後 17 個 ELF 實際落於 `lib/arm64`（`libopencode2_bin.so` 264,903,784 bytes、`libproot.so`、`libopenpocket_bridge.so` 6,357,144 bytes 等），APK 縮為 193,173,710 bytes（SHA256 `38aaf292…c10b0c`），安裝後體積增加 |
| 7 | PRoot 使用 OpenCode ELF 內寫死的 `/data/data/com.termux/files/usr/tmp/`，在 Android app-private 不存在 | 實際 `opencode --version` stdout：`proot warning: can't canonicalize /data/data/com.termux/files/usr/tmp/`，exit=1 | 三條啟動路徑補 `PROOT_TMP_DIR=<cacheDir>/tmp/musl` 與 `PROOT_LOADER=<nativeLibraryDir>/libproot_loader.so`（依 Androc `MuslRootfs.command()` 固定 commit `bd019298…`） |
| 8 | `Process.destroy()` 後 PRoot tracee 成孤兒並繼續 listening | `STOP_BRIDGE` / `STOP_RUNTIME` 各耗時整 5,000 ms（`waitFor` 超時後才 `destroyForcibly`）；10 秒 bounded polling 後 bridge port 仍回 `HTTP 200` | 先加 `terminateOwned()` 只對自身 PID 的 `/proc/<pid>/task/<pid>/children` descendants 發 SIGTERM→SIGKILL（depth 3），仍無效（PID 對照 `bridge started pid=5845` 與 Process pid 一致） |
| 9 | Go Bridge 被放進 PRoot，tracee 生命週期不隸屬我們持有的 `Process` | 上述 descendant 終止後 port 仍 `HTTP 200` | Bridge 是 `CGO_ENABLED=0` 靜態 ELF，不需要 PRoot；改為直接從 `nativeLibraryDir` exec，`Process` 本身即 listener，stop 可直接終止；Pod/Host 路徑與 env 契約不變 |

安全邊界：所有 entry 與 link target 皆限制在 `runtime-core/` staging 內；失敗時只清理該 staging，不碰 `home/repo`、Journal、Session 或憑證；診斷紀錄不含 Password / Token / Authorization。

## 4. 新增最小診斷訊號

`PREPARE_ENTER`、`ASSET_OPENED`、`DECODER_READY`、`TAR_FIRST_ENTRY`、`TAR_PROGRESS`（每 250 entry / 5 秒）、`TAR_COMPLETE`、`REQUIRED_FILES_VERIFIED`、`ROOTFS_READY`、`PREPARE_ERROR`、`TAR_LINK_FALLBACK`。每筆含 attempt ID、entry count、written bytes、最後路徑、elapsed ms、錯誤摘要。單一 Prepare worker；狀態語意 `UNPREPARED / PREPARING / READY / FAILED`，`start()` 在 READY 前不可執行。

## 5. 宿主與 instrumentation

- `uname -m` = arm64；`emulator -accel-check` = `0`（Hypervisor.Framework 15.8）；adb 1.0.41 / 37.0.3；`emulator-5554`，`sys.boot_completed=1`。
- 重用最小 Android instrumentation test（`AndroidJUnitRunner`，真實 installer、`run-as` 合法私有資料查詢），不使用 mock Runtime、不新增 exported debug endpoint。
- Host 模擬相同路徑邏輯：7,409 entries、175,906,182 bytes、無 double-nesting。
- 裝置 cold + warm 兩測通過：`ROOTFS_READY attempt=631759568134 entries=7409 bytes=176414620 elapsed_ms=2786`。cold/warm 皆在 3 秒內完成 → R07 的 `rootfs_prepared` timeout 不是慢速解包，而是上述 fast-fail。

### 測試執行帳（透明記錄，無限重試已避免）

| 次 | 類型 | 結果 |
|---|---|---|
| 1 | baseline（legacy `InstrumentationTestRunner`、主執行緒） | Process crashed / ANR；改用 AndroidJUnitRunner + off-main thread |
| 2 | 定向回歸 | `unsafe symlink target ../../lib/libcrypto.so.3`（Builder 驗證過嚴） |
| 3 | 定向回歸 | `link failed: EACCES` at entry 5787（Android hardlink 限制） |
| 4 | 定向回歸（prepare） | PASS：cold + warm instrumentation 全綠，`ROOTFS_READY` |
| 5 | E2E | `password missing`（test 在 `start()` 前讀憑證；harness 順序修正） |
| 6 | E2E | `version output: native libs missing` → 根因 #6 |
| 7 | E2E | `proot warning: can't canonicalize /data/data/com.termux/files/usr/tmp/` → 根因 #7 |
| 8 | E2E | 除 port-release 即時斷言外全數 PASS；改為 bounded polling（10 秒）後再驗 |

每次失敗皆是不同且可重現的根因，修正皆為最小範圍；未延長 timeout、未 wipe data、未重啟 emulator 無限迴圈。

## 6. E2E 實際 checkpoint（真實 ARM64 emulator，非 mock、無模型推論）

### 6.1 原 OpenCode Builder 最終 run（10:23:43–10:24:02，pid 6398，`.toolchain/r08-e2e-checkpoints.txt`）

| checkpoint | 證據 | 結果 |
|---|---|---|
| ROOTFS_READY | `prepared state=READY` | PASS |
| OPENCODE_VERSION | `exit=0 output=opencode v2.4.2`（實際 ELF stdout） | PASS |
| RUNTIME_START | `started Process[pid=6430, hasExited=false]` | PASS |
| AUTH_MATRIX | 正確 `HTTP 200`；無憑證 `HTTP 401`；錯誤憑證 `HTTP 401` | PASS |
| SESSION_LIST_BEFORE | `HTTP 200 {"data":[],"cursor":...}` | PASS |
| SESSION_CREATE | `HTTP 200 {"data":{"id":"ses_dd095b278ffeMgtqQba5qnpqDy",...}}`（cost 0、無 prompt） | PASS |
| BRIDGE_START | `bridge started`，process alive | PASS |
| BRIDGE_STATUS | `HTTP 200 {"journal":"ok","live":true,"mode":"runtime","requests":0,"tasks":0}` | PASS |
| BRIDGE_TASKS | `HTTP 200 {"tasks":[]}` | PASS |
| STOP_BRIDGE / STOP_RUNTIME | `bridge stopped` / `terminated owned tracees=[6430, 6432] stopped` | PASS |
| PORTS_CLOSED | 兩 port 皆 `Failed to connect` | PASS |
| RUNTIME_RESTART / SESSION_AFTER_RESTART | pid 6453；`/api/session` 含同 `ses_dd095b27…` | PASS |
| BRIDGE_RESTART / BRIDGE_TASKS_AFTER_RESTART | 皆 `HTTP 200` | PASS |
| FINAL_STOP ×2 / JOURNAL_FILE | `tracees=[6453, 6455]`；`journal.json exists=true` | PASS |

### 6.2 DSH Builder fresh 重跑（2026-12-01 11:02，`.toolchain/r08-dsh/dsh-e2e-final-checkpoints.txt`，APK SHA256 `82dcd547…cb5bf`）

`./gradlew :app:connectedDebugAndroidTest` → **4 tests / 0 failures / 0 errors / 0 skipped**，`BUILD SUCCESSFUL`，exit 0。
XML：`app/build/outputs/androidTest-results/connected/debug/TEST-b1_avd(AVD) - 15-_app-.xml`（`runtimeClosure` 19.07 s、`authMatrixTiming` 12.40 s、`prepareColdInstallReachesReady`、`prepareWarmReuseIsReady`）。

| checkpoint | 證據（logcat `OpenPocketProbeE2E`） | 結果 |
|---|---|---|
| ROOTFS_READY | `ready state=READY`（warm）；cold diag `ROOTFS_READY attempt=1200617219613 entries=7409 bytes=176414620 elapsed_ms=3821` | PASS |
| OPENCODE_VERSION | `exit=0 output=opencode v2.4.2` | PASS |
| RUNTIME_START | `started Process[pid=7095, hasExited=false]` | PASS |
| AUTH_MATRIX | 正確 `HTTP 200`；**無憑證 `HTTP 401 {"_tag":"UnauthorizedError","message":"Authentication required"}`；錯誤憑證 `HTTP 401` 同上**（斷言已收緊為必須 401 + UnauthorizedError，見 §7.2） | PASS |
| SESSION_LIST_BEFORE | `HTTP 200 {"data":[],"cursor":{"previous":null,"next":null}}` | PASS |
| SESSION_CREATE | `HTTP 200 {"data":{"id":"ses_dd0725851ffeE3kmfP6v47xWmg",...,"cost":0,"title":"R08-CLOSURE",...}}` | PASS |
| BRIDGE_START / BRIDGE_STATUS | `bridge started pidAlive=true`；`HTTP 200 {"journal":"ok","live":true,"mode":"runtime","requests":0,"tasks":0}` | PASS |
| BRIDGE_TASKS | `HTTP 200 {"tasks":[]}` | PASS |
| STOP_BRIDGE / STOP_RUNTIME | `bridge stopped` / `stopped` | PASS |
| PORTS_CLOSED | `bridge=http failed: Failed to connect to /127.0.0.1:8787 | runtime=http failed: Failed to connect to /127.0.0.1:4096` | PASS |
| RUNTIME_RESTART | `started Process[pid=7116, hasExited=false]` | PASS |
| SESSION_AFTER_RESTART | `HTTP 200`，`data[0].id == "ses_dd0725851ffeE3kmfP6v47xWmg"`（同一 session） | PASS |
| BRIDGE_RESTART / BRIDGE_TASKS_AFTER_RESTART | `bridge started`；`HTTP 200 {"tasks":[]}` | PASS |
| FINAL_STOP_BRIDGE / FINAL_STOP_RUNTIME | `bridge stopped` / `stopped` | PASS |
| JOURNAL_FILE | `journal.json bytes=122 schemaVersion=2 tasks=0 requests=0 updatedAt=2026-12-01T03:02:31.695029875Z`（有效 JSON、schema v2、stop/restart 後仍在；斷言見 §7.3） | PASS |

E2E 後外部檢查（`adb shell`）：`ps -A` 無殘留 opencode/proot/bridge；`/proc/net/tcp*` LISTEN 僅 adb 5555，4096/8787 已釋放。`connectedDebugAndroidTest` 結束後 Gradle 自動解除安裝 APK 並清除 app data（故 Journal 斷言必須在測試內完成）。

雙重認證邊界現況：Bridge→OpenCode 已實際驗證（Basic auth 正確/缺少/錯誤三種，均為明確 HTTP 狀態碼）；UI→Bridge 目前只有 loopback + Origin 檢查，**沒有本機認證**。依本輪規範不修改共用 API，提交最小 middleware 變更方案與 acceptance tests 給 Reviewer 裁決前，不標 `UI_BRIDGE_AUTH_VERIFIED`。

Journal：Bridge 寫入 Journal v2（`schemaVersion=2`），stop/restart 後檔案仍可解析；因禁止實際模型推論，未建立 turn，故 **turn-level 持久化標 `NOT_RUN`**，不宣稱 Session/Journal 完整通過。

## 7. DSH Builder 接手對帳（2026-12-01 10:29–11:03）

### 7.1 接手驗證
- 原 Builder 停止確認：ProbeRuntime.java / R08_DIAGNOSIS.md mtime 45 秒內無變化，OpenCode 進程 CPU ≤0.2%，無 gradle daemon。
- 新 worktree `~/Desktop/OpenPocket-DeepSeek` @ branch `builder/deepseek-r08`，基線 `3a1b2c9`；套用 unstaged.patch（SHA256 `d62df2c1…055a2b`）+ 4 個 untracked 檔，內容 SHA 與原工作區完全一致。
- 交接快照 `~/Desktop/OpenPocket-Handoff/R08-DSH-01/`（patch、untracked 副本、`git bundle --all`、fsck、status）。原工作區未修改。
- runtime 資產 SHA256 與 `RUNTIME_LOCK.json` 一致：rootfs.tar.zst `64941a3f…`、libopenpocket_bridge.so `60267f85…`、libopencode2_bin.so `f223e81d…`。

### 7.2 AUTH_MATRIX timeout 根因（第一輪 fresh E2E）
- 現象：cold-boot emulator 上第一輪 E2E 的 `none`/`wrong` 回 `http failed: timeout`（12 s read timeout），而原 Builder warm emulator 得到 401。舊斷言 `!startsWith("HTTP 200")` 對 timeout **偽通過**。
- 定向重現（`ProbeAuthReproTest.authMatrixTiming`，warm emulator）：server 對 none/wrong **7/7 皆回 `HTTP 401` + `WWW-Authenticate: Basic realm="Secure Area"` + `UnauthorizedError`**。首兩個 401 response_ms 為 3682 / 1182 ms，之後 21–53 ms；`Connection: close` 變體 25 / 53 ms。
- OpenCode server 原始碼（bundle `chunk-qvy50b2v.js`）確認 auth middleware 為純同步路徑（Basic 解析 → `nq` hash 比對 → cookie fallback `Sre` → 401），無可 hang 的 I/O。
- 結論：**認證行為正確，timeout 是 cold-start 效能邊界**（PRoot 下 Bun 首次 401 序列化 + emulator cold boot 負載 load avg 30+），非認證繞過。
- 修正（測試層，產品碼僅加 overload）：`ProbeRuntime.http(method,url,auth,body,readTimeoutMs)`；E2E AUTH_MATRIX 用 45 s read timeout，斷言收緊為 `startsWith("HTTP 401") && contains("UnauthorizedError")`。

### 7.3 Journal 斷言強化
- 原 E2E 僅記錄 `journal.json exists=true`，且 Gradle 解除安裝後無法外部驗證。
- 改為測試內讀檔、`org.json` 解析、斷言 `schemaVersion == 2`、`tasks`/`requests` 為物件、`updatedAt` 非空。

### 7.4 Infra 事件（非產品缺陷）
- 原 Builder 的 emulator（PID 9763）在 10:37–10:41 間隨父 session 結束而終止；DSH 以同 AVD `b1_avd`、同參數重啟（`-no-window -no-audio -no-boot-anim -gpu swiftshader_indirect`，`ANDROID_AVD_HOME=.toolchain/android-sdk/avd`），cold boot 106 s，未 wipe-data。
- 首次定向測試 `Failed to install-write all apks`：emulator 剛開機 load avg 42，手動 `adb install` 耗 3 m 14 s；待 load < 4 後重跑成功。
- Bridge cross-build（`CGO_ENABLED=0 GOOS=linux GOARCH=arm64 -trimpath -ldflags='-s -w'`）bytes 相同（6,357,144）但 SHA 不同（`1a54e83d…` vs lock `60267f85…`）：locked binary 含 `vcs.revision=64741348… vcs.modified=true` 戳記（原工作區 build），新 worktree 的 build 無 vcs 戳記。Go 源碼 `git diff` 為空；APK 內嵌 ELF SHA 仍為 `60267f85…`。不改 lock。

### 7.5 其他 fresh 證據
- `go test -count=1 ./...` → `ok openpocket 3.866s`；`go vet ./...` exit 0；`go build -trimpath` exit 0（go1.23.2 darwin/arm64）。
- `node --check web/app.js` OK；`web/` first-party uncompressed 34,600 bytes（<100 KiB）。
- APK：`assembleDebug` exit 0；`unzip -tqq` exit 0；`apksigner verify` Signer CN=OpenPocket Debug，cert SHA-256 `7780da26…bb92`；`zipalign -c -P 16 -v 4` exit 0；17 個 lib/arm64 ELF。
