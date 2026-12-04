# ADR — Android Standalone Runtime 選型（候選 B，尚未進入產品整合）

狀態：**ACCEPTED FOR RESEARCH ONLY / INTEGRATION PENDING** · 日期：2026-11-30

## Context

OpenPocket 手機本機 Runtime 需符合：原版 OpenCode v2.4.2、不依賴 Termux/home server、合法 Provider、Android ARM64 優先、保留 OpenPocket 自身 UI/Journal、低背景佔用。

既有候選 A（Spectra010s Bionic + Termux）在 B0 靜態查驗中發現 glibc `iroh.linux-arm64-gnu-y1p1fc85.node` 風險，且需 Termux，與「預設不要求使用者安裝 Termux」衝突；真機未授權，未證明可用。

## 新證據

- Androc v0.7.5 固定 commit `bd019298…`，MIT 主專案，內置官方 OpenCode 2.4.2 musl binary。
- OC APK SHA256 `6c3c1f9d…637c9`（185,730,584 bytes）與 GitHub API digest 一致；v2 簽署可驗證但 publisher identity 未獨立驗證。
- 官方 musl binary SHA256 `0e818d34…cf8`，`PT_INTERP=/lib/ld-musl-aarch64.so.1`，`DT_NEEDED=libstdc++.so.6, libc.musl-aarch64.so.1`；主 binary 無 Spectra010s 的 glibc loader 風險，但 rootfs 其他 native modules 未逐一驗證。
- OC APK 14 個 64-bit native `.so` 全數 16KB aligned；minSdk 26 / targetSdk 34 / compileSdk 37（Androc），OpenPocket 現行 targetSdk 35，兩者不同。
- 隔離 ARM64 emulator：OC APK 安裝成功、Activity 啟動至 splash；bounded 觀察內未出現 proot/opencode 程序，emulator 被 harness timeout 終止 → **INCONCLUSIVE**，不是 Runtime 啟動失敗的證明，也不是通過證明。
- 真機不存在 → DEVICE_BLOCKED。

## Decision

1. **研究方向採用候選 B**（Androc 的 PRoot + Alpine musl + 官方 OpenCode musl binary），因其不需要 Termux 且版本與 OpenPocket 一致。
2. **候選 A** 保留為未來輕量化/Bionic 候選，不在本輪推进。
3. **候選 D（Direct Provider）** 是獨立模式，需 C1 ADR 與 Owner 裁決，不替代本機 OpenCode Standalone。
4. **候選 C（僅 Connected）** 與 Mobile First 方向不符，不採。
5. 不進入 P1 產品整合：Runtime Spike 未取得足夠啟動證據，且第三方 publisher 信任未被 Owner 接受。

## Consequences / Risks

- PRoot ptrace 開銷、rootfs 解包時間、Android 背景限制尚未實測。
- rootfs `runtime-rootfs-1` 無固定 SHA256，需在正式建置前建立 pinned manifest。
- GPL/LGPL 元件（proot、talloc、GCC runtime）分發義務需履行；見 `THIRD_PARTY_NOTICES.md`。
- 若 targetSdk 35 與 upstream PRoot/foreground service 有根本衝突，需另提 ADR，不自行降級。
- 不移除 OpenPocket 的 Journal 權威：OpenCode Session 與 OpenPocket Journal 責任邊界維持。

## 可重現性與回退

- 固定 commit、固定 APK/binary SHA256、RUNTIME_LOCK.json 記錄 URL/版本/信任狀態。
- 回退：保留 R03/R04 交付與 connected client；不使用未驗證 rootfs 或替換 OpenCode 版本。

## Re-evaluation trigger

需要：Owner 接受第三方 publisher 風險 + 授權 ARM64 真機 + 在該設備上完成 `opencode --version`、loopback server、API contract 與停止殘留檢查；或在 emulator 上完成同等 bounded 啟動證據。之後才進入 P1 Standalone Preview。

## R06 Delta（2026-12-01）

- rootfs `runtime-rootfs-1` 已取得固定資產並核验：SHA256 `b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2`、48,836,824 bytes、7,409 tar entries；`RUNTIME_LOCK.json` 已補 bytes integrity，publisher identity 仍視為未獨立驗證。
- 官方 OpenCode tar.gz SHA256 與解包後 ELF SHA256 已分欄記錄，不再混用：archive `0e818d34…cf8`，binary `f223e81d…16e48`。
- 分層診斷修正 R05 解讀：觀察到 `libproot.so` 與 `libopencode2_bin.so` 在 Android App UID 下啟動，證明 PRoot/musl 執行鏈可用；但明確點擊、authenticated health、有序 stop/restart 仍未捕獲，不升級為 EMULATOR_VERIFIED。
- 新增 `experiments/android-runtime-host/` Probe（PROBE_BUILD_VERIFIED）：最小 Java host、真實 native libs/rootfs、loopback-only、無 root/exported provider/自動更新。未安裝進 emulator，未驗證 Runtime 啟動。
- 決策不變：候選 B 仍僅供研究；不進入正式 Standalone Preview、不換 OpenCode 版本、不降低 targetSdk/平台安全。

