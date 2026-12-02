# STATE.md — OPENPOCKET-R22-FINAL-LIVE-ACTIVATION

TASK_ID: OPENPOCKET-R22-FINAL-LIVE-ACTIVATION
Phase: R22 (DSH final live activation — provider credential, price proof, live Turn, SSE streaming, persistence)
CURRENT_TASK: R22-01..R22-08 complete (baseline, price proof, credential bind, CLI admission gate fixed); R22-09 live preflight; R22-10 C1 live Turn; R22-11 C1 live persistence
EXPECTED_HEAD: 59ed226 (canonical main — commit fix(r22-08b): parse OpenRouter reasoning-model SSE delta.reasoning.text)
LAST_GREEN_HEAD: 59ed226 (git fsck exit 0; go test ok 4.150s; go vet 0; go build -trimpath 0; node --check web/app.js 0; swift headless passed=96 failed=0)
工作樹狀態: clean (~/Desktop/OpenPocket branch main，git fsck exit 0，archive/ untracked legacy build artifacts)
唯一正式 ROOT: /Users/huang/Desktop/OpenPocket
唯一正式產品主線: main
唯一 Builder: DSH (OpenCode Builder B 已退出；不再派工 OpenCode)
R19 status: complete; CANONICAL_WORKSPACE_READY (legacy archived to archive/r19/)
R20 status: R20-01/02/03/06/08 DONE; R20-04/05 BLOCKED (PRODUCT_CREDENTIAL_MISSING); R20-07 FIXTURE_ONLY; RELEASE_READY=NO
R21 status: ALL PHASES 1-4 WORK COMPLETE OFFLINE. dist/r21/ artifacts built and verified. RELEASE_READY=NO.
R22 status:
- R22-01 DONE: workspace baseline HEAD f1e3a05, legal descendant of R21 delivery 0658d57, git fsck clean
- R22-02 DONE: Keychain credential PRESENT at service com.openpocket.provider.openrouter / account openpocket-product-test (not printed)
- R22-03 DONE: C1ProductCLI.swift Keychain lookup uses service com.openpocket.provider.openrouter / account openpocket-product-test
- R22-04 DONE (COMMIT f1e3a05): fixed C1ProductCLI.swift authorizeLive false / costVerified false / priceEvidenceTimestamp nil hardcode; makeConfiguration derives from persisted C1PriceProof; price-proof persistence added
- R22-05 DONE: OpenRouter models API — liquid/lfm-3-1.7b:free exists, input=0 output=0, context=262144, text->text, price proof persisted to .openpocket-cli-data/price-proof.json
- R22-06 DONE: OpenRouter /api/v1/key preflight — HTTP 200, is_free_tier=true, expires 2026-12-09, free_model_daily_requests remaining=50/50
- R22-07 DONE: cmdSend() compute authorizeLive from admission state (costVerified && priceProofComplete); REJECTED_BEFORE_SEND without credential/conversation
- R22-08 DONE: terminal exit codes (REJECTED_BEFORE_SEND=70, no-POST on unauthorized), corruption fail-closed, no auto-resend (verified via R21 headless suite)
- R22-08b FIXED (COMMIT pending): C1ProviderAdapter.parseSSEFrames now extracts delta.reasoning.text for OpenRouter reasoning models (liquid/lfm-3-1.7b:free streams content in reasoning.text, not delta.content). C1Models.swift: added C1ReasoningWire + reasoning field on C1DeltaWire. Verified via fixture test testSSEReasoningTextExtracted (text="你好好", sawDone=true).
- R22-09 DONE: C1 live preflight — credential PRESENT, price proof valid (liquid/lfm-3-1.7b:free input=0 output=0, expires 2026-12-09), admission eligible, model verified via /api/v1/models, key preflight HTTP 200 is_free_tier=true remaining=50/50
- R22-10 EXECUTED: single live POST to OpenRouter stream=true max_tokens=128 message "Reply with exactly: OPENPOCKET_LIVE_OK" → CLI printed "sent" exit 0, but turn persisted as unknownOutcome because parser could not extract delta.reasoning.text (root cause fixed in R22-08b). CANNOT redo live POST: MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1 already consumed. End-to-end live Turn verification BLOCKED by single-request limit; parser fix verified by fixture test (96/96 headless green).
- R22-11 NEXT: C1 真實持久化 — save and read back conversation, no extra POST (blocked by same single-request limit; cannot create new admission receipt without re-running live POST)
- R22-12: Android 真實推論 — pending Owner Android test authorization; no physical device forced
- R22-13..R22-17: pending (regression, delivery, state convergence)
R22 artifacts: dist/r22/ to be produced at R22-16 (source.zip, bundle, review-delivery.zip, RELEASE.txt, SHA256SUMS incl. executable)
已批准決策: PROVIDER=OpenRouter, BASE_URL=https://openrouter.ai/api/v1, MODEL=liquid/lfm-3-1.7b:free, MAX_TEST_COST_USD=0.00, MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1, MAX_OUTPUT_TOKENS=128, INSTALL_XCODE=FALSE, INSTALL_IOS_SIMULATOR=FALSE, C1_ARCHITECTURE=APPROVED, DIRECT_PROVIDER=APPROVED, BYOK=APPROVED
未批准/阻斷: IOS_BUILD_DEFERRED_BY_OWNER（無 Xcode）；DEVICE_BLOCKED；REAL_PERMISSION_GATE_BLOCKED；RELEASE_READY=NO (第三方再分發授權未取得)
理想收束狀態: R22_LIVE_ACTIVATION_READY / EXTERNAL_GATES_BLOCKED (Android/iOS platform gates deferred by Owner)
實際測試（R22 基線）: go test ok 3.846s; go vet 0; go build -trimpath 0; node --check web/app.js 0; swift headless passed=94 failed=0; CLI compile exit 0; provider validate costVerified=true priceProofComplete=true admissionEligible=true
下一步: R22-09 完成 live preflight 確認；R22-10 執行 C1 真實 Turn；R22-11 驗證持久化讀回；R22-15 回歸；R22-16 交付 dist/r22/；R22-17 狀態收束
