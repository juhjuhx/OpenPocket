# ANDROC_REFERENCE_MAP.md — 隔離參考對帳

狀態：**研究完成；整合未授權進入 P1** · 日期：2026-11-30

## 1. 來源與固定版本

- upstream：`https://github.com/a2heng/androc`
- 固定 commit：`bd01929841ab00068bbcaba769bb496381a28f29`（Release v0.7.5，2026-11-28，訊息 `fix(conn): 0.7.5 本机 DNS 优先与友好报错`）
- 未追蹤浮動 `main`（`a570adaf…` 僅記錄，不作為建置依據）
- 隔離工作區：`.toolchain/androc-reference/`（gitignored，267 tracked files，未複製進 OpenPocket source）
- 主專案授權：MIT（`LICENSE`），但內置二進位不完全是 MIT（見 `THIRD_PARTY_NOTICES.md`）

## 2. 實際閱讀檔案

README.md、AGENTS.md、LICENSE、NOTICE、THIRD_PARTY_LICENSES.md、`opencode.version`（內容 `2.4.2`）、`app/build.gradle`、`settings.gradle`、`docs/android-musl.md`、`docs/paths.md`、`docs/packs.md`、`docs/integration.md`、`docs/mobile-integration.md`、`docs/connections.md`、`docs/handover.md`、`scripts/fetch-opencode.py`、`scripts/fetch-runtime.py`、`scripts/check-16kb.py`、`scripts/check-elf-align.py`、`app/src/main/AndroidManifest.xml`，以及 `LocalRuntime.java`（1115 行）、`LocalServerService.java`、`RuntimeAssets.java`、`MuslRootfs.java`、`NativeRuntimeConfig.java`、`CommandResolver.java`、`LocalServerInfoProvider.java` 的關鍵路徑。

文件與原始碼差異：README 仍提三個發行版 ui/oc/apk 與「thin/bundle」歷史名詞；固定 SHA 的 `app/build.gradle` 以 flavor `ui/oc/apk` 為準，AGENTS.md 明確「不再使用市場」。以程式碼為準，不以歷史文件取代。

## 3. 元件責任與呼叫關係

| 元件 | 責任 | 證據 |
|---|---|---|
| `LocalRuntime.start(ctx, port)` | 準備 HOME/配置、解析 rootfs 與 `nativeLibraryDir`、`ProcessBuilder` 啟動 proot + opencode | `LocalRuntime.java:344,372,401-419` |
| `prootCmd(...)` | 建立 proot argv；bind `$HOME`、`/opt/androc/lib`→nativeLibraryDir、`/dev /proc /sys /system`、`/etc/hosts`、`/etc/resolv.conf` | `LocalRuntime.java:632-654`；`docs/paths.md:69-80` |
| `RuntimeAssets.ensure(ctx)` | 解包 `assets/runtime/rootfs.tar.zst` 到 `files/runtime-core/rootfs`，`.installed-v2` marker，tar entry canonical 檢查 | `RuntimeAssets.java:25,60-86,90-118` |
| `MuslRootfs.dir(ctx)` | rootfs 優先順序（packs/android → runtime → runtime-core） | `MuslRootfs.java`；`docs/paths.md:57-67` |
| `NativeRuntimeConfig` / `CommandResolver` | musl loader、binary 解析與環境變數 | `NativeRuntimeConfig.java:176 lines`、`CommandResolver.java:97 lines` |
| `LocalServerService` | 前景服務持有 server 生命週期，`exported=false` | `LocalServerService.java:122 lines`、Manifest |
| `LocalServerInfoProvider` | **exported provider + normal permission 讀 URL/密碼** | Manifest；列 REJECT |
| `scripts/fetch-opencode.py` | 從官方 `anomalyco/opencode` 下載 `opencode-linux-arm64-musl.tar.gz` 到 `libopencode2_bin.so`；無 SHA256 驗證 | `fetch-opencode.py:65-118,145-147` |
| `scripts/fetch-runtime.py` | 從 `androc-market` 下載 `runtime-rootfs.tar.xz` 並重打包 zstd；無固定 SHA256 | `fetch-runtime.py:13-65` |

