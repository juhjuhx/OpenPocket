# B0 — Toolchain & Dependencies

## Release assets（全部實際下載並核對）

| 資產 | bytes | GitHub API digest / 本機 SHA256 |
|---|---|---|
| `opencode-2.4.2-android-aarch64-bundle.tar.gz` | 46,869,846 | `a09bbe4216c296604af5a173efbc594859eac4f9175b78bcfa0f8ff31886f6ee` |
| `opencode_2.4.2-1_aarch64.deb` | 40,429,500 | `7e9987140fef1013898bd54a5e06bafc7ab6fdbdb71a2a6ebdc78fc2be545117` |
| `SHA256SUMS` | 754 | `3a198875570ce9bf72eb3b05f93bc3cd1c4a2b786b20728adf3228ddbc7315a3` |
| `supply-chain-lock.json` | 3,844 | `5622221fd95ce132de3844148305cb24222fc20c18cd7d206be3a2a44225572c` |
| `report.json` | 855 | `49ba1fcea4c2b37c33df7ebc66f314fd068bec3a46913b6de39e2f48d4b2467c` |
| `InRelease` / `Release` / `Release.gpg` / `Packages` / `Packages.gz` / `opencode-termux.gpg` | — | `SHA256SUMS -c` 10/10 OK |

## 依賴版本（supply-chain-lock.json）

- opencode 2.4.2：commit `fc31a485…`，source SHA256 `81f3d918…`，bun 1.4.4，opentui 0.9.9。
- opentui 0.9.9：commit `c93d6f5a…`，Zig 0.17.1；Android 跳過 static archive/libc++ bundling，只建 bionic shared renderer。
- bun-pty `v0.4.11` / portable_pty `0.9`。
- DEB Depends：`bun (>= 1.4.4)`、`libc++`、`ripgrep`；Recommends `git`；Installed-Size 96,324 KB。
- `report.json`：708 files、96,745,496 bytes、5 個 native modules 附個別 SHA256。

## License / 簽章

- Repo license：MIT（Oh-My-Litecode Contributors），`LICENSE` 已由 raw content 確認。
- GPG：key ID `A2378F99E71DE07E` / fingerprint `0E5A71B65EFC2AFFC6096154A2378F99E71DE07E`；EDDSA 簽章 `Good signature`（InRelease、Release.gpg+Release）。公鑰 SHA256 `77eaf966…6687` 與 `setup-apt.sh` 釘選值一致。無 Web-of-Trust 鏈，需人工信任決策。

## 安裝腳本審查（未執行）

- `install.sh`（127 行）：檢查 `uname -m = aarch64` 與 API ≥ 28；確認 bun/rg/libc++；可選 `pkg install -y`；從 release 下載 `SHA256SUMS` 與 bundle 並驗證；替換 `@TERMUX_PREFIX@` 與 `__OPENCODE_VERSION__`；安裝到 `$PREFIX/lib/opencode` 與 `$PREFIX/bin/opencode`；移除legacy `~/.local/bin/opencode`。
- `setup-apt.sh`（47 行）：僅在 Termux prefix 與 apt-get 存在時執行；釘 pin GPG key SHA256；寫入 signed-by source；明確 `apt-get update`。
- DEB：無 maintainer scripts；launcher 匯出 `OPENCODE_DISABLE_AUTOUPDATE=1`。

## 更新與自動化治理

- 停用 Runtime `automations`（設定 `"automations": false`）。
- 不使用 plugin `name@latest`／version range 自動更新（Release notes 指出每 24h 自查更新）。
- 不啟用重型 MCP／RAG／Skills；不依賴家用電腦或外部自動化服務。

## 大小基線

- 下載：bundle 46.87 MB + deb 40.43 MB = 87.30 MB（兩者為替代路徑，非同時必需）。
- 解包/安裝：bundle 96.22 MB（du -sk）/ report 96.75 MB；deb installed-size 96.32 MB。
- 實際裝置安裝大小、安裝時間、啟動時間、RSS/FD/電池：**BLOCKED**（無設備）。
