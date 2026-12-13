# RELEASE_BLOCKERS — 第三方與正式分發阻斷清单（R11）

> 狀態：**RELEASE_READY: NO**。Builder DSH 2026-12-01。本輪不發布、不上架、不擅自分發第三方二進位。

## 1. Artifact integrity — 通過（凍結）
- R09 產品 APK `1ceec623…59e5` 193,200,071 B；apksigner v2 through cert `7780da26…bb92`、zipalign 16 OK、ZIP CRC OK；內嵌 rootfs `64941a3f…24a8`、bridge `78e4c4d1…400a`、opencode `f223e81d…16e48` 與 `RUNTIME_LOCK.json` 一致（R09 驗證）。
- R10 source/bundle/review ZIP SHA 與交付工作單逐字一致：source `3c3e3b9e…0925`、bundle `c0e01681…dd95`、review `58201368…4d81`；本輪重新對帳無差異。
- 注意：完整性 ≠ 授權；byte-identical 不代表 publisher 可信。

## 2. Publisher identity — 阻斷
- `RUNTIME_LOCK.json`：`androc-oc-apk 0.7.5 VERIFIED_BYTES_UNTRUSTED_PUBLISHER`（`6c3c1f9d…637c9`）、`androc-runtime-rootfs BYTES_VERIFIED_PUBLISHER_UNTRUSTED`（`b8fd57b6…ad2b2`）。
- `THIRD_PARTY_NOTICES.md`：Androc debug cert DN `CN=Adia…` cert SHA-256 `7d1262af…f512`；**簽章驗證不等於 publisher identity 驗證**。
- 需 Owner 對第三方 publisher 明確信任裁決，不能用「hash 對了」代替。

## 3. License compliance — 阻斷
- 已辨識：Androc 主程式 MIT；OpenCode CLI 2.4.2 MIT；musl loader MIT；proot/proot_loader **GPL-2.0**；talloc **LGPL-3.0-or-later**；GCC runtime GPL-3.0 + Runtime Exception；ripgrep MIT/Unlicense；libc++ Apache-2.0 w/ LLVM exception；zstd-jni Apache-2.0（上游）/BSD-2-Clause（Probe）；Alpine musl rootfs **混合授權 UNVERIFIED**。
- 需逐構件核對實際版本、封裝方式（static/dynamic）與分發條件；rootfs 混合授權需盤點到套件層級。

## 4. Corresponding source requirements — 阻斷
- GPL-2.0（proot / proot_loader）、LGPL-3.0（talloc）在我方 APK 中動態/靜態封裝，正式分發須提供對應原始碼或符合條款的書面要約 + 授權說明。
- 目前**未**隨交付包附上對應原始碼/要約；不得在授權義務完成前分發。

## 5. Runtime compatibility — 部分阻斷
- 已在 ARM64 Android 15 emulator（page 4096）實際通過 OpenCode 2.4.2 + Go Bridge 全流程（R09/R10）。
- **16 KB page size 實跑 NOT_RUN**（靜態 ELF LOAD alignment ≥16 KB 只是必要條件，不是 runtime PASS）。
- 實體 Android 裝置 `DEVICE_VERIFIED BLOCKED`（無授權真機）。

## 6. 正式簽署與發布資格 — 阻斷
- 目前只有 debug keystore（`b1-debug.keystore`，cert `7780da26…bb92`）；無 release signing/team/distribution 授權。
- 無 Owner 正式分發核准；TODO B3/C2/F3 未勾；不得 push/merge/上架/觸發 Actions。
- 需第三方合規完成 + Owner 信任裁決 + 正式簽署/分发授權，三者皆備才可將 RELEASE_READY 改為 YES。

## 本輪行動

## R33.10 v18 最新裁決
Owner 已授權建立 GitHub Release（Release ID 479660282），APK 已上傳為 Asset ID 870989146，Tag `untagged-85fa9ae285969fe29f2e` 指向 PRODUCT_SHA `f8e9c8cabb8230e14303bee808adf3d537c1a0e9`，Target 已對帳。Release 已恢復為 Draft（draft=true），所有資產（APK、SHA256SUMS、RELEASE.txt）保留。

實際 TASK-01 結果：Release 恢復 Draft，資產完全保留，未刪除 APK、未建立重複 Release。

公開分發狀態：PUBLIC_DISTRIBUTION_VERIFIED=NO、RELEASE_READY=NO。

未釘選的 PRoot/talloc 上游 revision、Alpine rootfs 116 個套件完整分發合規、Publisher provenance、正式簽署/分發授權、實體裝置驗收（DEVICE_VERIFIED BLOCKED）、Live Provider 驗收（LIVE_PROVIDER_VERIFIED=NO）均仍為公開分發缺口，由 Controller 持有研究責任。

不再使用「等待 Owner 授權發布」作為當前阻斷；Owner 已授權建立 Release，現阻斷為第三方合規與Publisher信任裁決。
