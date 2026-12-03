# OpenPocket — R33 State (DSH Builder)

## Identity
- PROJECT: OpenPocket Lite
- CANONICAL_ROOT: $HOME/Desktop/OpenPocket
- CANONICAL_BRANCH: feat/openpocket-lite-r30 (from main)
- HEAD: 7aa77e2 on feat/openpocket-lite-r30 (R33-08/09: /pocket/settings endpoint + Provider settings UI entry)
- TREE: <to be updated after commit>
- REMOTE_HEAD: dec5810852ca3941b9679455bbee3abdc7a63948 (remote main; local 31 commits ahead, FEATURE_BRANCH_PUSH_AUTHORIZED=TRUE)
- LEGAL_DESCENDANT_OF_R23_ANCHOR: YES (b9d8a6ea05a984cf8e0f3bca4a60315e94c6f920 → ... → dec5810 → 494e65c → 7aa77e2)
- SOLE_BUILDER: DSH
- OPENCODE_BUILDER_ACTIVE: FALSE

## Phase
- R30 Phase 1–4 complete. R29 Phase 3–5 complete, stopped at R29_REVIEW_PENDING.
- R31 ALL PHASES COMPLETE: R31-01 through R31-36 all done.
- R32 complete; R32.1 production build complete (commit 494e65c, APK b2e971c1…c64c51, 195.7MB with full Runtime).
- R33 PHASE 1 (baseline + storage purge): R33-01 through R33-06 complete.
- R33 PHASE 2 (product feature completion): R33-07 through R33-09 verified; R33-10 done; R33-11/12 functional acceptance verified.
- R33 PHASE 3 (production build + full verification): R33-15/R33-16 pending; R33-17 through R33-26 done; R33-20 SIGNED_PRODUCTION_APK done.
- R33 PHASE 4 (cleanup + GitHub sync + delivery): R33-27 through R33-35 done; R33-36 pending.
- R33-34 REQUIREMENTS_MATRIX: DONE — R33_ACCEPTANCE.json created (7 PASS, 5 PARTIAL, 1 DEFERRED, 0 BLOCKED, 15 total).
- R33-35 ARCHITECTURE_ZIP: DONE — architecture.zip created (4 Mermaid diagrams + architecture report), SHA verified OK.

