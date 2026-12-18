# R34 Progress State

## R16 Final Product Convergence (this session)
- Base `2d3f02715ab203d606b9e0c62bab5008aa82ac6d`; R160 commit on top; PR #3 OPEN.
- R160 `scripts/ci/delivery_sign.py`:
  - destination validation before signing: rejects existing `--out-apk`/`--receipt` including dangling symlinks (`os.path.lexists`), canonical collisions with input APK / keystore / runtime lock / each other, and requires a trusted private output directory (real dir, owned by current user, not group/world writable).
  - `--expected-source-sha` + `--ci-run-id` required; verified via GitHub Actions API (run head_sha == source sha, status completed, conclusion success, workflow name contains "Android package"); receipt binds source_sha, ci_run_id, ci_run_url, lock_sha256, expected_input_sha256.
  - signs into a private 0700 staging dir inside output dir (`apksigner --in --out`), stages the receipt before publish, publishes both with atomic no-clobber `os.link` (fails closed when hard links unsupported), rolls back only the just-linked APK on partial publication (inode-checked), never deletes preexisting files.
  - tests with disposable test key (`CN=OpenPocket Test Key`, cert `4d90246f…e24f`): T1 positive exit 0 (receipt fields bound, input/keystore/lock unchanged); T2 wrong signer exit 1 no output; T3 receipt==input exit 1; T4 receipt==out exit 1; T5 receipt==keystore exit 1; T6 existing receipt exit 1 preserved; T7 dangling symlink receipt exit 1 preserved; T8 concurrent out creation exit 1 (raced content preserved, no receipt); T9 concurrent receipt creation exit 1 (out removed, raced receipt preserved); T10 world-writable dir exit 1; T11 wrong source sha exit 1 (API verified); T12 missing output dir exit 1. Direct no-clobber helper test: existing dest → fail, preserved; success path links and unlinks staged.
  - test fixture: frozen v19 APK bridge (6,684,824 B) vs lock pin (6,684,807 B) → positive test used a temporary lock fixture (sha `08b6b462…`); committed script pins real lock `ed53cb06…`.
- R161 private delivery: no authorized private Linux host/channel → BLOCKED_PRIVATE_TRANSFER (scripts ready).
- R162 supply chain: proot 5.1.107.98 (Termux commit 9aedff9c28af, archive sha 9de61bdd…, GPL-2.0) and talloc 2.5.0 (Termux commit bddd9721910e, archive sha 912afa23…, upstream LGPL-3.0) pinned; androc NOTICE licenses recorded; corresponding source/written offer NOT fulfilled; `THIRD_PARTY_REDISTRIBUTION_BLOCKED=true`.
- AVD/storage: out of product critical path; AVD userdata untouched; v19 APK `56688d9c…`, v18 rollback `8ab722b3…`, Owner cert `7780da26…bb92`, 6 untracked master ZIPs preserved.
- Gates: `LIVE_PROVIDER_VERIFIED=NO`, `PHYSICAL_DEVICE_VERIFIED=NO`, `RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`, `OWNER_UAT_PENDING`.

## R15 CONVERGE (previous session)
- Base `8c2d3634ae19bfab07c0e2a2ef601e732a80b12b`; R150 `b0cc882` → `3b63949aca4739caae110dc1c3bee358de0fc06d` (HEAD), tree `471185c4920b38c0141439b3ea67268b12fb97e4`, PR #3 OPEN.
- R150 `scripts/ci/delivery_sign.py` (final, commit `3b63949`):
  - keystore password read from env `OPENPOCKET_KS_PASS` (or getpass), passed to apksigner only as `env:OPENPOCKET_KS_PASS`; never in argv/logs; failure output redacts the secret.
  - `--expected-input-sha256` required; input identity checked (package `app.openpocket.client`, versionCode required, minSdk 26, targetSdk 35, arm64-v8a, INTERNET-only, single signer); all 17 payload entries verified against the pinned runtime-assets lock.
  - signs to a temp file via `apksigner --in --out` (input never modified); verifies signer fingerprint, payload entries unchanged (non-META-INF byte-identical), zipalign executable present and successful (`-c -v -P 16 4`); atomic rename to a NEW `--out-apk` (never overwrites input or existing output).
  - tests with disposable test key (`CN=OpenPocket Test Key`, cert `6f576837…8eed`): T1 positive exit 0 (input unchanged, output signed, receipt written); T2 wrong input sha exit 1; T3 wrong signer exit 1; T4 wrong versionCode exit 1; T5 wrong password (sentinel) exit 1, sentinel absent from output; T6 existing output exit 1; T7 missing zipalign exit 1 no output; T8 out==input exit 1. Owner key never touched.
