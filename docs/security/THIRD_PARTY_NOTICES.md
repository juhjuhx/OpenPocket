# THIRD_PARTY_NOTICES.md — R05 Android Runtime 參考

本輪只做隔離研究；以下為 Androc v0.7.5（固定 commit `bd019298…`）APK 內實際可見元件與其上游授權。主專案 MIT **不代表**內置二進位皆為 MIT。

| 元件 | APK 內路徑／來源 | 授權 | 義務／狀態 |
|---|---|---|---|
| Androc 主程式 | `classes.dex` / `app/src/**`，commit `bd019298…` | MIT | 保留 copyright 與來源 commit；尚未複製程式碼進 OpenPocket |
| OpenCode CLI | `lib/arm64-v8a/libopencode2_bin.so`，官方 `anomalyco/opencode` v2.4.2 musl | MIT | 版本固定；SHA256 見 `RUNTIME_LOCK.json` |
| musl loader | `libld_musl.so` | MIT | 保留通知 |
| proot / proot_loader | `libproot.so`, `libproot_loader.so`，termux/proot | GPL-2.0 | 若分發需提供原始碼或書面要約；不得改標 MIT |
| talloc | `libtalloc.so` | LGPL-3.0-or-later | 動態連結，需保留授權與原始碼取得方式 |
| GCC runtime | `libgcc_s.so`, `libstdcxx.so` | GPL-3.0 with GCC Runtime Exception | 保留例外條款與來源 |
| ripgrep | `librg.so` | MIT / Unlicense | 保留通知 |
| libc++ | `libc++_shared.so` | Apache-2.0 with LLVM exception | 保留通知 |
| zstd-jni | `libzstd-jni-1.5.6-8.so` | Apache-2.0（上游） | 保留通知 |
| Alpine musl rootfs | `assets/runtime/rootfs.tar.zst`，androc-market `runtime-rootfs-1` | 各 termux/Alpine 套件授權混合 | fetch script 無固定 SHA256 → **UNVERIFIED**，隔離 Preview 限定 |
| Android platform / build-tools | 建置期 SDK，不隨 OpenPocket 交付 | Android SDK License | 未納入本輪輸出 |
| OpenJDK 21 / Gradle | 仅 Androc `apk` flavor 工具鏈；本輪未取得 | GPL+CE / Apache-2.0 | 不納入本輪，避免再分發義務 |

## 義務處理

- 尚未分發任何含 GPL/LGPL 元件的 OpenPocket APK；本輪只交付研究文件、APK 靜態查證與 Git 來源。若後續建立 Standalone Preview APK，必須隨附本通知、上游 source offer 與個別元件版本。
- 不會以「PRoot 是獨立程序」為由宣稱無 GPL 義務；依實際分發方式評估。
- 不引入 Android SDK/JDK/Gradle 完整工具鏈進手機端或 OpenPocket Git。
- fetch scripts 無 SHA256 驗證的部分已由本輪 `RUNTIME_LOCK.json` 補上 pinned manifest；rootfs 仍標 UNVERIFIED，需正式取得並核對後才可升級。

## 第三方 APK 信任

Androc OC APK 由第三方開發者簽署（cert DN `CN=Adia, OU=Mobile, O=Adia, L=Local, ST=Local, C=CN`，SHA-256 `7d1262af…f512`）。簽章驗證成功只證明 APK 未被竄改，**不構成 Publisher identity 獨立驗證**；需 Owner 明確接受第三方信任風險後才能作為正式依賴。

## R06 補充

- Alpine musl rootfs `runtime-rootfs-1`：SHA256 `b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2`，48,836,824 bytes，7,409 tar entries；重打包為 `rootfs.tar.zst`（zstd 1.5.7），SHA256 `30756a530abc4ce580a1b229d873346d36967314fae73960e2a669da46cfd66a`。Publisher identity 仍未獨立驗證。
- Probe 实验依赖：`org.apache.commons:commons-compress:1.26.0`（Apache-2.0）、`com.github.luben:zstd-jni:1.5.6-8`（BSD-2-Clause 系列）。两者仅用于 `experiments/android-runtime-host/`，不是正式产品依赖。
- R06 Probe APK 为 signed debug experiment，不是产品发布物；若未来分发含 GPL/LGPL 元件，仍须履行对应源码义务。

## R07 補充

- R07 修正 rootfs zstd 重打包為 `xz -dc | zstd -19 -T0 -f`；新 rootfs.tar.zst SHA256 `64941a3f329023186c806e2760ad33e3b51f24ff4270d0a21fff6f818d3c24a8`（45,973,945 bytes）。R06 的舊 zst 摘要已失效，不可再用於建置。
- R07 Probe APK（signed debug experiment）SHA256 `7adca26f0a27266f49ef2b46ff65a75631dc8d17a468e40fa177d682a076b90e`，含 ARM64 Go Bridge ELF SHA256 `60267f85b830e227b5a9ca80b64555abf98f9cce2378c985dd1cbd2260395afb`。兩者皆非產品發行物；第三方 GPL/LGPL 義務未解除。
