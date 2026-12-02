# STATE.md — OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE

TASK_ID: OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE
Phase: R21 (DSH product activation and closure — CLI activation path, admission integrity, persistence, headless live turn preparation)
CURRENT_TASK: R21-01..R21-23 complete; R21-24 state sync in progress; R21-25 delivery next
EXPECTED_HEAD: 4c50073 (canonical main — last commit chore(r21-16) build-cli.sh)
LAST_GREEN_HEAD: 4c50073 (git fsck exit 0; go test/vet/build ok; node ok; swift headless passed=94 failed=0)
工作樹狀態: clean (~/Desktop/OpenPocket branch main，git fsck exit 0，archive/ untracked legacy build artifacts)
唯一正式 ROOT: /Users/huang/Desktop/OpenPocket
唯一正式產品主線: main
唯一 Builder: DSH (OpenCode Builder B 已退出；不再派工 OpenCode)
R19 status: B01-B03 / C01-C04 / D01-D09 complete; CANONICAL_WORKSPACE_READY (legacy archived to archive/r19/)
R20 status: R20-01/02/03/06/08 DONE; R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING); R20-07 FIXTURE_ONLY; RELEASE_READY=NO
R20 artifacts: dist/r20/ (source.zip c050057a…, bundle c49a29c1…, review-delivery.zip e001e83c…, RELEASE.txt ae371380…, SHA256SUMS fail=0)
R21 status: ALL PHASES 1-4 WORK COMPLETE OFFLINE. R21-01/02/03 baseline+state done; R21-04..R21-11 done (COMMITS d6b7d06, 09b3480, 5791e07, 7e906dd, 07a5b08, a098a77, 9f5bf53); R21-12..R21-14 done (terminal exit codes, cancellation ownership, persistence reconciliation); R21-15 tests A–O done (94 headless assertions, RED→GREEN); R21-16 done (mobile/ios/scripts/build-cli.sh → dist/r21/bin/openpocket-cli Mach-O arm64, --help exit 0); R21-17 done (Android product path documented, no code change needed, R09 APK frozen); R21-18 done (OpenRouter `:free` zero-cost models exist; NO credential → PRODUCT_CREDENTIAL_MISSING); R21-19/20 BLOCKED externally pending legal zero-cost provider credential; R21-21 done (resource audit baseline); R21-22 pending (residue governance); R21-23 done (final regression green); R21-24 in progress (this file); R21-25 next (SHA-bound delivery)
R21 artifacts: dist/r21/bin/openpocket-cli (built, not yet committed); dist/r21/ ZIP/bundle/review to be produced at R21-25
已批准決策: C1_ARCHITECTURE=APPROVED, DIRECT_PROVIDER=APPROVED, BYOK=APPROVED, LOCAL_CONVERSATIONS=APPROVED, REAL_INFERENCE_VALIDATION=APPROVED, INSTALL_XCODE=FALSE, INSTALL_IOS_SIMULATOR=FALSE, MAX_TEST_COST_USD=0.00, MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1, MAX_OUTPUT_TOKENS=128
未批准/阻斷: PRODUCT_CREDENTIAL_MISSING（Owner 未提供合法零費用提供者憑證；不以此阻斷離線工程）；IOS_BUILD_DEFERRED_BY_OWNER（無 Xcode）；DEVICE_BLOCKED；REAL_PERMISSION_GATE_BLOCKED；PROVIDER_BLOCKED；RELEASE_READY=NO
理想收束狀態（無合法 Provider 時）: R21_PRODUCT_ACTIVATION_READY / EXTERNAL_PROVIDER_GATE_BLOCKED
實際測試（R21 基線）: go test ok 3.613s; go vet 0; go build -trimpath 0; node --check web/app.js 0; swift headless passed=94 failed=0
下一步: R21-24 完成 STATE/TODO/RESUME/HANDOFF_STATE 同步；R21-25 產出 dist/r21/ source.zip / bundle / review-delivery.zip / RELEASE.txt / SHA256SUMS，驗證 ZIP CRC / bundle verify / shasum -c；停於 R21_REVIEW_PENDING，不開 R22。