- R152 `scripts/ci/avd_migrate.py` (commit `4b9196a`):
  - fail-closed on emulator running (adb devices + `pgrep -fl qemu-system`), empty/nonexistent source, path overlap (dest inside src / src inside dest), symlinks in source, non-empty destination; full recursive file collection (incl. hidden); bidirectional sha256 verify (missing/extra/changed).
  - tested: plan on b1_avd (`running:false`, 6.166 GiB, unique-userdata = userdata-qemu.img.qcow2 6,441,795,584 B sha `4ace8b5c…` + userdata-qemu.img 6,356,992 B sha `686e8728…`), copy+verify 29 files ok, overlap/empty/symlink fail-closed; source AVD unchanged (sha unchanged).
  - AVD userdata NOT deleted (unique data; requires verified private backup + Owner authorization).
- R154: CI run `50006744273` on `4b9196a` SUCCESS (`package` + `alpine-inventory`); CI-built APK on `4b9196a`: SHA256 `a18f45b972c25d71dc53ed546378f409487770a9ba11e20f5b731c00b52ea300`, 183,936,850 B, bridge `67cf4248…` 6,684,807 B, CI test signer `a2175e1c…`, package_verified=true, release_ready=false. Local regressions: py_compile all 5 CI scripts OK, alpine selftest 6 checks ok, YAML OK, node --check web/app.js OK, git diff --check OK.
- R153 supply chain: proot/talloc upstream revision and donor binary correspondence still UNRESOLVED (Termux build.sh v5.1.107.105 / talloc v2.5.0 are candidates only); talloc license conflict (Termux GPL-3.0 vs upstream LGPL-3.0-or-later) unresolved; 12 androc native lib licenses unresolved; Alpine 116/116 inventory done (3.20.9, aports 3.20-stable, historical APKBUILD evidence).
- R151 private delivery channel: no authorized private Linux host/channel → BLOCKED_PRIVATE_TRANSFER (scripts ready).
- Gates: `LIVE_PROVIDER_VERIFIED=NO`, `PHYSICAL_DEVICE_VERIFIED=NO`, `RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`, `OWNER_UAT_PENDING`.

