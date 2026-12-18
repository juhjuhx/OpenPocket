# SUPPLY_CHAIN_PROVENANCE.md — R34 Runtime Asset Source Traceability (C122)

> Status: PARTIAL — pinned source provenance confirmed for build-input assets (bridge, zstd-jni, termlib, graphics-path, rootfs archive); donor-binary correspondence UNRESOLVED for proot, proot_loader, talloc, and 12 androc native libraries. Alpine rootfs 116-package inventory and historical APKBUILD tracing DONE in CI (run 49984171374, source a55bc12): alpine 3.20.9, aports 3.20-stable, 116/116 packages with license/origin/commit and APKBUILD fetched at each package's recorded commit. Full corresponding-source obligations still NOT fulfilled.
> Builder: DSH (sole Writer). Branch: fix/openpocket-r33-runtime-uat.
> No public artifact or release. THIRD_PARTY_REDISTRIBUTION_BLOCKED=true.

## Method

Every embedded native library is traced to a pinned upstream source with:
- repository / archive URL
- commit / release / version
- download SHA256 + bytes
- extracted native entry + SHA256 + bytes
- license (with upstream evidence URL)
- verification method (byte-for-byte vs runtime-assets.lock.json)

No floating references. No `curl | sh`. No unpinned rootfs. No main-track dependency.

## Confirmed source provenance (17 entries)

| # | Asset path | Source | Version / commit | License | License evidence | Verified vs lock | Donor correspondence |
|---|---|---|---|---|---|---|---|
| 1 | `jniLibs/arm64-v8a/libopenpocket_bridge.so` | OpenPocket Go server/runtime main package | source `f527ea6` (HEAD) | project license | LICENSE (repo root) | CI-built, `67cf4248…` 6,684,807 B, lock_match=true | CONFIRMED (built from this source) |
| 2 | `jniLibs/arm64-v8a/libproot.so` | Termux proot package build.sh (candidate only) | v5.1.107.105 (commit NOT pinned) | GPL-2.0 | build.sh TERMUX_PKG_LICENSE="GPL-2.0" | byte-for-byte, 255,240 B | UNRESOLVED (F132) |
| 3 | `jniLibs/arm64-v8a/libproot_loader.so` | Termux proot package build.sh (candidate only) | v5.1.107.105 | GPL-2.0 | build.sh TERMUX_PKG_LICENSE="GPL-2.0" | byte-for-byte, 18,136 B | UNRESOLVED (F132) |
| 4 | `jniLibs/arm64-v8a/libtalloc.so` | Termux talloc package build.sh (candidate only) | v2.5.0 | GPL-3.0 (Termux) vs LGPL-3.0-or-later (upstream Samba) — conflict | build.sh TERMUX_PKG_LICENSE="GPL-3.0"; upstream talloc.samba.org | byte-for-byte, 33,592 B | UNRESOLVED (F132) |
| 5 | `jniLibs/arm64-v8a/libld_musl.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 723,480 B | UNRESOLVED |
| 6 | `jniLibs/arm64-v8a/libstdcxx.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 2,820,600 B | UNRESOLVED |
| 7 | `jniLibs/arm64-v8a/libandroid-shmem.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 14,432 B | UNRESOLVED |
| 8 | `jniLibs/arm64-v8a/libgcc_s.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte | UNRESOLVED |
| 9 | `jniLibs/arm64-v8a/libc++_shared.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 9,236,352 B | UNRESOLVED |
| 10 | `jniLibs/arm64-v8a/libgit.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte | UNRESOLVED |
| 11 | `jniLibs/arm64-v8a/libocshell.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte | UNRESOLVED |
| 12 | `jniLibs/arm64-v8a/librg.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 4,868,920 B | UNRESOLVED |
| 13 | `jniLibs/arm64-v8a/libtagfix.so` | androc git tag v0.7.5 | commit bd01929841ab… | UNRESOLVED | — | byte-for-byte, 5,272 B | UNRESOLVED |
| 14 | `jniLibs/arm64-v8a/libzstd-jni-1.5.6-8.so` | Maven Central AAR com.github.luben:zstd-jni:1.5.6-8 | 1.5.6-8 | Apache-2.0 (AAR wrapper) / BSD-2-Clause (native zstd upstream) | POM + LICENSE in AAR | byte-for-byte, 600,064 B | CONFIRMED (AAR source) |
| 15 | `jniLibs/arm64-v8a/libjni_cb_term.so` | Maven Central AAR org.connectbot:termlib:0.3.14 | 0.3.14 | Apache-2.0 | POM + LICENSE in AAR | byte-for-byte, 3,575,496 B | CONFIRMED (AAR source) |
| 16 | `jniLibs/arm64-v8a/libandroidx.graphics.path.so` | Google Maven AAR androidx.graphics:graphics-path:1.0.1 | 1.0.1 | Apache-2.0 | POM + LICENSE in AAR | byte-for-byte, 10,096 B | CONFIRMED (AAR source) |
| 17 | `assets/runtime/rootfs.tar.zst` | androc-market runtime-rootfs-1 archive | runtime-rootfs-1 | mixed per package (UNVERIFIED at package level) | — | repack `64941a3f…` 45,973,945 B | CONFIRMED (archive source) |

