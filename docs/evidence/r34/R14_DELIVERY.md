# R14 — Owner Candidate Delivery checkpoint

- Branch: `fix/openpocket-r33-runtime-uat` · PR #3 OPEN
- Base: `71af62a2d5beac1378d3adfa0291dd857c0c7bab`
- HEAD: `4ae063baeb7da3280c543b22687f68ba386b050e` · tree `7ad7cada382944cac7339187d13d7d160d65ec92`
- Gates: `LIVE_PROVIDER_VERIFIED=NO`, `PHYSICAL_DEVICE_VERIFIED=NO`, `RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`
- `THIRD_PARTY_REDISTRIBUTION_BLOCKED=true` (unchanged)

## R14-A Alpine 116-package inventory (CI)

- Script `scripts/ci/alpine_inventory.py`: lowercase `o`/`c` apk db fields; `C:`-prefixed record parsing (old parser produced 232 records for 116 packages); 116-count guard; unique identity (name+version+arch); historical APKBUILD fetch from GitHub mirror `alpinelinux/aports` at the package's recorded aports commit first, then `3.20-stable` branch, never `master`; `selftest` subcommand with 6 fail-closed checks; full JSON written + printed.
- CI run `49984171374` (`a55bc12`): `package` success, `alpine-inventory` success — 116/116 packages, 116/116 APKBUILD fetched; Alpine 3.20.9, aports `3.20-stable`.
- Persisted `docs/security/ALPINE_ROOTFS_PACKAGES.json` (116 packages with name/version/arch/license/origin/commit + apkbuild URL/ref/kind/license/source/pkgver/pkgrel), `rootfsSHA256 64941a3f…`, `rootfsSourceArchiveSHA256 b8fd57b6…`.
- `docs/security/SBOM.json`, `SUPPLY_CHAIN_PROVENANCE.md`, `THIRD_PARTY_NOTICES.md`, `R34_STATE.md` updated.
- Not yet fulfilled: full corresponding-source archives for all 116 packages, written offer, per-package obligation decisions.

## R14-B Private delivery contract

- `scripts/ci/delivery_sign.py` (committed `ac48c0a`, CI `49974809771` SUCCESS): verify candidate identity → `apksigner sign` with Owner keystore → re-verify signer fingerprint equals expected Owner `7780da26…bb92` (full SHA256) → `zipalign -c -P 16 4` → receipt JSON. Never uploads APK/keystore/password.
- Local validation with an ephemeral test keystore (not Owner key; test cert SHA256 `b97f3088b771646e3c687501a907277e2f56ae9f9c9f5a8f4e2132301effb88e`), on a copy of `dist/lite-r34-v19/OpenPocket-R34-ARM64-v19.apk`:
  - positive: exit 0, receipt written `owner_signer_match=false`, `scheme_v2=true`, `zipalign_4=true`, `page_align_16kb=true`, `extract_native_libs=true`, `version_code=19`;
  - negative (default expected Owner sha): exit 1 `DELIVERY FAILED: signer fingerprint b97f… != expected Owner 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92`.
- Fixes in `4ae063b`: `zipalign -c -P 16 4` (v19 is 4-byte aligned with 16 KB page-aligned libs, not all-16-byte aligned); `extractNativeLibs(0x…)=true` regex matches resource id `0x010104ea`.
- `apk_receipt.py` also updated to the same regex; CI run `49994711401` on `4ae063b` SUCCESS (`package` + `alpine-inventory`), receipt `extract_native_libs: true`.
- Private transfer channel: **BLOCKED_PRIVATE_TRANSFER** — no Owner-authorized private channel exists; no APK uploaded to GitHub.

## Candidate identity (CI-built, 4ae063b)