## R14 Owner Candidate Delivery (previous session)
- R14-A: `scripts/ci/alpine_inventory.py` fixed — lowercase `o`/`c` apk db fields, `C:`-prefixed record parsing (old parser produced 232 for 116), 116-count guard, unique identity guard, historical APKBUILD fetch (GitHub mirror `alpinelinux/aports` at package aports commit, then `3.20-stable` branch fallback, never master), selftest (6 checks), full JSON persistence.
- R14-A CI: run `49984171374` on `a55bc12` — `package` success, `alpine-inventory` success; 116/116 packages, 116/116 APKBUILD fetched; Alpine 3.20.9, aports `3.20-stable`; `docs/security/ALPINE_ROOTFS_PACKAGES.json` updated (116 packages, name/version/arch/license/origin/commit + apkbuild evidence).
- `scripts/ci/delivery_sign.py` committed (`ac48c0a`, remote read-back; CI run `49974809771` SUCCESS) — Owner Candidate private delivery signing/verification contract (verify identity → apksigner sign with Owner keystore → re-verify Owner fingerprint `7780da26…bb92` → zipalign 16 → receipt). Never uploads APK/keystore/password.
- R14-B: M1 free ~24.45 GiB → ~24.5 GiB after removing `scripts/ci/__pycache__`, `mobile/android/.gradle`, `/tmp/rootfs.tar.xz` (48 MB) and small `/tmp` remnants; 6 historical ZIPs verified NOT on GitHub (unique local copies) → kept; AVD 6.2 GB untouched (requires private backup + restore verification before removal); B003 quarantined.
- R14-B: `delivery_sign.py` zipalign check `-c -P 16 4` and `extractNativeLibs(0x…)=true` resource-id regex (CI run `49996378274` on `21ab694`: package + alpine-inventory SUCCESS). CI APK `d5b11690eb8ca6bca603d1aec06005568eca8396d6fbc7d662a0af4aca3adbb0` (183,936,850 B), versionCode 19, bridge `67cf4248…` 6,684,807 B, CI test signer `30f32a68ea996ff1d4cdfca9ea2ce3482f67faa36ca4cdaf82458ef119be6938`, `release_ready=false`, no artifact uploaded. Local test-key validation: positive exit 0 / negative wrong fingerprint exit 1.
- R14-C: AVD `b1_avd` 6.165 GiB not running; userdata sha256 `4ace8b5cb07e294c…`; `scripts/ci/avd_migrate.py` plan/copy/verify (never deletes source); M1 free ~23.4 GiB; 6 master ZIPs unique (kept).
- R14-D FINAL_REGRESSION 12 gates: Source/Go Build/CI Tests/Runtime Restore/APK Package PASS; Supply Chain PARTIAL; Physical Runtime/Live Provider/Visual NOT_EXECUTED; Performance/Review HOLD; Final Delivery BLOCKED_PRIVATE_TRANSFER.
- R14-C: `scripts/ci/avd_migrate.py` (plan/copy/verify, never deletes source); AVD 6.165 GiB not running, userdata sha256 `4ace8b5cb07e294c…`; AVD removal BLOCKED_OWNER_BACKUP. M1 free ~23.4 GiB; 6 master ZIPs unique (kept).
- R14-D: `docs/evidence/r34/R14_DELIVERY.md` — FINAL_REGRESSION 12 gates: Source/Go Build/CI Tests/Runtime Restore/APK Package PASS (CI); Supply Chain PARTIAL; Physical Runtime/Live Provider/Visual NOT_EXECUTED; Performance/Review HOLD; Final Delivery BLOCKED_PRIVATE_TRANSFER.
- Gates: `LIVE_PROVIDER_VERIFIED=NO`, `PHYSICAL_DEVICE_VERIFIED=NO`, `RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`; 30 GiB is an operational target, not a delivery blocker.