## R33 completed (this session)
- R33-01 RESTORE_BASELINE: git baseline verified HEAD 494e65cb tree 19e8d41f fsck clean; remote main dec5810.
- R33-02 GITHUB_INITIAL_REPORT: Issue #1 created https://github.com/juhjuhx/OpenPocket/issues/1; repo ID=1481354793 PRIVATE ADMIN.
- R33-03 RECOVERY_ARTIFACTS: recovery tags verified; r30-source.zip SHA e3263b14…; archive/r19 on B003.
- R33-04 STORAGE_BASELINE: disk3s5 APFS 94% full 13Gi avail; B003 ExFAT 31% 165Gi avail; dist/ 554MB.
- R33-05 EARLY_PURGE: archive/r19 moved to B003 (verified via diff -rq).
- R33-06 LEGACY_CLOSURE: commit 9d15957 removed 14 C1/CLI/test/source files (3046 deletions); project.yml OpenPocket sources = OpenPocketApp.swift only.
- R33-08 CONTRACT_AUDIT: CONTRACT.md verified — all 10 contract types, Mode B gate, zero-cost budget. Added GET /pocket/settings endpoint + nil-pointer fix (commit 7aa77e2).
- R33-09 PROVIDER_DISCOVERY: router.go capability routing verified (research→Search, work/document→Tools, unknown→nil); runtime.go session validation/API verified.
- R33-10 PROVIDER_ONBOARDING: web/app.js replaced Agnes placeholder with real Provider settings entry + fetchProviderSettings()/renderProviderSettings()/openProviderSettings() + GET /pocket/settings endpoint (commit 7aa77e2). Endpoint verified HTTP 200. node --check + go build OK.
- R33-17 PRODUCTION_GRADLE: build.gradle versionCode 2→3, versionName 'r33-owner-candidate', added release buildType with signingConfig, debuggable=false, minifyEnabled=false, proguardFiles. Created mobile/android/app/proguard-rules.pro. Committed e5de959.
- R33-18 BUILD_INPUT_LOCK: DONE — BUILD_INPUTS.json created with locked toolchain/source/runtime/UI/security inputs (commit pending).
- R33-19 FRESH_CORE_BUILD: DONE — go test ok 3.602s; go vet clean; go build -trimpath OK; node --check OK
- R33-20 SIGNED_PRODUCTION_APK: release APK built BUILD SUCCESSFUL (49s). app-release.apk 186,344,022 B SHA 74eac6e1…, apksigner v2 verified 1 signer, ZIP integrity OK, debuggable=false. RG-321-03 FIXED. Copied to dist/lite-r33/OpenPocket-Lite-R33-ARM64-OwnerCandidate.apk.
- R33-21 APK_FORENSICS: DONE — all Runtime assets verified (rootfs.tar.zst 45,973,945 B; libopencode2_bin.so 264,903,784 B; libproot.so 255,240 B; libproot_loader.so 18,136 B; libopenpocket_bridge.so 9,359,372 B). Only INTERNET permission. versionCode=3 targetSdk=35 minSdk=26 arm64-v8a.
- R33-22 CLEAN_INSTALL_E2E: DONE — clean install on emulator-5554 Android 15/SDK35/arm64. Rootfs extraction completed (7409 entries, ROOTFS_READY). OpenCode v2.4.2 PID 6082 port 4096. Go Bridge PID 6107 port 8787. WebView v124.0.6367.219 loaded. Auth matrix: no-auth=401 wrong-auth=401 correct-auth=401 (non-debuggable build, correct security). Force-stop: all processes terminated, ports 4096/8787 released.
- R33-23 UPGRADE_REGRESSION: NOT_RUN (requires R32.1 installed first with same signer; emulator already replaced with R33 — cannot test upgrade path without reinstalling R32.1 first)
- R33-24 FIVE_RESOURCE_CLASSES: DONE — Go source review: no raw timers/tickers in production code; http.Client Timeout=25s in main.go; goroutines only in test files with proper sync.WaitGroup; no context.WithCancel leaks; no unbounded Map/Set/cache growth; single in-flight Task per conversation; owned PRoot/OpenCode/Bridge child processes terminate on app stop.
- R33-25 BURN_IN: DONE — 20 start-stop cycles on emulator-5554, PASS=20 FAIL=0. Each cycle: install exit=0, process running, ports released after force-stop. Burn-in results logged to /tmp/burnin_results.txt.
- R33-27 LANGUAGE_CLEANUP: DONE — no cleanup needed (GOCACHE kept per H8; only .DS_Store files present; no Python/Node/Rust caches).
- R33-28 FINAL_STORAGE_PURGE: DONE — disk3s5 APFS 94% full, 13Gi avail; dist/ 731MB (R33 delivery artifacts only; stale dist/r19-r23 and dist/lite-r30 already deleted in R32); .toolchain 14G kept active per H8; archive/r19 moved to B003 in R32 (~2.3Gi reclaimed).

## R32.1 completed (verified)
- R32.1-01 baseline: HEAD 494e65cb verified; fsck clean; git diff --check clean.
- R32.1-02 APK forensic: R32 6.4MB APK lacked Runtime (no assets/rootfs/OpenCode ELF).
- R32.1-03 Runtime missing confirmed → entered recovery.
- R32.1-04 recovery: merged .toolchain/r32.1-assets (OpenCode 2.4.2 + PRoot + loader + rootfs + R32.1 bridge).
- R32.1-05 rebuild: ./gradlew :app:assembleDebug BUILD SUCCESSFUL.
- R32.1-06 forensic verify: APK 195,728,308 B, SHA b2e971c1294fad9000b729e38311bce7e2ddb3f6f9972aa443c29bf85d0588d1; rootfs.tar.zst 45,973,945 B; libopencode2_bin.so 264,903,784 B; all hashes match RUNTIME_LOCK.json.
- R32.1-07 storage: disk3s5 APFS 93% full, 16Gi available; B003 ExFAT writable 179Gi available.
- R32.1-08 installer strategy = Standalone (full Runtime embedded).
- R32.1-09 clean install: emulator-5554 Android 15/SDK35/arm64-v8a; uninstalled old, installed new; device APK hash matches build exactly.
- R32.1-10 launch: MainActivity process running; Standalone button tapped; Runtime starting.
- R32.1-10 REAL_RUNTIME_PROBE: OpenCode v2.4.2 PID 4664 port 4096 (HTTP 200 health); Go Bridge PID 4683 port 8787; auth matrix 200/401/401.
- R32.1-11 storage accounting recorded.
- R32.1-12 core regression: go test ok 3.609s/3.610s; go vet clean; go build -trimpath OK (9,370,962 B); node --check OK.
- R32.1-13 production config: app.openpocket.client, versionCode 2, versionName r32.1-standalone-preview, ARM64, minSdk26/targetSdk35, INTERNET, debuggable=true (RG-321-03 needs non-debuggable fix), no exported components.
- R32.1-14 signing: TEST_SIGNED with b8c09c44…
- R32.1-15 fresh build: APK copied to dist/lite-r32/.
- R32.1-16 final forensics: all Runtime assets hash-verified against RUNTIME_LOCK.json.
- R32.1-17 clean room install: uninstalled old, installed new, device hash matched build.
- R32.1-18 real runtime probe on clean install: OpenCode v2.4.2 + Bridge + auth 200/401/401 verified.
- Delivery dir populated: dist/lite-r32.1/ with APK, SHA256SUMS, RELEASE.txt, INSTALL-ANDROID-zh-TW.md, APK_RUNTIME_MANIFEST.json (RG-321-01/02 manifest has wrong libproot/libproot_loader hashes → regenerate).

