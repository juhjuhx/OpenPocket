# CORRESPONDING_SOURCE_OFFER.md — OpenPocket Lite R33.10 v18 GPL/LGPL 分發義務文件

> 生成日期：2026-12-13 · Builder DSH
> STATUS: DRAFT_SOURCE_COMPLIANCE_RECORD — NOT VERIFIED FOR PUBLIC DISTRIBUTION
> 適用產品：OpenPocket-Lite-R33.10-ARM64-v18.apk (SHA256 `8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6`, versionCode 18)
> R11 補充：CI 測試簽章候選 `4f9049a6…4547`（source `72c6135`，未分發、非 release-ready）內嵌同一組 PRoot/Loader/talloc/rootfs 二進位（SHA256 不變）；本文件所載義務對任何正式分發同樣適用，尚未履行。
> 本文件記錄 GPL-2.0 / LGPL-3.0-or-later 元件的未完成對應原始碼與書面要約義務。此文件不代表已履行 GPL/LGPL 條款，也不新增未經 Owner 核准的實體媒介交付承諾。

## 1. 封裝在 APK 內的 GPL/LGPL 元件

| 元件 | APK 路徑 | 授權 | SHA256 | 上游專案 | 上游來源網址 | 對應原始碼狀態 |
|---|---|---|---|---|---|---|
| PRoot | `lib/arm64-v8a/libproot.so` | GPL-2.0 | `68f1280728dd5e108f59c1a878f97b176e85e00e197ec0e68a5a47b0b0016b2e` | proot-me/proot | https://github.com/proot-me/proot | R153: donor binary 內嵌版本字串 `5.1.107.98`（非 master 的 5.1.107.105）；Termux commit `9aedff9c28af3ca93c42eb2c3074221893232ae9` (2026-10-19) bump 5.1.107.98，SRCURL=https://github.com/termux/proot/archive/v5.1.107.98.zip，SHA256 `9de61bddd6f5016d065e2755b72ff4747290e5f992562f031785b107b51d02ba`，LICENSE GPL-2.0，PROOT_WITH_LIBANDROID_SHMEM=true，PROOT_UNBUNDLE_LOADER；建置配方 commit 已釘選，尚未從原始碼重現二進位；Corresponding Source obligation NOT fulfilled；書面要約見 §2 |
| PRoot loader | `lib/arm64-v8a/libproot_loader.so` | GPL-2.0 | `1da54355333cca3fb6ee10e3b82a24df24fb230c99241ce83809bf9e240609b5` | proot-me/proot | https://github.com/proot-me/proot | Termux pin v5.1.107.105 (build.sh installs loader via PROOT_UNBUNDLE_LOADER to libexec/proot); exact upstream commit NOT pinned by this session — Corresponding Source obligation NOT fulfilled; 書面要約見 §2 |
| talloc | `lib/arm64-v8a/libtalloc.so` | LGPL-3.0-or-later | `742b438c4d09e276985a61d44164c9de207b6d8cc268f3018cb3001961bcb309` | Samba talloc | https://talloc.samba.org/ | R153: ELF `talloc_version_major`=2 / `minor`=5 → talloc 2.5.0；Termux libtalloc 2.5.0 bump commit `bddd9721910e` (2026-10-01)，SRCURL=https://www.samba.org/ftp/talloc/talloc-2.5.0.tar.gz，SHA256 `912afa237510ae542a7733998eb18a12bcda35ab6729c8e2ddb43e8d0ebab007`（已驗證下載），tarball LICENSE = GNU LGPL v3；Termux build.sh 的 GPL-3.0 屬包裝 metadata；尚未從原始碼重現二進位；Corresponding Source obligation NOT fulfilled；書面要約見 §2 |

## 2. 書面要約（Written Offer）

目前尚未取得可證明對應本 APK 二進位的完整原始碼、必要 Patch、建置配方及已驗證履行管道。此文件記錄未完成的分發義務，不代表已履行 GPL/LGPL 條款，也不新增未經 Owner 核准的實體媒介交付承諾。此前分發可能已產生的義務仍須處理。

## 3. 授權文件隨附

本 APK 附隨 `THIRD_PARTY_NOTICES.md`，其中列明所有第三方元件、授權類型與義務。公開 Release 未附完整對應原始碼；`CORRESPONDING_SOURCE_OFFER.md` 與 `THIRD_PARTY_NOTICES.md` 記錄的是待完成的授權義務，並非已隨 APK 分發的原始碼。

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

OpenCode archive digest verified; Androc publisher identity remains independently unverified. Release authorization does not establish publisher identity or license compliance.
