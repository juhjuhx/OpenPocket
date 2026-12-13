# CORRESPONDING_SOURCE_OFFER.md — OpenPocket Lite R33.10 v18 GPL/LGPL 分發義務文件

> 生成日期：2026-12-13 · Builder DSH
> 適用產品：OpenPocket-Lite-R33.10-ARM64-v18.apk (SHA256 `8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6`, versionCode 18)
> 本文件為 GPL-2.0 / LGPL-3.0-or-later 元件的對應原始碼與書面要約，供正式分發前完成授權義務。

## 1. 封裝在 APK 內的 GPL/LGPL 元件

| 元件 | APK 路徑 | 授權 | SHA256 | 上游專案 | 上游來源網址 | 對應原始碼狀態 |
|---|---|---|---|---|---|---|
| PRoot | `lib/arm64-v8a/libproot.so` | GPL-2.0 | `68f1280728dd5e108f59c1a878f97b176e85e00e197ec0e68a5a47b0b0016b2e` | proot-me/proot | https://github.com/proot-me/proot | 未釘選上游 revision（Termux proot 套件二進位）；書面要約見 §2 |
| PRoot loader | `lib/arm64-v8a/libproot_loader.so` | GPL-2.0 | `1da54355333cca3fb6ee10e3b82a24df24fb230c99241ce83809bf9e240609b5` | proot-me/proot | https://github.com/proot-me/proot | 未釘選上游 revision（Termux proot 套件 loader）；書面要約見 §2 |
| talloc | `lib/arm64-v8a/libtalloc.so` | LGPL-3.0-or-later | `742b438c4d09e276985a61d44164c9de207b6d8cc268f3018cb3001961bcb309` | Samba talloc | https://git.samba.org/?p=talloc.git | 上游 revision 未釘選；書面要約見 §2 |

## 2. 書面要約（Written Offer）

OpenPocket 提供：對於 GPL-2.0 元件 (PRoot, PRoot loader) 與 LGPL-3.0-or-later 元件 (talloc)，若收到書面請求，OpenPocket 將在合理時間內以實體媒介（光碟或 USB 隨身碟）提供對應原始碼，收取不超過實體複製成本的合理費用。請求寄至 OpenPocket 專案聯絡地址（見 GitHub 頁面）。

此要約對任何第三方開放，有效期限為自本 APK 分發之日起至少三 (3) 年，或 GPL/LGPL 所要求之較長期間。

## 3. 授權文件隨附

本 APK 附隨 `THIRD_PARTY_NOTICES.md`，其中列明所有第三方元件、授權類型與義務。本文件 (`CORRESPONDING_SOURCE_OFFER.md`) 與 `THIRD_PARTY_NOTICES.md` 應與 APK 一起分發。

## 4. 未包含在本 APK 但屬 build-time 工具鏈（不分發）

| 元件 | 授權 | 備註 |
|---|---|---|
| Android SDK / NDK / Gradle | Apache-2.0 / 各自授權 | 僅用於建置，未封裝進 APK |
| OpenJDK / OpenJDK 17 | GPL-2.0 with Classpath Exception | 僅用於建置，未封裝進 APK |

## 5. 元件已自建（OpenPocket 主專案授權，非第三方）

| 元件 | 授權 |
|---|---|
| OpenPocket Go server/runtime | OpenPocket 主專案授權 |
| OpenPocket Web UI (index.html/style.css/app.js) | OpenPocket 主專案授權 |
| OpenPocket Go Bridge (libopenpocket_bridge.so) | OpenPocket 主專案授權 |

## 6. 第三方 publisher trust 裁決

OpenCode 2.4.2 (MIT) 來自官方 `anomalyco/opencode/releases/tag/v2.4.2`，SHA256 `0e818d340b8185938b614e0011cd845f1523533abe695f1f9a5cc2f78ddb3cf8`；本專案已在本地驗證 SHA256 與簽章。Publisher identity 信任裁決由 Owner 完成（見 `docs/security/THIRD_PARTY_NOTICES.md` §6）。
