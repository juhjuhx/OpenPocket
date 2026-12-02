# STATE.md — OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE

TASK_ID: OPENPOCKET-R21-DSH-PRODUCT-ACTIVATION-AND-CLOSURE
Phase: R21 (DSH product activation and closure — CLI activation path, admission integrity, persistence, headless live turn preparation)
CURRENT_TASK: R21-01 complete; R21-02 in progress (R21 state onboarding); next R21-04 formal CLI RED test
EXPECTED_HEAD: 16284a94be7ffe71315c4a9cbf0c48bb4e4adab1 (canonical main, R20 delivery state)
LAST_GREEN_HEAD: 16284a94be7ffe71315c4a9cbf0c48bb4e4adab1 (git fsck exit 0, regression green)
工作樹狀態: clean (~/Desktop/OpenPocket branch main，git fsck exit 0，archive/ untracked legacy build artifacts)
唯一正式 ROOT: /Users/huang/Desktop/OpenPocket
唯一正式產品主線: main
唯一 Builder: DSH (OpenCode Builder B 已退出；不再派工 OpenCode)
R19 status: B01-B03 / C01-C04 / D01-D09 complete; CANONICAL_WORKSPACE_READY (legacy archived to archive/r19/)
R20 status: R20-01/02/03/06/08 DONE; R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING); R20-07 FIXTURE_ONLY; RELEASE_READY=NO
R20 artifacts: dist/r20/ (source.zip c050057a…, bundle c49a29c1…, review-delivery.zip e001e83c…, RELEASE.txt ae371380…, SHA256SUMS fail=0)
R21 status: baseline onboarding in progress; R21-04 RED test pending (CLI authorizeLive false / price proof missing / no conversation selected structural defects); R21-19/20 BLOCKED externally pending legal zero-cost provider credential; PRODUCT_CREDENTIAL_MISSING is NOT an excuse to skip offline product activation logic
R21 artifacts: none yet (dist/r21/ to be produced at R21-25)
已批准決策: C1_ARCHITECTURE=APPROVED, DIRECT_PROVIDER=APPROVED, BYOK=APPROVED, LOCAL_CONVERSATIONS=APPROVED, REAL_INFERENCE_VALIDATION=APPROVED, INSTALL_XCODE=FALSE, INSTALL_IOS_SIMULATOR=FALSE, MAX_TEST_COST_USD=0.00, MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1, MAX_OUTPUT_TOKENS=128
未批准/阻斷: PRODUCT_CREDENTIAL_MISSING（Owner 未提供合法零費用提供者憑證；不以此阻斷離線工程）；IOS_BUILD_DEFERRED_BY_OWNER（無 Xcode）；DEVICE_BLOCKED；REAL_PERMISSION_GATE_BLOCKED；PROVIDER_BLOCKED；RELEASE_READY=NO
實際測試（R20 基線，R21 需重跑）: go test ok 3.520s; go vet 0; go build -trimpath 0; node --check web/app.js 0; swift headless passed=65 failed=0
下一步: R21-04 建立真實 P0 RED 測試（讀 C1ProductCLI/C1Client/C1Models/C1Persistence/C1ProviderAdapter），隨後 R21-05 契約、R21-06 Profile/Price Proof、R21-07 憑證 Keychain 接入、R21-08 共用 Client 正式路徑、R21-09 受損 receipt fail-closed、R21-10 跨程序 admission、R21-11 硬限制、R21-12 終態與 exit code、R21-13 取消所有權、R21-14 持久化 reconciliation；R21-15 產品測試 A–O；R21-16 macOS executable；R21-17 Android 路徑盤點；R21-18 Provider 預檢；R21-19/20 live turn（受 PRODUCT_CREDENTIAL_MISSING 阻斷，不掩蓋）；R21-21 資源巡檢；R21-22 殘留治理；R21-23 最終回歸；R21-24 狀態目錄；R21-25 SHA-bound 交付
