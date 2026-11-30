# R04 輸入狀態與停止依據

日期：2026-11-30 · TASK_ID：OPENPOCKET-R04-MOBILE

## 1. 必要輸入

- `~/Downloads/openpocket-r04-canonical-handoff.zip`，指定 SHA256 `2ff0cc65b82403fda9634fe80ebce08be8de4ddd0193e4009994ff4cd9426275`：**NOT FOUND**（僅檢查指定路徑，未掃描整機）。
- 因此無法驗證外層 ZIP／內部 SHA256SUMS，也無法取得 `START_HERE.md`、`REVIEW.md`、`PROVENANCE.md`、`canonical/` 原文；**未建立 `docs/canonical/` 假檔、未杜撰內容**。此項待 Owner 提供後按原始 SHA256 逐位元同步。

## 2. 手機端路徑判定

- Path A（Android 真機）：`adb devices` 無裝置、Termux 不存在 → **DEVICE_BLOCKED**。未重複下載、未換 Runtime 版本、未用 emulator 冒充。
- Path B（C1 Direct Provider）：本輪訊息沒有 Owner 正式授權 → **未啟動**。C1 ADR 仍只是 R03 草案，不作架構批准。
- 依指令：若無批准且無真機，完成 Manifest 修正與規格同步後停止，不另開防禦性重構或第二個建置路徑。

## 3. 本輪實際可執行工作

- 修正 R03 manifest 漏列 6 個 tracked files 的問題（方案見下）。
- 統一 AGENTS.md 的三種執行模式，移除舊版 iOS 只有 Connected Client 的限制。
- 更新治理文件與交付 ZIP；不重建 APK／IPA，不偽造新平台產物。
