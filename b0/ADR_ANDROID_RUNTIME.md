# ADR — Android Standalone Runtime（暫定／未採納）

狀態：**PROVISIONAL / BLOCKED**（真機未驗證，未構成正式技術選型；不授權 B2 開始）

## Context

OpenPocket B1 已完成 connected client。B2 需在不改寫 Go Bridge 與 UI 的前提下，找到可在 Android ARM64 本機執行的 OpenCode v2.4.2 Runtime。候選：

1. Spectra010s/opencode-termux v2.4.2（本報告查驗對象）。
2. Astreele/opencode-android。
3. PRoot fallback。

## Decision（暫定）

**不切換候選、不提交版本遷移 ADR。** 先以 (1) 作為唯一第一候選完成靜態查驗；目前沒有足夠證據證明它不可用，因此不調查 (2)/(3)。

## Rationale

- 版本號與 OpenPocket 桌面釘 pin 的 v2.4.2 一致；source commit 可由 API 確認。
- 13 個 release 資產 SHA256 與 GitHub API digest 一致；APT InRelease/Release 簽章可驗證。
- 安裝腳本逐行審查後未發現 root／SELinux／W^X 繞過；launcher 預設關閉自動更新。

## Consequences / Risks

- `iroh.linux-arm64-gnu-y1p1fc85.node` 依賴 glibc loader；JS chunk 直接 reference，真機啟動是否載入未證明。
- 真實 permission policy、free-model 推論、session 持久化、資源與電池數據皆未取得。
- 真機不存在； emulator 不能代替 Android Native Runtime 驗收。

## Re-evaluation trigger

取得 Owner 授權的 ARM64 真機 + Termux 後，若 (a) `opencode --version` 回 2.4.2、(b) loopback server 可安全啟停、(c) contract tests 通過、(d) 離網可啟動，才提交正式 ADR 進入 B2。若 (1) 被真機證據否定，才開始 (2)/(3) 調查，並另提 ADR。
