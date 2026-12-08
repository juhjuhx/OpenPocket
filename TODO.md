# R33.9 Runtime Observability Production Closure — Task Board (2026-12-08)

Branch: fix/openpocket-r33-runtime-uat @ b4ab15c (committed, NOT yet pushed)
Base R33.8: ef4e88b — APK delivered to Owner (SHA256 08bd45e8…, versionCode 11)

## Completed (committed)
- [x] T01 SYNC_AND_FREEZE_BASELINE: branch from ef4e88b; R33.7/R33.8 APKs preserved; stash@{0} retained
- [x] T02 STORAGE_BASELINE_AND_PURGE: deleted 10 candidates (~2.78 GiB reclaimed); STORAGE_BASELINE.json + PURGE_MANIFEST.md + PURGE_EXECUTION.md
- [x] T03 R33.8 BASELINE_REPRODUCTION: APK hash/version/signature verified; raw path fix confirmed effective
- [x] T04 WORKSPACE_PATH_CONTRACT: canonicalDir only collapses /data/user/0/→/data/data; added RG338-04 edge case tests (commit a7e1394)
- [x] T05 SINGLE_HEALTH_SNAPSHOT: health.go SSOT + server.go /pocket/status consumes SSOT fields (commit 4123842)
- [x] T06 UI_HEALTH_AND_SUBMIT: web/app.js consumes SSOT; send gated on ready_for_submission; readinessReason shown (commit 4306349)
- [x] T07 MODEL_AND_PROVIDER_GATE: modelRefusalReason() classifies all refusal categories; 8 tests PASS (commit a2901a9)
- [x] T08 ACTUAL_REQUEST_EVENT_CHAIN: bounded event_chain.go with unified RequestID/TaskID/SessionID/TurnID/AttemptID; 3 tests PASS (commit ccb141f)
- [x] T09 NATIVE_LOG_CAPTURE: native_log.go bounded ring buffer, secret redaction, DrainReader; 3 tests PASS (commit 6a64ba4)
- [x] T10 DIAGNOSTICS_CENTER: settings page shows full diagnostics fields, ZIP export, copy summary (commit d66c5db)
- [x] T11 DIAGNOSTICS_EXPORT_SECURITY: MainActivity isDiagnosticsUrl() exact origin validation; stream close before success claim (commit b4ab15c)

## In Progress / Pending
- [ ] T12 REAL_SAF_EXPORT: SAF ZIP export end-to-end (Owner device action pending)
- [ ] T13 REAL_RUNTIME_E2E: WebView→OpenCode→fixture→assistant response (emulator host degradation; G07 BLOCKED)
- [ ] T14 EMULATOR_HOST_RECOVERY: emulator health check
- [ ] T15 ANDROID_INSETS_AND_MOBILE_UX: WindowInsets opt-out verification
- [ ] T16 FIVE_RESOURCE_CLASSES: resource leak checks + 30-min burn-in
- [ ] T17 FRESH_REGRESSION: go test/vet/build/node + DOM tests at final HEAD
- [ ] T18 CLEAN_FINAL_BUILD: versionCode>=12, clean tracked source
- [ ] T19 APK_FORENSICS: package/arm64/minSdk/targetSdk/debuggable/signer
- [ ] T20 CLEAN_INSTALL_AND_UPGRADE: clean install + v10/v11→v12 upgrade
- [ ] T21 THIRD_PARTY_RIGHTS: license provenance
- [ ] T22 FINAL_STORAGE_CLOSURE: df bytes before/after
- [ ] T23 ONE_SOURCE_OF_TRUTH_DELIVERY: all artifacts from final build
- [ ] T24 GITHUB_STRUCTURE_AND_PROGRESS: push + Issue #1 update + README
- [ ] T25 OWNER_DELIVERY_AND_STOP: present APK to Owner

## Stop Conditions
R33_9_ENGINEERING_CLOSURE=PASS, RUNTIME_E2E_FIXTURE_VERIFIED=YES,
DIAGNOSTICS_EXPORT_VERIFIED=YES, OWNER_TEST_CANDIDATE_READY

PHYSICAL_DEVICE_ACCEPTANCE_PENDING (vivo X200 Pro)
LIVE_PROVIDER_VERIFIED=NO, RELEASE_READY=NO
DO NOT START R34 (issue #2)
