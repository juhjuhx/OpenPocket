# HOST_PROBE_REPORT.md — OpenPocket Runtime Host Probe

日期：2026-12-01 · 狀態：**PROBE_BUILD_VERIFIED**（未執行 Runtime 啟動驗收；非產品 APK）

## 1. 範圍

在 `experiments/android-runtime-host/` 建立最小獨立 Android ARM64 Host Probe，不修改正式 Go Bridge、UI、Journal v2 或 mobile/android connected client。Probe UI 只有版本、Prepare、Start、Health、Stop；沒有聊天、Provider 市集、Skills manager 或第二套產品 UI。

Java 原始碼為本輪新寫，借鑑 Androc 固定 commit `bd019298…` 的 `RuntimeAssets` / `LocalRuntime` / `prootCmd` 概念，未复制 Androc UI/業務層；來源 provenance 見 `ANDROC_REFERENCE_MAP.md`。

## 2. 工具鏈與建置

- JDK 17.0.20.1 (`/opt/homebrew/opt/openjdk@17`)
- Android SDK project-local：platform-tools 37.0.3、build-tools 35.0.0、platform 35
- Gradle 8.9 wrapper（沿用既有 mobile/android wrapper）
- AGP 8.7.3、compileSdk 35、targetSdk 35、minSdk 26、`arm64-v8a`
- 實際指令：
  - `./gradlew tasks --no-daemon` → BUILD SUCCESSFUL
  - `./gradlew :app:assembleDebug --no-daemon` → BUILD SUCCESSFUL
  - `./gradlew :app:lintDebug --no-daemon` → BUILD SUCCESSFUL，0 errors / 12 warnings
  - `apksigner verify --verbose --print-certs` → Verifies，v2 scheme true
  - `aapt dump badging` → `app.openpocket.probe` 1 (r06-probe), minSdk 26, targetSdk 35
  - `check-16kb.py` → 全部 native `.so` 16KB OK
  - `zipalign -c` → Verification successful

Build logs：`docs/evidence/r6-probe-tasks.log`、`r6-probe-build.log`。

## 3. APK 與封裝

- APK：`dist/r06/openpocket-r06-runtime-probe-arm64-debug.apk`
- SHA256：`ca6d8099e6fa93315e41f5018fb6831a2f68e2571d61e041a8693cb7d0332abf38d4e8c`
- bytes：337,273,315
- 16 個 `lib/arm64-v8a/*.so`（官方 `libopencode2_bin.so`、`libproot*.so`、`libld_musl.so`、`libtalloc.so`、`librg.so` 等）
- `assets/runtime/rootfs.tar.zst` 48,833,991 bytes，SHA256 `30756a530abc4ce580a1b229d873346d36967314fae73960e2a669da46cfd66a`，由 pinned `runtime-rootfs.tar.xz` SHA256 `b8fd57b6…ad2b2` 以 zstd 1.5.7 重打包
- desktop natives（win/darwin/linux）已由 packagingOptions 排除

## 4. 程式契約

- 只監聽 `127.0.0.1:4096`；network security config 只允許 loopback cleartext；全域 `usesCleartextTraffic=false`。
- 無 exported provider、無 root、無 boot receiver、無 Magisk/KernelSU、無自動 APK 更新/安裝、無 LAN 監聽。
- Runtime 程序由 `ProcessBuilder` 以 App UID 啟動，二進位位於 `nativeLibraryDir`（Android 允許 exec 的路徑），不寫入 app home 可寫目錄執行；未使用 root/SELinux/W^X 例外。
- 隨機密碼存 SharedPreferences，不進 UI/日誌/JS/Git；`OPENCODE_DISABLE_AUTOUPDATE=1`。
- Stop 只 destroy 自己建立的 Process，不以全系統 pkill 為主。

## 5. 未驗證

- 未在 emulator 上安裝此 Probe APK 並點擊 Prepare/Start/Health/Stop（emulator 已被 harness 終止）。
- 未驗證 `opencode --version`、loopback HTTP auth、API contract、有序 stop 與子程序殘留。
- 因此狀態是 **PROBE_BUILD_VERIFIED**，不是 EMULATOR_VERIFIED，也不是產品 Standalone Preview。

## 6. 依賴與授權

Probe 实验依赖 `org.apache.commons:commons-compress:1.26.0`（Apache-2.0）與 `com.github.luben:zstd-jni:1.5.6-8`（BSD-2-Clause 系列）；已記入 `THIRD_PARTY_NOTICES.md` / `SBOM.json`。 APK 內第三方原生庫的 GPL/LGPL 義務仍依 R05 通知，未分發為正式產品。