- Source `4ae063baeb7da3280c543b22687f68ba386b050e`, tree `7ad7cada382944cac7339187d13d7d160d65ec92`, CI run `49994711401`
- APK SHA256 `c15c5b0e620fc6dd673a9f03157027e9fe3559b28cdc1d5a2e944052fbae671e`, 183,936,850 B, versionCode 19, `r34-owner-candidate-v19`
- Bridge `67cf4248095039c2c80813cb481eb7659dfe15694699b7760c9dd61c47e64c24` 6,684,807 B
- CI test signer `CN=OpenPocket CI Test…` cert `30f32a68ea996ff1d4cdfca9ea2ce3482f67faa36ca4cdaf82458ef119be6938`, v2, scope `ci-test-ephemeral`, `owner_upgrade_signer=false`
- `package_verified=true`, `release_ready=false`; no artifact uploaded.
- Prior R11 CI candidate `4f9049a6…4547` (run `49802100312`) and v19 Owner candidate `56688d9c…` (183,934,066 B) remain historical records; Owner signer `7780da26…bb92` unchanged.

## R14-C M1 storage / AVD

- Free after cleanup: `24512432 KiB` (~23.4 GiB), `/System/Volumes/Data` 89% used. 30 GiB operational target not met; not a delivery blocker.
- Cleaned in R14: `scripts/ci/__pycache__`, `mobile/android/.gradle`, `/tmp/rootfs.tar.xz`, `/tmp/neg-test`, temp test APKs/keystores, small `/tmp` remnants.
- Removed/kept: 6 historical master ZIPs are NOT on GitHub (checked all remote branches) → unique local copies, kept; AVD kept.
- AVD `b1_avd`: 6.165 GiB, not running (no qemu/emulator process). `userdata-qemu.img.qcow2` 6,441,795,584 B sha256 `4ace8b5cb07e294c…`, `userdata-qemu.img` 6,356,992 B sha256 `686e872867548b54…`; cache.img 67 MiB regenerable; configs tiny.
- `scripts/ci/avd_migrate.py`: `plan` (classify + hash), `copy` (requires no running emulator, copies, writes sha256 manifest, verifies byte-for-byte), `verify` (recompute compare). Source AVD is never deleted by the script.
- AVD removal/migration is **BLOCKED_OWNER_BACKUP**: requires an Owner-provided private destination + verified copy; no deletion done.

## FINAL_REGRESSION — 12 acceptance gates (R14 checkpoint)

| Gate | Status | Evidence |
|---|---|---|
| 1 Source | PASS | HEAD `4ae063b`, tree `7ad7cad`, PR #3 OPEN, remote read-back |
| 2 Go Build | PASS (CI) | `bridge-exact` job, Go 1.23.12, bridge `67cf4248…` lock_match=true |
| 3 CI Tests | PASS (CI) | `verify` + `go test -race` + `go vet` + `testReleaseUnitTest` in runs `49994711401`, `49984171374` |
| 4 Runtime Restore | PASS (CI) | 17 pinned assets restored, `verifyRuntimeAssets` 6/6 OK, `verifyPackagedApk` byte-for-byte |
| 5 APK Package | PASS (CI test signer) | `c15c5b0e…`, 183,936,850 B, v2, versionCode 19, `release_ready=false` |
| 6 Supply Chain | PARTIAL | 116/116 Alpine packages inventoried + historical APKBUILD; proot/talloc/androc donor correspondence UNRESOLVED; talloc license conflict UNRESOLVED |
| 7 Physical Runtime | NOT_EXECUTED | no authorized ARM64 device (`adb devices` empty) |
| 8 Live Provider | NOT_EXECUTED | no authorized free provider; no paid fallback |
| 9 Performance | HOLD | local checks only (WebUI syntax, selftest); no Go on M1 |
| 10 Visual | NOT_EXECUTED | requires device |
| 11 Independent Review | HOLD | Controller review pending |
| 12 Final Integration/Delivery | BLOCKED | BLOCKED_PRIVATE_TRANSFER (no Owner private channel), device, provider |

## Blockers (Owner/Controller)

1. BLOCKED_PRIVATE_TRANSFER — CI APK is ephemeral; no authorized private transfer channel to Owner-signing host. `delivery_sign.py` is ready for the Owner-hosted run.
2. BLOCKED_DEVICE — no authorized ARM64 physical device.
3. BLOCKED_PROVIDER — no authorized free provider for 3 real inferences.
4. BLOCKED_OWNER_BACKUP — AVD 6.165 GiB unique userdata migration needs Owner destination.
5. Supply-chain: proot/talloc/androc donor correspondence and talloc license conflict; full corresponding-source/Written Offer not fulfilled.