## Source URLs and pins

- **OpenPocket Go Bridge**: built in GitHub Actions from `fix/openpocket-r33-runtime-uat` HEAD `f527ea69005b856b3ed8bde0429bc8a415653ab9`, tree `8842641f35d304e2c14f7321a36373ad35a7de8d`, flags `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags='-s -w -buildid='`. Packaging CI run `49802100312` success.
- **proot / proot_loader**: Termux build.sh `https://raw.githubusercontent.com/termux/termux-packages/master/packages/proot/build.sh` — TERMUX_PKG_VERSION=5.1.107.105, SRCURL=`https://github.com/termux/proot/archive/v5.1.107.105.zip`, SHA256 `d41ccba799f2998b19f13b89cf1bcc756cdd1f264f8d74f41fbf6bcf77990971`, LICENSE=GPL-2.0, DEPENDS=libandroid-shmem libtalloc, PROOT_UNBUNDLE_LOADER installs loader to `libexec/proot`. **Exact upstream commit not pinned by this session.**
- **talloc**: Termux build.sh `https://raw.githubusercontent.com/termux/termux-packages/master/packages/libtalloc/build.sh` — TERMUX_PKG_VERSION=2.5.0, SRCURL=`https://www.samba.org/ftp/talloc/talloc-2.5.0.tar.gz`, SHA256 `912afa237510ae542a7733998eb18a12bcda35ab6729c8e2ddb43e8d0ebab007`, LICENSE=GPL-3.0 (Termux) vs LGPL-3.0-or-later (upstream Samba talloc.samba.org). **License conflict noted; exact upstream commit not pinned.**
- **androc native libs (12)**: androc git tag v0.7.5, commit `bd01929841ab00068bbcaba769bb496381a28f29`, raw files from `https://raw.githubusercontent.com/a2heng/androc/bd01929841ab00068bbcaba769bb496381a28f29/`. Upstream release APK `androc-0.7.5-oc.apk` withdrawn (HTTP 404); tag tree carries identical files verified byte-for-byte.
- **zstd-jni AAR**: `https://repo1.maven.org/maven2/com/github/luben/zstd-jni/1.5.6-8/zstd-jni-1.5.6-8.aar`, SHA256 `d56f847e…`, bytes 1,106,738, entry `jni/arm64-v8a/libzstd-jni-1.5.6-8.so`.
- **termlib AAR**: `https://repo1.maven.org/maven2/org/connectbot/termlib/0.3.14/termlib-0.3.14.aar`, SHA256 `5eb7af40…`, bytes 4,269,218, entry `jni/arm64-v8a/libjni_cb_term.so`.
- **graphics-path AAR**: `https://dl.google.com/dl/android/maven2/androidx/graphics/graphics-path/1.0.1/graphics-path-1.0.1.aar`, SHA256 `8ca4032b…`, bytes 39,380, entry `jni/arm64-v8a/libandroidx.graphics.path.so`.
- **rootfs**: `https://github.com/a2heng/androc-market/releases/download/runtime-rootfs-1/runtime-rootfs.tar.xz`, SHA256 `b8fd57b6…`, bytes 48,836,824, repacked `xz -dc | zstd -19 -T0` (zstd 1.5.7 pinned) → `64941a3f…` 45,973,945 B.
- **OpenCode binary cross-check**: `https://github.com/anomalyco/opencode/releases/download/v2.4.2/opencode-linux-arm64-musl.tar.gz`, SHA256 `0e818d34…`, bytes 127,701,019; extracted `libopencode2_bin.so` SHA256 `f223e81d…` 264,903,784 B matches lock (not embedded in APK — runtime loads it separately).

## Alpine rootfs 116-package inventory (CI-side, DONE — R14-A / C132)

