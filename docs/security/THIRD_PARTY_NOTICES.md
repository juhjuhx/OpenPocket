# THIRD_PARTY_NOTICES.md — OpenPocket Lite R33 生產候選第三方授權通知

本文檔列出 OpenPocket Lite R33 APK 內所有第三方元件及其上游授權。主專案原始碼為 OpenPocket 授權（見 LICENSE），**不代表**內置二進位皆為同一授權。

## 內置 APK 元件

| 元件 | APK 內路徑 | 授權 | 義務／狀態 |
|---|---|---|---|
| OpenCode CLI (OpenCode Linux ARM64 musl) | `assets/runtime/opencode-linux-arm64-musl` → `lib/arm64-v8a/libopencode2_bin.so` | MIT | 版本 2.4.2 固定；SHA256 `f223e81d…`；須保留 copyright 與來源 |
| PRoot | `lib/arm64-v8a/libproot.so` | GPL-2.0 | SHA256 `68f1280728dd5e108f59c1a878f97b176e85e00e197ec0e68a5a47b0b0016b2e`；上游 proot-me/proot (https://github.com/proot-me/proot)；Termux pin v5.1.107.105 (build.sh https://raw.githubusercontent.com/termux/termux-packages/master/packages/proot/build.sh，SRCURL=https://github.com/termux/proot/archive/v5.1.107.105.zip，sha256 d41ccba799f2998b19f13b89cf1bcc756cdd1f264f8d74f41fbf6bcf77990971)；對應原始碼/書面要約見 `docs/security/CORRESPONDING_SOURCE_OFFER.md`；**上游 revision 未釘選，分發義務未履行** |
| PRoot loader | `lib/arm64-v8a/libproot_loader.so` | GPL-2.0 | SHA256 `1da54355333cca3fb6ee10e3b82a24df24fb230c99241ce83809bf9e240609b5`；上游 proot-me/proot (https://github.com/proot-me/proot)；Termux pin v5.1.107.105，loader 由 PROOT_UNBUNDLE_LOADER 安裝至 libexec/proot；對應原始碼/書面要約見 `docs/security/CORRESPONDING_SOURCE_OFFER.md`；**上游 revision 未釘選，分發義務未履行** |
| talloc | `lib/arm64-v8a/libtalloc.so` | **LGPL-3.0-or-later** (upstream talloc 2.5.0 LICENSE；Termux build.sh 標示 GPL-3.0 屬包裝 metadata，與上游 LICENSE 不一致；androc NOTICE 標示 LGPL-3.0+) | SHA256 `742b438c4d09e276985a61d44164c9de207b6d8cc268f3018cb3001961bcb309`；版本由 ELF `talloc_version_major`=2 / `minor`=5 判定為 2.5.0；上游 Samba talloc (https://talloc.samba.org/)；Termux libtalloc 2.5.0 bump commit `bddd9721910e` (2026-10-01)，SRCURL=https://www.samba.org/ftp/talloc/talloc-2.5.0.tar.gz，sha256 `912afa237510ae542a7733998eb18a12bcda35ab6729c8e2ddb43e8d0ebab007`；對應原始碼/書面要約見 `docs/security/CORRESPONDING_SOURCE_OFFER.md`；**分發義務未履行** |
| Alpine musl rootfs | `assets/runtime/rootfs.tar.zst` | 各 Alpine 套件授權混合 (MIXED) | SHA256 `64941a3f329023186c806e2760ad33e3b51f24ff4270d0a21fff6f818d3c24a8`；Rootfs 二進位 SHA256 已釘選；116 套件清單見 `ALPINE_ROOTFS_PACKAGES.json`（Alpine 3.20.9 / aports 3.20-stable，逐套件含 license/origin/commit 與歷史提交 APKBUILD，CI run `49984171374`）；完整對應原始碼與書面要約尚未履行 |
| zstd-jni | `lib/arm64-v8a/libzstd-jni-1.5.6-8.so` | BSD-2-Clause | 保留通知；上游 luben/zstd-jni 1.5.6-8 |
| zstd-jni AAR | Maven `com.github.luben:zstd-jni:1.5.6-8` | Apache-2.0 (upstream) | R11 資產來源：Maven Central AAR sha256 `d56f847e…` |
| termlib | `lib/arm64-v8a/libjni_cb_term.so` | Apache-2.0 | R11 資產來源：Maven `org.connectbot:termlib:0.3.14` AAR sha256 `5eb7af40…` |
| androidx.graphics.path | `lib/arm64-v8a/libandroidx.graphics.path.so` | Apache-2.0 | R11 資產來源：Google Maven `androidx.graphics:graphics-path:1.0.1` AAR sha256 `8ca4032b…` |
| androc runtime libs | `lib/arm64-v8a/lib*.so` (12 檔) | 各上游授權（見 androc NOTICE @ `bd019298`）：libstdcxx/libgcc_s GPL-3.0 with GCC runtime exception；libc++_shared Apache-2.0 with LLVM exception；libld_musl MIT；librg MIT/Unlicense；libandroid-shmem BSD-3-Clause (Termux v0.7)；libgit/libocshell/libtagfix MIT (androc project)；libproot/libproot_loader GPL-2.0；libtalloc LGPL-3.0+ | R11 資產來源：androc git tag v0.7.5 commit `bd019298…`（上游 release APK 已撤回）；授權來源：androc `NOTICE` / `THIRD_PARTY_LICENSES.md` @ `bd019298` |
| commons-compress | `assets/` (androidTest 僅，不隨正式 APK) | Apache-2.0 | 保留通知 |

## OpenPocket 內部元件

| 元件 | 授權 | 備註 |
|---|---|---|
| OpenPocket Go server/runtime | OpenPocket 主專案授權 | Go stdlib 實作，自建 |
| OpenPocket Web UI (index.html/style.css/app.js) | OpenPocket 主專案授權 | Vanilla HTML/CSS/JS，<100 KiB |
| OpenPocket Go Bridge (libopenpocket_bridge.so) | OpenPocket 主專案授權 | Go stdlib 實作，自建 |

## 義務處理

- v18 APK 曾於 GitHub 公開為 prerelease；目前公開分發合規仍待獨立驗收。若後續建立 Standalone Preview APK，必須隨附本通知、上游 source offer 與個別元件版本。
- 不會以「PRoot 是獨立程序」為由宣稱無 GPL 義務；依實際分發方式評估。
- 不引入 Android SDK/JDK/Gradle 完整工具鏈進手機端或 OpenPocket Git。
- Rootfs 二進位 SHA256 已釘選；116 個套件的完整來源與授權合規未驗證。
- OpenCode 由官方 `anomalyco/opencode` v2.4.2 發布，MIT 授權；第三方 publisher trust 仍需 Owner 明確接受。

## 第三方 Runtime 來源證明

OpenCode 2.4.2 來自官方發佈 `anomalyco/opencode/releases/tag/v2.4.2`，SHA256 `0e818d340b8185938b614e0011cd845f1523533abe695f1f9a5cc2f78ddb3cf8`。簽章驗證成功只證明二進位未被竄改，不構成 Publisher identity 獨立驗證；需 Owner 明確接受第三方信任風險後才能作為正式依賴。

## R33 清理與冗餘移除

- R32.1 已將 dist/r19–r23 與 dist/lite-r30 刪除，archive/r19 已移至 B003 外接磁碟；本輪新增淨釋放空間已於 R32-30/R33-28 獨立列報，不重複計入歷史清理量。