## 4. 已驗證靜態事實

- OC APK `androc-0.7.5-oc.apk`：185,730,584 bytes，SHA256 `6c3c1f9d…637c9`（GitHub API digest 與本機下載一致）；v2 簽署、1 signer、cert SHA-256 `7d1262af…f512`；aapt：package `com.a2heng.androc`、versionCode 705、versionName 0.7.5、minSdk 26 / targetSdk 34 / compileSdk 37。
- APK 內 `lib/arm64-v8a/` 16 個 native `.so`，包含 `libopencode2_bin.so`（264,903,784 bytes，與官方 musl tar 內 binary 同尺寸）、`libproot*.so`、`libld_musl.so`、`libtalloc.so`、`librg.so`；`assets/runtime/rootfs.tar.zst` 45,973,945 bytes；APK 展開總 342,080,117 bytes / 933 entries。
- 16KB page alignment：Androc `scripts/check-16kb.py` 對 OC APK 全部 14 個 64-bit `.so` 回 `16KB OK`（min_align 0x4000 或 0x10000）。
- 官方 musl binary：`opencode-linux-arm64-musl.tar.gz` 127,701,019 bytes，SHA256 `0e818d34…cf8`；ELF64 ARM aarch64，`PT_INTERP=/lib/ld-musl-aarch64.so.1`，`DT_NEEDED=libstdc++.so.6, libc.musl-aarch64.so.1`。**主 binary 未見 Spectra010s 的 `ld-linux-aarch64.so.1`/glibc iroh 風險**；rootfs 內其他 native modules 未逐一驗證，不宣稱完全解決。

## 5. KEEP / REUSE / ADAPT / REJECT

| 決定 | 項目 | 理由 |
|---|---|---|
| KEEP | OpenPocket Go Bridge、Journal v2、vanilla JS UI、Material 1、OpenCode v2.4.2 | 核心凍結，禁止重寫 |
| REUSE | 官方 `opencode-linux-arm64-musl` binary 與固定 SHA、proot/musl rootfs 概念、16KB 對齊檢查方法 | 版本一致、可驗證 |
| ADAPT | `RuntimeAssets.ensure` 的 tar 解包與 path canonical 檢查、`LocalRuntime` 的 start/stop/health 概念、`docs/paths.md` 的 app-private 目錄設計 | 只取必要 host 職責，映射到 Java host（非 Compose UI） |
| REJECT | Androc Compose UI、COUI/Excel 表格風格、market/plugin 自動更新、RootShell/Magisk/KernelSU/APatch、BootReceiver、AppUpdateService、自動 APK installer、`LocalServerInfoProvider` exported normal-permission、全量 `/dev /proc /sys /system` bind、Android 工具鏈 bundle | 與 OpenPocket 產品邊界/安全政策衝突 |

## 6. 對應 OpenPocket 模組

`LocalRuntime` → 新增 Android host 層（start/stop/health/logs/workspace/process ownership）；`RuntimeAssets` → runtime asset installer；`MuslRootfs` → 隔離 rootfs locator；OpenPocket `runtime.go/server.go/main.go/policy.go` 維持不變；UI 沿用 `web/*`。

## 7. 驗證方式與現況

- APK hash/signature/ABI/page alignment：**已執行**（本文件第 4 節）。
- ARM64 emulator：OC APK 安裝成功、Activity 啟動至 splash；bounded 觀察內未出現 proot/opencode 程序；emulator 被 harness timeout 終止 → **INCONCLUSIVE**，不宣稱 Runtime 啟動成功。
- Android 真機：**DEVICE_BLOCKED**（無授權設備）。
- 正式 Runtime Permission：**BLOCKED**，未因 fixture 綠燈開放工具。
