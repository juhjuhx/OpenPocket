# OpenPocket B0-P0-001 — Android Standalone Runtime 可行性報告

日期：2026-11-30 · 狀態：**BLOCKED（真機未驗證）** · 交 ChatGPT 獨立 Reviewer 審查

## 0. 工程對帳

- 指令要求的 EXPECTED_BASE_SHA：`d02093587ba37f751fd6579414a2c23cefa7fde5`。
- **實際 HEAD：`69503fdc1438c2590b31edaf685225131f1d193a`**（B1 完成後），比對帳基線多 5 個已提交 commit（B1 + 4 個 manifest 修正）。無未提交變更、無第二個 Builder、工作樹未被覆蓋。
- `git status`：0 changes；`git fsck --full --no-dangling`：0。
- 指定文件中 `AGENTS.md`、`TODO.md` 存在；`PRODUCT_AND_DECISIONS.md`、`STATUS_AND_ROADMAP.md`、`NEXT_BUILDER.md` **不存在**（已如實回報，未杜撰內容）。
- Android 裝置盤點：`adb devices` 無裝置；本機無 Termux CLI／prefix。無 Owner 授權的真機。

## 1. 統計與結論

| 項目 | 結果 |
|---|---|
| 候選 Release | `Spectra010s/opencode-termux` v2.4.2，tag commit `dc529b92abebe58383b27b26bf57200b9737b99c`，published 2026-11-27T12:29:13Z |
| 資產 | 13 個；bundle 46,869,846 B、deb 40,429,500 B；GitHub API digest 與本機下載 SHA256 **全部相符**（`SHA256SUMS` 10/10 OK） |
| 預期 SHA | bundle `a09bbe…6ee` ✅；deb `7e9987…117` ✅ |
| 簽章 | `InRelease` 與 `Release.gpg + Release` 皆 `Good signature`，EDDSA key `0E5A71B65EFC2AFFC6096154A2378F99E71DE07E`；本機導入的公鑰指紋與 `setup-apt.sh` 釘選 SHA256 `77eaf9…887` 相符；無 Web-of-Trust 鏈，標為未認證但可驗證簽章 |
| License | repo MIT（Oh-My-Litecode Contributors） |
| 依賴 | Bun 1.4.4、OpenTUI 0.9.9（Zig 0.17.1、bionic shared renderer）、bun-pty v0.4.11 / portable_pty 0.9、libc++、ripgrep；DEB Depends 一致 |
| 安裝腳本 | 已逐行審查 `install.sh` 與 `setup-apt.sh`；**未執行**任何 `curl | sh`；無 root、無 SELinux 關閉、無 W^X 例外 |
| ABI | 4/5 native 模組為 bionic 相容（libc.so / libdl.so / libc++_shared.so）；`iroh.linux-arm64-gnu-y1p1fc85.node` 依賴 `ld-linux-aarch64.so.1` 與 `libc.so.6`（glibc），在 JS chunk 中被直接 reference，**是否於 Android 啟動路徑載入無法靜態證明**，列為 P0 風險 |
| 更新機制 | launcher 預設 `OPENCODE_DISABLE_AUTOUPDATE=1`；APT source 需明確 `apt-get update`；安裝.sh 無 maintainer script；DEB control 無 postinst/preinst；Release notes 提到 plugin 24h 自我更新與 Automations，需以設定關閉 |
| 真機驗證 | **BLOCKED**：無授權 Android ARM64 設備、無 Termux 環境。未模擬真機通過，未產生假 APK |

## 2. 最小可行路徑（暫定）

Spectra010s v2.4.2 是唯一已靜態查驗過的第一候選，**不切換**到 Astreele/opencode-android 或 PRoot；沒有足夠證據證明第一候選不可用。任何版本遷移都需先提交 ADR，本輪不提交遷移 ADR。

繼續條件：取得 Owner 授權的 ARM64 真機 + Termux，先確認 `iroh` glibc 模組是否實際載入；若可啟動 loopback server，再進行 ADR 與 B2 的可行性判定。P0 未通過，不進入 B2/B3。

## 3. 下一步最小工作

1. 在授權真機安裝 Termux（`bun`、`ripgrep`、`libc++`），以 `--version 2.4.2` 釘 pin 安裝 bundle，核對 version 與 SHA256SUMS。
2. 啟動 loopback server 並以 OpenPocket 既有 contract tests 驗證 catalog/session/prompt/messages/interrupt。
3. 明確設定 `"automations": false` 且確認 plugin 自動更新關閉；確認 deny policy 生效後才做一次合法免費文字推論。
4. 記錄 provider/model/cost/tokens、session 重啟續接、RSS/FD/下載與安裝大小、電池觀察；再提交正式 ADR。
