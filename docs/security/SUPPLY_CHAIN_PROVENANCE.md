# SUPPLY_CHAIN_PROVENANCE.md — R34 Runtime Asset Source Traceability (C122)

> Status: PARTIAL — pinned source provenance confirmed for build-input assets (bridge, zstd-jni, termlib, graphics-path, rootfs archive); donor-binary correspondence UNRESOLVED for proot, proot_loader, talloc, and 12 androc native libraries. Alpine rootfs 116-package tracing pending CI-side rootfs analysis (C132).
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

## Pending: Alpine rootfs 116-package license tracing (CI-side)

`docs/security/ALPINE_ROOTFS_PACKAGES.json` currently holds only `name` + `version` for 116 packages (schema `openpocket-alpine-rootfs-inventory-v1`, rootfs SHA256 `64941a3f…`, source `apk db /lib/apk/db/installed inside rootfs.tar.zst`).

Per C122, each package needs: architecture, license, origin, source repository, build recipe (APKBUILD). This requires:
1. Download `runtime-rootfs.tar.xz` (48 MB) on GitHub-hosted runner.
2. Parse `/lib/apk/db/installed` inside rootfs for name/version/arch/origin.
3. Map each package to its APKBUILD in Alpine aports repo (git.a.o or GitHub mirror) for license + source URL + build recipe.
4. Produce machine-readable inventory supplementing ALPINE_ROOTFS_PACKAGES.json.
5. Do NOT execute untrusted rootfs binaries; do NOT extract to host system directories.

This is CI-side work (large archive download + ELF/package analysis) and is blocked until a GitHub runner job is allocated for it. It does not block C120/C121 packaging, but blocks full supply-chain closure for public distribution.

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
