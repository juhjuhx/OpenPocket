# R06 Runtime 啟動定位

日期：2026-12-01 · TASK_ID：OPENPOCKET-R06-RUNTIME-HOST · 結果：**部分定位；HTTP 健康未驗證；真機 BLOCKED**

## 1. 與 R05 的差異

R05 只做到 Activity launch 與通知權限，沒有記錄使用者點選「本機」，因此把未出現 proot/opencode 解讀為 INCONCLUSIVE 是正確的。R06 讀取固定 source 的實際流程：

- `MobileFrontendActivity.java:78-80`：先準備内置包並顯示 UI，server 等使用者點「本機 → 啟動並登錄」才啟動。
- `ConnectScreen.kt:103`：`CouiTextButton("本机") { model.startLocalNow() }`。
- `MobileFrontendActivity.java:240-262`：連接 `LocalServerService`。
- `LocalServerService.java:52-60`：前景服務執行 `RuntimeAssets.ensure` → `AndroidAssets.ensure` → `LocalRuntime.start`。

因此 R05 的「未出現 proot」**不能**用來判定 PRoot/musl 失敗。

## 2. Checkpoint 結果（ARM64 emulator，非真機）

完整 JSON：`docs/evidence/R06_CHECKPOINTS.json`；原始 log：`r6-runtime-checkpoints.log` / `r6-runtime-stdout.txt`。

| # | Checkpoint | 結果 | 細節 |
|---|---|---|---|
| 1 | Emulator boot completed | PASS | `sys.boot_completed=1`，`emulator-5554` |
| 2 | ABI / Android / SDK | PASS | `arm64-v8a` / Android 15 / SDK 35 |
| 3 | Page size property | UNKNOWN | `ro.page.size` 無值（此 AVD 未暴露）；靜態 16KB alignment 另驗 |
| 4 | Memory | DEGRADED | `dumpsys meminfo` 10s timeout（system_server 忙碌） |
| 5 | Disk | PASS | `/data/user/0` 4.67 GB available / 6.08 GB total |
| 6 | APK install | PASS | `adb install -r androc-0.7.5-oc.apk` → Success |
| 7 | Activity launch | PASS | `am start -W`：COLD，TotalTime 5755 ms |
| 8 | App top activity | PASS | `com.a2heng.androc` |
| 9 | Runtime assets log | WEAK | logcat 命中 rootfs 相關字串但夾杂系統 log；未能獨立確認解包完成 |
| 10 | Connect UI ready (首輪) | FAIL | `uiautomator dump` 120s timeout |
| 11 | UI hierarchy (後續) | PASS | 再次 dump 成功，含 `text="本机"`、`在这台手机上运行 OpenCode`；截圖 `screenshots/r06-connect-ui.png` |
| 12 | 明確點選「本機」 | NOT CAPTURED | 重試 force-stop→launch→等待按鈕，300s 內未找到按鈕；emulator 其後被 harness timeout 終止 |
| 13 | LocalServerService / PRoot / OpenCode | OBSERVED | 首輪在 08:06:59 觀察到 `u0_a208 ... libproot.so`（PID 4042）與其子程序 `libopencode2_bin.so`（PID 4045）；App UID = `u0_a208`，證明 musl/proot 執行鏈曾啟動。但**觸發點未被 checkpoint 捕獲**，可能為殘留狀態或 UI 操作，不能宣稱是明確點擊所致 |
| 14 | Authenticated HTTP health | NOT VERIFIED | 裝置 shell 無 `curl`；checkpoint 以 `/api/model` 回傳含 `data` 判定，因而 timeout。未取得 Androc 隨機密碼，未做 Basic auth 健康檢查 |
| 15 | Process stop / residual | NOT VERIFIED | emulator 已終止，未執行有序 stop |

## 3. 結論

- R05 的 INCONCLUSIVE 已前進一步：PRoot + 官方 OpenCode musl binary **確實能在 Android App UID 下啟動程序**，未見 glibc iroh 錯誤。
- 但不能宣稱完整 Runtime 驗收：明確點擊、rootfs 解包 checkpoint、authenticated health、有序 stop/restart 均未捕獲。
- 無真機 → DEVICE_BLOCKED；emulator 靜態/啟動證據不可冒充真機。

## 4. 可重現

固定 OC APK SHA256 `6c3c1f9d…637c9`；AVD `b1_avd`；adb install/am start/uiautomator/logcat/ps 指令見 `R06_CHECKPOINTS.json` 與 stdout。