`docs/security/ALPINE_ROOTFS_PACKAGES.json` now records all 116 packages of the rootfs, each with:
`name`, `version`, `arch`, `license`, `origin`, `commit` (from `/lib/apk/db/installed`), plus the
historical APKBUILD evidence: `apkbuild_url`, `apkbuild_ref`, `apkbuild_kind` (`commit` or `branch`),
`apkbuild_license`, `apkbuild_source`, `apkbuild_pkgver`, `apkbuild_pkgrel`, `apkbuild_fetched`.

- Rootfs: `rootfs.tar.xz` SHA256 `b8fd57b6…` → rootfs.tar.zst SHA256 `64941a3f…`
- Alpine release: `3.20.9`; aports branch: `3.20-stable`
- Guards: package count must be 116; identity (name+version+arch) unique; `C:`-prefixed records parse as one package; fail-closed on mismatch.
- APKBUILD source order: GitHub mirror `alpinelinux/aports` at the package's recorded aports **commit** first, then GitLab, then the `3.20-stable` branch fallback; never moving `master`.
- CI run `49984171374` (source `a55bc12`): 116/116 packages, 116/116 APKBUILD fetched, package + alpine-inventory jobs SUCCESS.
- Self-test (`scripts/ci/alpine_inventory.py selftest`) proves lowercase `o`/`c` parsing, count guard, duplicate identity, missing-name guard, commit-first ordering, branch parser.

Not yet fulfilled: full corresponding-source archives for all 116 packages, per-package obligation decisions, and written offer. `THIRD_PARTY_REDISTRIBUTION_BLOCKED=true` remains until resolved.

## License conflicts requiring Controller decision

- **talloc**: Termux build.sh declares GPL-3.0; upstream Samba talloc declares LGPL-3.0-or-later. The embedded binary originates from Termux package. Need to determine which license applies and whether GPL-3.0 + LGPL-3.0-or-later co-existence in the APK is compliant.
- **Androc native libs (12)**: licenses UNRESOLVED — androc is a third-party app; its bundled native libraries' individual licenses not yet traced.

## Corresponding Source status

- PRoot (GPL-2.0): source URL identified (termux/proot v5.1.107.105 zip) but exact commit not pinned; corresponding source NOT fulfilled.
- PRoot loader (GPL-2.0): same as above.
- talloc (GPL-3.0/LGPL-3.0-or-later): source URL identified (samba.org talloc-2.5.0 tarball) but exact version/license conflict unresolved; corresponding source NOT fulfilled.

THIRD_PARTY_REDISTRIBUTION_BLOCKED remains true until all above resolved.

## CI evidence

- C120 packaging CI run `49808800724` on `bf807e1`: SUCCESS (verify + bridge-exact + package + receipt).
- CI-built APK: SHA256 `4f9049a6031fb2ffe0593835655ad6d521efc1932bfc5fd7619a05ddbb864547`, 183,936,850 B, bridge `67cf4248…` 6,684,807 B, CI test signer `048e8f56…`, `release_ready=false`.
- Negative controls: missing-asset `49802609606`, corrupt-asset `49802622871`, wrong-bridge `49802638846` — all failed closed (exit 1).

## R153 donor binary evidence (2026-12-17, evidence-backed)

### proot / proot_loader — donor binary version 5.1.107.98
- `strings libproot.so` contains `5.1.107.98` (NOT the 5.1.107.105 currently on Termux master). The binary was therefore built from an older Termux proot package.
- Termux termux-packages history (`gh api repos/termux/termux-packages/commits?path=packages/proot/build.sh`): commit `9aedff9c28af3ca93c42eb2c3074221893232ae9` (2026-10-19) `bump(main/proot): 5.1.107.98`.
- build.sh at that commit: `TERMUX_PKG_VERSION="5.1.107.98"`, `TERMUX_PKG_SRCURL=https://github.com/termux/proot/archive/v${TERMUX_PKG_VERSION}.zip`, `TERMUX_PKG_SHA256=9de61bddd6f5016d065e2755b72ff4747290e5f992562f031785b107b51d02ba`, `TERMUX_PKG_LICENSE="GPL-2.0"`, `TERMUX_PKG_DEPENDS="libandroid-shmem, libtalloc"`, `TERMUX_PKG_EXTRA_MAKE_ARGS="-C src PROOT_WITH_LIBANDROID_SHMEM=true"`, `export PROOT_UNBUNDLE_LOADER=$TERMUX_PREFIX/libexec/proot`.
- ELF `.comment` in the donor binary shows Android NDK clang r574158c (21.0.0) and r584948b (22.0.1) — consistent with Termux CI builds (static-linked deps compiled by different NDK revisions).
- Status: donor binary version string matches Termux proot 5.1.107.98; the build recipe commit is pinned. Reproducing the exact binary from source still requires running the Termux build at that commit (not done on M1; no heavy local toolchain).

