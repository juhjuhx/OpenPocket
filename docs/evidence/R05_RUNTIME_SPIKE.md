# R05 Runtime Spike — ARM64 emulator（非真機）

日期：2026-11-30 · 結果：**INCONCLUSIVE / DEVICE_BLOCKED**（不宣稱 Runtime 通過）

## 環境

- Host：macOS 15.8.1 arm64；JDK 17.0.20.1；Android SDK project-local（platform-tools 37.0.3、build-tools 35.0.0）；AVD `b1_avd`，Android 15 / SDK 35、arm64-v8a、userdebug。
- 上游資產：Androc OC APK v0.7.5（SHA256 `6c3c1f9d…637c9`，185,730,584 bytes）、官方 OpenCode musl v2.4.2 tar（SHA256 `0e818d34…cf8`，127,701,019 bytes）；兩者與 GitHub API digest 一致。

## 實際執行

1. `emulator -avd b1_avd -no-window -no-audio -no-boot-anim -gpu swiftshader_indirect` → boot completed，`emulator-5554` 上線。
2. `adb install -r androc-0.7.5-oc.apk` → `Success`。
3. `adb shell am start -n com.a2heng.androc/.MobileFrontendActivity` → `Starting: Intent`；首次出現權限授予 Activity。
4. `adb shell pm grant com.a2heng.androc android.permission.POST_NOTIFICATIONS`（及 ACCESS_FINE_LOCATION 嘗試）後 force-stop 再啟動。
5. 截圖：`docs/evidence/screenshots/r05-androc-launch.png`（初始）、`r05-androc-after-perm.png`（重新啟動後 splash）、`r05-androc-runtime.png`（觀察結束時）。
6. bounded 觀察：最多 90 秒等待 `ps -A` 出現 `opencode|proot`；**未出現**；`logcat -d | grep -iE 'LocalRuntime|rootfs|opencode serve|proot|bundled runtime'` 無 runtime 啟動標記。
7. emulator 背景行程在 harness 600 秒上限被 SIGKILL 終止；觀察腳本其後被 SIGTERM 結束。未留下裝置。

## 判定

- 已驗證：APK 可安裝、Activity 可啟動、靜態 ABI/16KB/signature/hash 正確。
- 未驗證：rootfs 解包完成、`opencode --version`、PRoot 程序、loopback server、API contract、app/runtime restart、資源量測。
- 因此 **不是** Runtime 啟動失敗證明（未見精確 glibc/syscall 錯誤），也**不是**通過證明；標 INCONCLUSIVE。真機仍 DEVICE_BLOCKED。

## 停止原因

無授權真機；emulator 生命週期已被 harness 限制終止。依指令不無限重試、不重複下載、不換 Runtime 版本、不把 emulator UI 測試當 ARM64 Runtime 驗收。

## 可重現命令

見 `ANDROC_REFERENCE_MAP.md` 與 `RUNTIME_LOCK.json`；APK/binary 可由 pinned URL 重新取得並核對 SHA256。emulator 啟動與 adb 指令如本文件所列。