## R11 GitHub-native Android packaging (R11-A/R11-B)
- Source HEAD `21ab694c0e6f4c06ee368733a80c12a2618d1aa7` (branch `fix/openpocket-r33-runtime-uat`, PR #3)
- R11 packaging source `72c6135974033faa0b3b80047352f5b025265c3f` (CI run `49802100312`, CI-built APK `4f9049a6…4547`)
- C130: full product-branch push trigger (no paths filter) on android-package.yml
- C131: SBOM corrected — proot/talloc upstream revision UNRESOLVED, talloc license conflict UNRESOLVED, bridge source tied to packaging CI source f527ea6
- C132: Alpine 116-package tracing pending CI-side rootfs analysis
- Workflow `.github/workflows/android-package.yml` (GitHub-hosted `ubuntu-latest`, workflow_dispatch + full push trigger, contents: read)
- R11-A packaging run `49802100312` — SUCCESS (Go 1.23.12, JDK 17.0.21.1, build-tools 35.0.0)
- CI-built APK (ephemeral CI test signer, not uploaded, not release-ready):
  - SHA256 `4f9049a6031fb2ffe0593835655ad6d521efc1932bfc5fd7619a05ddbb864547`
  - 183,936,850 B · versionCode 19 · versionName `r34-owner-candidate-v19`
  - package `app.openpocket.client` · minSdk 26 · targetSdk 35 · `arm64-v8a` · 17 native entries
  - permissions: `android.permission.INTERNET` · `extractNativeLibs=true`
  - embedded bridge `67cf4248095039c2c80813cb481eb7659dfe15694699b7760c9dd61c47e64c24` (6,684,807 B)
  - signer `CN=OpenPocket CI Test, OU=CI, O=OpenPocket, L=CI, ST=CI, C=TW`,
    cert SHA256 `048e8f568fbba5adb37055c827cb3990f2ce1b48d0c0f94c199d82324c35051e`, v2 scheme,
    scope `ci-test-ephemeral`, `owner_upgrade_signer=false`
  - receipt `package_verified=true`, `release_ready=false`; owner signer `7780da26…bb92` unchanged
- `verifyRuntimeAssets`: 6 pinned assets OK · `verifyPackagedApk`: 1 APK matches pinned payload
- `testReleaseUnitTest` PASS
- R11-B: all 17 runtime assets restored from pinned public sources in CI, verified byte-for-byte
  against `runtime-assets.lock.json` (lock SHA256 `ed53cb06…`); provenance recorded in
  `docs/security/RUNTIME_LOCK.json` (`cloud_restore_sources`)
  - androc git tag v0.7.5 (commit `bd01929841ab00068bbcaba769bb496381a28f29`): 12 native libs
  - Maven AARs: zstd-jni 1.5.6-8, termlib 0.3.14, graphics-path 1.0.1 (3 libs)
  - opencode-linux-arm64-musl v2.4.2 archive (libopencode2_bin.so cross-check)
  - androc-market runtime-rootfs-1 → `xz -dc | zstd -19 -T0` (zstd 1.5.7 pinned) → rootfs.tar.zst
  - androc-0.7.5-oc.apk release withdrawn upstream (404); restored from pinned git tree instead
- Negative controls (fail-closed, each run SUCCESS because the gate refused):
  - `49802609606` missing-asset → verifyRuntimeAssets exit 1
  - `49802622871` corrupt-asset → exit 1
  - `49802638846` wrong-bridge → exit 1
- R11-C storage (bounded, no cross-volume scan, no symlink follow):
  - `/System/Volumes/Data` free 23,351,568 KB (~22.3 GiB) → 26,172,472 KB (~24.96 GiB)
  - removed regenerable: `~/Library/Caches/go-build` 720 MB, `~/go` 997 MB,
    `~/.gradle/{caches,wrapper,daemon}` 866 MB
  - kept: AVD `/Users/huang/opocket-avd` 6.46 GB (only working emulator copy; owner decision),
    `dist` 643 MB, `.toolchain` 464 MB, v18/v19, signer, historical master ZIPs
  - 30 GiB target not met without Owner decision on the AVD
- Gates: SOURCE_IMPLEMENTED PASS · BUILD_VERIFIED PASS (CI) · TEST_VERIFIED PASS (CI) ·
  PACKAGE_VERIFIED PASS (CI test signer only) · RUNTIME/INTEGRATION/PERFORMANCE/VISUAL HOLD ·
  REVIEW_PASSED HOLD · MERGED HOLD · HANDOFF_READY HOLD
- `LIVE_PROVIDER_VERIFIED=NO`, `PHYSICAL_DEVICE_VERIFIED=NO`, `RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`

## R8 current source (C80/C81)
- PR #3 fix/openpocket-r33-runtime-uat · reviewed input 23671c1b3d589d09f850df578b21cb0ba2c72eae
- Source HEAD `3316d3a0a5325217206f7f2e6444d6062be022cc` (pushed; remote read-back equal)
- CI run 49745129130 on 3316d3a — SUCCESS (`verify` + `bridge-exact`, Go 1.23.12)
- CI bridge (built by `bridge-exact` from this HEAD, temporary, deleted):
  `67cf4248095039c2c80813cb481eb7659dfe15694699b7760c9dd61c47e64c24` (linux/arm64)
- Earlier R8 run 49573579994 (#71) bridge: `fd71ccf1…` (historical, not current)
- C80 applied: strict agent registry gate, session agent binding before registry
  lookup, hard routing-identity persist failure; tests
  `TestR7AgentBoundary` (5/5), `TestR7AgentBoundarySameModelReuse`
  (in-memory, after-restart), `TestR7AgentBoundaryJournalWriteFailure`
  (routing-identity-not-persisted, journal-unavailable), `TestR34AgentWire` (6/6)
- C81 state only. C82 read-only APK/disk check done. C83 PR/run check done.
- C74 package identity: source HEAD, CI bridge, APK embedded bridge and signer
  are distinct and must not be conflated (see below).
- Live, physical, provenance and public distribution remain HOLD.
- Historical v19 bytes below do not establish coverage of this revision.

## Historical delivery record
- REPO juhjuhx/OpenPocket, branch `fix/openpocket-r33-runtime-uat`
- PREVIOUS BASE `4e31fe9b522831f0ed56951489446fba8ee28efa`
- R34 HEAD `978edd8a13d6f12e8ee7f94734bf404cd33c7c5c` (pushed; remote read-back equal)
- CI: run 49248432970 on 978edd8 — SUCCESS

## v19 artifact (historical, unchanged bytes)
- `dist/lite-r34-v19/OpenPocket-R34-ARM64-v19.apk`
- SHA256 `56688d9c6a95e10fe19f0327f8cf4a40ba7a581fe0337ba0b65a47bc188fea1b`
- 183,934,066 B · versionCode 19 · `r34-owner-candidate-v19`
- signer `7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92`
  (DN `CN=OpenPocket Debug, OU=OpenPocket, O=OpenPocket, L=Taipei, ST=Taiwan, C=TW`),
  APK Signature Scheme v2, 1 signer, RSA 2048
- APK embedded bridge: `676c9abc2577497f436e960aa17e2d2942d863a3f5d6e46663646405044f189a`
  (present exactly once among 15 direct ELF entries; built from the 978edd8a-era source)
- `verifyPackagedApk` PASS; `SHA256SUMS` and `OWNER-UAT.md` in the same directory
- Identity distinction: source HEAD `3316d3a` ≠ CI bridge `67cf4248…` ≠ APK
  embedded bridge `676c9abc…`; APK predates C80/C81 source and was not rebuilt

## What shipped
- R34-01 Controller frontend patch (4 files, blob hashes verified)
- R34-05 router schema: optional `type`, tools/input/output capabilities, no
  `search`, one shared classifier — `TestR34WireEligibility` 26/26
- R34-06 stop/recovery: requestID-bound stop, terminal preservation,
  stop_requested retention, single-generation watcher with 45 s/120 s budgets
  — `TestR34StopContract` 5/5
- R34-03 native device login: start/status/complete/cancel + catalog refresh
  — lifecycle and implicit-start tests pass
- R34-07 registry projection: location-scoped reads, envelope/identity
  validation, per-registry status, hidden-agent filter, no path/content leak
  — `TestR34RegistryProjection` 15/15, settings integration pass
- R34-08 Material DOM: 11/11 viewports, no overflow, 0 page errors, 0 POSTs
- R34-09 diagnostics: provider/model/agent/admission + terminal outcome
- R34-10 build: v19 built, signed, verified, installed on emulator-5554
- R34-11 device evidence in `docs/evidence/r34/v19-e2e/`

## Device facts (evidence-backed)
- catalog 84 models / 11 eligible, ready=true
- registries available: 6 agents (incl. `pocket-chat`, `pocket-work`), 3 skills,
  5 websearch providers
- a real turn was admitted to `opencode/tidepool-alpha-free` and reached a
  terminal `failed` outcome instead of hanging
- the failure is `provider.transport ECONNREFUSED`: no reachable/authorized
  provider on this emulator

## Not verified
- Live provider inference (`LIVE_PROVIDER_VERIFIED=NO`)
- Physical device install
- Public distribution (`RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`)

## Rules still in force
No main merge, no force push, no v18 Release/tag/signer change, no paid
fallback, no unauthorized external inference, single writer.

## Round4 R2 follow-up (this session)
- S-RECONCILE receipt: `docs/evidence/r34/ROUND4_R2_RECONCILE.md`
- R34-ROUTE explicit canonical model selection + durable fingerprint (10/10 + HTTP contract)
- R34-RESEARCH typed refusal WEB_SEARCH_UNAVAILABLE + intent/agent contract (2 tests)
- R34-EVIDENCE sanitized public agents.json, raw private retained, binary identity observed
- R34-LIVE root cause: stale F05 fixture config pointing at dead 127.0.0.1:4691; no authorized provider
- Final bridge rebuilt from source 676c9abc…, lock resynced
- Device E2E was on prior v19 bytes; not re-run on final