- Archive verification (R153, 2026-12-17): downloaded `https://github.com/termux/proot/archive/v5.1.107.98.zip` → SHA256 `9de61bddd6f5016d065e2755b72ff4747290e5f992562f031785b107b51d02ba` (matches Termux build.sh pin). Termux package dirs at the recorded commits (`packages/proot@9aedff9c28af`, `packages/libtalloc@bddd9721910e`) contain only `build.sh` (+ `termux-chroot` for proot) and no patch files — the builds are direct from upstream archives with build.sh flags.

### talloc — donor binary version 2.5.0, upstream LGPL-3.0
- Disassembled `talloc_version_major` / `talloc_version_minor` in `libtalloc.so` (ELF .text, AArch64): `movz w0, #2` and `movz w0, #5` → **talloc 2.5.0**.
- Termux libtalloc history: commit `bddd9721910e` (2026-10-01) `bump(main/libtalloc): 2.5.0`; build.sh at that commit: `TERMUX_PKG_VERSION=2.5.0`, `TERMUX_PKG_SRCURL="https://www.samba.org/ftp/talloc/talloc-${TERMUX_PKG_VERSION}.tar.gz"`, `TERMUX_PKG_SHA256=912afa237510ae542a7733998eb18a12bcda35ab6729c8e2ddb43e8d0ebab007`, `TERMUX_PKG_LICENSE="GPL-3.0"`.
- Downloaded `talloc-2.5.0.tar.gz` (SHA256 `912afa237510ae542a7733998eb18a12bcda35ab6729c8e2ddb43e8d0ebab007` verified) and read its `LICENSE`: **GNU LESSER GENERAL PUBLIC LICENSE Version 3, 29 June 2007** → upstream talloc 2.5.0 is LGPL-3.0 (LGPL-3.0-or-later).
- androc `NOTICE` and `THIRD_PARTY_LICENSES.md` (commit `bd01929841ab…`) declare talloc `LGPL-3.0+` / `LGPL-3.0 (or later)`.
- Resolution: the Termux `build.sh` `GPL-3.0` string is Termux packaging metadata inconsistent with the upstream talloc LICENSE; the actual license of the talloc library is **LGPL-3.0-or-later** (upstream LICENSE + androc NOTICE). The donor binary matches talloc 2.5.0 by version symbols.

### androc native library licenses (androc NOTICE @ commit bd01929841ab, 2026-11-28)
- `libproot.so`, `libproot_loader.so` — proot — GPL-2.0 (termux/proot)
- `libtalloc.so` — talloc — LGPL-3.0+ (talloc.samba.org)
- `libstdcxx.so`, `libgcc_s.so` — GCC runtime — GPL-3.0 with GCC runtime exception
- `libc++_shared.so` — LLVM libc++ — Apache-2.0 with LLVM exception
- `libld_musl.so` — musl — MIT (musl.libc.org)
- `librg.so` — ripgrep — MIT / Unlicense
- `libandroid-shmem.so` — Termux libandroid-shmem — BSD-3-Clause (Termux build.sh `TERMUX_PKG_LICENSE="BSD 3-Clause"`, v0.7)
- `libgit.so`, `libocshell.so`, `libtagfix.so` — small launcher scripts written for the androc project — MIT
- androc app itself — MIT (androc LICENSE). jniLibs present since androc initial commit `e95034c345` (2026-11-09); androc v0.7.5 commit `bd01929841ab` is 2026-11-28.
- Note: the androc NOTICE declares these licenses but does not publish the exact Termux package versions of its bundled native libs; the proot/talloc version evidence above comes from the binaries themselves.

### Remaining R153 obligations
- Reproduce proot 5.1.107.98 + talloc 2.5.0 from the pinned Termux recipes (build.sh + patches at the recorded commits) on a GitHub-hosted runner and compare ELF hashes (not done; would be a new CI job).
- Supply the corresponding source / written offer for GPL-2.0 proot + LGPL-3.0-or-later talloc + GPL-3.0-with-exception libstdcxx/libgcc_s before any public distribution (THIRD_PARTY_REDISTRIBUTION_BLOCKED remains true).
- Publisher identity trust for androc (third-party) still requires Owner adjudication.
