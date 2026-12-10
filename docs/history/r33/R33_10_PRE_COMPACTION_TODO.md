# R33.10 — active integration closure queue

Controller reconciliation, 2026-12-10. No R33.10 implementation observed remotely. [Resume](RESUME.md) and [RG339 review](docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md) control; prior Builder checkmarks below are historical only.

- [ ] I01 reconcile actual DSH goal/worktree/ref; preserve unpushed work, no downgrade
- [ ] I02 actual storage baseline, safe early purge, preserve rollback/evidence
- [ ] I03 RED reproduce current readiness/settings and cold-start failures
- [ ] I04–I07 shared health schema, actual UI state and production model policy
- [ ] I08–I12 production event/native log wiring, bounded redacted diagnostics and SAF
- [ ] I13–I16 raw API path/containment, fresh emulator recovery, real pinned OpenCode local fixture and Insets
- [ ] I17–I18 five resource classes, 30-min burn-in/20 cycles, fresh regression and production reachability
- [ ] I19–I22 clean final build v13+ if product changed, APK forensics, upgrade, rights
- [ ] I23–I26 final purge, complete artifact ZIP, GitHub readback and actual APK delivery

Physical device and external live inference separate; no main/R34 changes. Do not mark these passed without fresh evidence. Builder expands grouped entries into atomic Do/Run/Verify slices.

---

## Historical R33.9 Builder task board (preserved)

# R33.9 Runtime Observability Production Closure — Task Board (2026-12-08)

Branch: fix/openpocket-r33-runtime-uat @ 4b91d22 (committed, NOT yet pushed)
Base R33.8: ef4e88b — APK delivered to Owner (SHA256 08bd45e8…, versionCode 11)
R33.9 APK: versionCode 12, SHA256 701b69d66c053689bcd754aa8e3c7162852da6e9fce1c5bfd35c8687ec772f50, 183,900,034 bytes

## Completed (committed)
- [x] T01 SYNC_AND_FREEZE_BASELINE: branch from ef4e88b; R33.7/R33.8 APKs preserved; stash@{0} retained
- [x] T02 STORAGE_BASELINE_AND_PURGE: deleted 10 candidates (~2.78 GiB reclaimed)
- [x] T03 R33.8 BASELINE_REPRODUCTION: APK hash/version/signature verified
- [x] T04 WORKSPACE_PATH_CONTRACT: canonicalDir fix; RG338-04 edge case tests
- [x] T05 SINGLE_HEALTH_SNAPSHOT: health.go SSOT
- [x] T06 UI_HEALTH_AND_SUBMIT: web/app.js consume SSOT
- [x] T07 MODEL_AND_PROVIDER_GATE: modelRefusalReason() 8 tests PASS
- [x] T08 ACTUAL_REQUEST_EVENT_CHAIN: event_chain.go 3 tests PASS
- [x] T09 NATIVE_LOG_CAPTURE: native_log.go 3 tests PASS
- [x] T10 DIAGNOSTICS_CENTER: settings page diagnostics fields
- [x] T11 DIAGNOSTICS_EXPORT_SECURITY: MainActivity isDiagnosticsUrl()
- [x] T17 FRESH_REGRESSION: go test/vet/build/node all PASS
- [x] T18 CLEAN_FINAL_BUILD: versionCode 12, Gradle assembleRelease BUILD SUCCESSFUL

## In Progress
- [~] T19 APK_FORENSICS: verify package, arm64, minSdk, targetSdk, debuggable, signer

## Pending
- [ ] T20 CLEAN_INSTALL_AND_UPGRADE: clean install + v10/v11→v12 upgrade
- [ ] T12 REAL_SAF_EXPORT: SAF ZIP export (Owner device pending)
- [ ] T13 REAL_RUNTIME_E2E: WebView→OpenCode→fixture→assistant (G07 BLOCKED)
- [ ] T14 EMULATOR_HOST_RECOVERY: emulator health check
- [ ] T15 ANDROID_INSETS_AND_MOBILE_UX: WindowInsets verification
- [ ] T16 FIVE_RESOURCE_CLASSES: resource leak + burn-in
- [ ] T21 THIRD_PARTY_RIGHTS: license provenance
- [ ] T22 FINAL_STORAGE_CLOSURE: df bytes before/after
- [ ] T23 ONE_SOURCE_OF_TRUTH_DELIVERY: all artifacts from final build
- [ ] T24 GITHUB_STRUCTURE_AND_PROGRESS: push + Issue #1 + README
- [ ] T25 OWNER_DELIVERY_AND_STOP: present APK to Owner

## Stop Conditions
R33_9_ENGINEERING_CLOSURE=PASS, RUNTIME_E2E_FIXTURE_VERIFIED=YES,
DIAGNOSTICS_EXPORT_VERIFIED=YES, OWNER_TEST_CANDIDATE_READY

PHYSICAL_DEVICE_ACCEPTANCE_PENDING (vivo X200 Pro)
LIVE_PROVIDER_VERIFIED=NO, RELEASE_READY=NO
DO NOT START R34 (issue #2)