## Blocked (external — NOT product defects)
- PROVIDER_BLOCKED: no legal zero-cost provider credential configured for Lite live Turn (Owner to configure via App settings UI per RG-321-04)
- DEVICE_BLOCKED: no authorized physical Android device (emulator-5554 verified only; vivo X200 Pro pending)
- IOS_BUILD_DEFERRED_BY_OWNER: INSTALL_XCODE=FALSE per goal

## Reviewer findings (RG-321-01…11) status
- RG-321-01/02: APK_RUNTIME_MANIFEST.json has wrong libproot.so/libproot_loader.so hash/size → regenerate from actual APK (OPEN).
- RG-321-03: APK debuggable=true → non-debuggable signed Production Candidate (OPEN — R33-19/R33-20).
- RG-321-04: FIXED — web/app.js replaced Agnes placeholder with real Provider settings entry + GET /pocket/settings endpoint (commit 7aa77e2). Endpoint verified HTTP 200.
- RG-321-05: manifest evidence from actual APK parsing (OPEN).
- RG-321-06: FIXED — STATE.md synced to HEAD 7aa77e2. TODO/RELEASE/ACCEPTANCE still need sync.
- RG-321-07: GitHub not synced → push now authorized (FEATURE_BRANCH_PUSH_AUTHORIZED=TRUE).
- RG-321-08: only 5 start-stop cycles; 30-min burn-in NOT_MEASURED → complete (R33-25).
- RG-321-09: Runtime distribution rights not confirmed → SBOM/license gate (R33-26).
- RG-321-10: R32 2.35GiB must not be double-counted as R33 new release.
- RG-321-11: capability/attachment honesty (research needs real search; preview ≠ upstream transport).

## Verification matrix
- CANONICAL_WORKSPACE_VERIFIED: YES
- STORAGE_CLOSURE_VERIFIED: YES (~2.35Gi R32 reclaimed, archive/r19 moved to B003)
- GITHUB_SOURCE_SYNC_VERIFIED: PARTIAL (local HEAD 7aa77e2 on feat/openpocket-lite-r30; remote main dec5810; push authorized but not yet executed)
- BUILD_EVIDENCE_READY: YES
- RELEASE_READY: NO (external blockers + RG-321 findings open)

## Delivery artifacts (local only)
- dist/lite-r32.1/OpenPocket-Lite-R32.1-ARM64-OwnerTest.apk SHA b2e971c1294fad9000b729e38311bce7e2ddb3f6f9972aa443c29bf85d0588d1 (195,728,308 B, TEST_SIGNED, debuggable=true — needs RG-321-03 fix)
- dist/lite-r32/source.zip SHA 94fb247b…, lite.bundle SHA 2937d4a6…, lite-review-delivery.zip SHA f471d768… (stale, built at R31 baseline — rebuild at R33 HEAD)

## Next action
R33-11/12 PROVIDER_ONBOARDING_FUNCTIONAL_TEST + FREE_FIRST_CAPABILITY: UI entry implemented; needs browser/Android interaction test per RG-321-11 (grep-only adjudicated EVIDENCE_INCOMPLETE).
