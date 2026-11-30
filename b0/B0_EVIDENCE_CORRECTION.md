# B0 證據修正（R02-P0）

狀態：**ERRATA / 保留原始證據**。本文件不修改 `logs/`，只更正 B0_REPORT.md 中兩處分母錯誤，並補上更精確的 ABI 分析。

## 1. 分母更正

| 項目 | B0_REPORT 原寫法（錯誤） | 原始證據實際值 |
|---|---|---|
| Release 資產數 | 13 | **11**（`logs/release-assets.txt` 11 筆 + header；GitHub API `assets` 長度 = 11；網頁 "Assets 13" 與 API 不一致，以 API 與本機清單為準） |
| `SHA256SUMS -c` | 10/10 OK | **9/9 OK**（`logs/sha256sums.txt` 9 行 `OK`；SHA256SUMS 檔案本身不在自己的清單中） |

全部 11 個 API 資產的本機 SHA256 與 GitHub `digest` **11/11 MATCH**；bundle 與 deb 仍與 Owner 指定 SHA256 一致。

## 2. 完整 SHA256SUMS（9 筆，逐字）

```
ca9711f6760ac76ae98688e13367515e252b68f47537cdce653b5e1368fac327  Packages
6c165556df65108289b1997e86701b8988531d9e205a8c40039d54b38266a14d  Packages.gz
fb2bf936d343cf8d081ec84b0fde8f32924f64692da4b6ebb07d9cde3aedba1c  Release
a09bbe4216c296604af5a173efbc594859eac4f9175b78bcfa0f8ff31886f6ee  opencode-2.4.2-android-aarch64-bundle.tar.gz
7e9987140fef1013898bd54a5e06bafc7ab6fdbdb71a2a6ebdc78fc2be545117  opencode_2.4.2-1_aarch64.deb
49ba1fcea4c2b37c33df7ebc66f314fd068bec3a46913b6de39e2f48d4b2467c  report.json
5622221fd95ce132de3844148305cb24222fc20c18cd7d206be3a2a44225572c  supply-chain-lock.json
0586618613b3c2c036fd592556cc5044812789bf1685f2d92f100a5d4c43d11e  Release.gpg
687a2894ac152c6ded3df75206dac0044dbfb12ad2bf33569e137959fa0d07e7  InRelease
```

`opencode-termux.gpg` 與 `SHA256SUMS` 本身由 API digest 另外核對（皆 MATCH），不在上表 9 筆內。

## 3. 公鑰與簽章

- GPG `ed25519/A2378F99E71DE07E`，完整指紋 `0E5A 71B6 5EFC 2AFF C609 6154 A237 8F99 E71D E07E`。
- 公鑰 SHA256 `77eaf966ce2310e402201e5aa217dc34652ab4622b4476886ad5306305bb6687`，與 `setup-apt.sh` 釘選值一致。
- `InRelease` 與 `Release.gpg + Release` 皆 `Good signature`；UID trust 為 `[unknown]`。
- **GPG 簽章正確 ≠ Publisher identity 信任**。此為第三方套件，Owner 仍需裁決是否信任 Spectra010s 發行者；未因簽章正确而宣稱供應鏈完全可信。

## 4. iroh ELF 精確複查（非字串推論）

以 ELF64 section header 解析 `.dynamic`（33 entries）與 `.dynsym`（178 entries）：

```
DT_NEEDED = libgcc_s.so.1
DT_NEEDED = libm.so.6
DT_NEEDED = libc.so.6
DT_NEEDED = ld-linux-aarch64.so.1
```

dynsym 導入符號包含 `napi_create_promise`、`napi_get_global`、`memcpy`、`getcwd`、`strlen`、`getifaddrs`、`sendto`、`_Unwind_Backtrace` 等 N-API + glibc 呼叫。這不是 bionic/ART 可載入的模組。

JS 載入路徑（`chunk-qvy50b2v.js`, offset 62815）：

```
var WD=u(function(sSe,Sse){Sse.exports=H("@TERMUX_PREFIX@/lib/opencode/iroh.linux-arm64-gnu-y1p1fc85.node")});
```

`install.sh` 會把 `@TERMUX_PREFIX@/lib/opencode` 替換為 `$prefix/lib/opencode`，因此路徑解析會指向 TERMUX prefix，但 ELF 仍需 glibc loader。**是否實際載入仍未證明**；真機需觀察首次 `opencode --version` 與 server 啟動。若因此失敗，提交完整錯誤給 Reviewer 裁決 bionic 重置方案；不自行換版本或改用 PRoot/Astreele。

## 5. 第三方套件風險

- 上游 packaging repo 為個人 GitHub 帳號，非 OpenCode 官方 Android 發行；APT source 指向 GitHub releases "latest"，需以 `--version 2.4.2` 或 deb 釘 pin。
- Release notes 提到 plugin `name@latest` 每 24h 自我更新與 Automations；必須明確停用。
- 真機政策 deny 未確認前不啟用工具操作；不降低全域權限。
