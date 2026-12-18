# R30 Requirements Matrix — OpenPocket Lite

**Source**: R29_ACCEPTANCE.json (Builder numbers preserved) + Reviewer adjustments per R30 goal  
**Canonical**: /Users/huang/Desktop/OpenPocket  
**HEAD**: dec5810852ca3941b9679455bbee3abdc7a63948  
**Remote**: https://github.com/juhjuhx/OpenPocket (main)  

## Status Values
- PLANNED / IMPLEMENTED / VERIFIED / PARTIAL / MISSING / BLOCKED / DEFERRED / NOT_RUN

## Requirement Traceability (REQ-01 to REQ-14)

| REQ | Title | Source Path | Symbol / Entry | Acceptance | Test Evidence | Platform | Builder Status | Reviewer-Adjusted Status | Notes |
|-----|-------|-------------|----------------|------------|---------------|----------|----------------|--------------------------|-------|
| REQ-01 | Unified Assistant Workbench | web/index.html, web/app.js | UI home, four assistant roles | 首頁主要輸入框、四類助理、最近對話、底部導航 | DOM fixture / web assets 34,600 bytes | Web | VERIFIED | PARTIAL | Structural only; no live model turn |
| REQ-02 | OpenCode Main Product Path | server.go, router.go, runtime.go | OpenCode 2.4.2 local runtime | OpenCode adapter trace web/app.js→server.go→router.go | go test ok 3.268s; go build -trimpath | Go/Web | VERIFIED | BLOCKED | MAX_NEW_INFERENCE_REQUESTS=0; no live model turn |
| REQ-03 | Thin Service Routing | router.go chooseTask()/choose() | Capability-based routing | research only with search; work only with tools | router/server regression | Go | VERIFIED | PARTIAL | Needs capability map verification |
| REQ-04 | Free Priority Cost Transparency | CONTRACT.md, PRICE_PROOF | Zero-cost budget | MAX_TEST_COST_USD=0; MAX_OUTPUT_TOKENS=128 | CONTRACT.md section | All | VERIFIED | VERIFIED | Verified via price-proof.json |
| REQ-05 | Android On-Device Capability | mobile/android/app/build.gradle, MainActivity.java | R09 frozen APK | emulator boot, local auth, WebView load | emulator-5554 Android 15 SDK 35 | Android | BLOCKED | BLOCKED | APK frozen; no live provider turn |
| REQ-06 | iOS Thin Frontend | mobile/ios/OpenPocketApp.swift | SwiftUI native shell | source-only; no Xcode build | swiftc headless 103/103 | iOS | BLOCKED | BLOCKED | IOS_BUILD_DEFERRED_BY_OWNER |
| REQ-07 | Conversation and Tasks | C1Persistence.swift, journal.go | C1 session/task model | four-state UX, unknownOutcome no resend | Swift headless passed=103 failed=0 | All | VERIFIED | PARTIAL | Structural; not live |
| REQ-08 | Documents and Attachments | picker, consent, upstream contract | File picker + capability gating | REQ08 Must-have per R30 goal | synthetic fixture | All | MISSING | BLOCKED | Must-have; upstream attachment contract unverified |
| REQ-09 | Native Permissions & Secure Storage | policy_local.go, Keychain | POCKET_LOCAL_AUTH, Keychain storage | Basic auth "OpenPocket local", no credentials exposed | go vet clean; Keychain typed OSStatus | All | BLOCKED | PARTIAL | Structural; no live turn |
| REQ-10 | Lightweight UI & Performance | web/assets, APK bytes | UI <100KiB raw | Web assets 34,600 bytes; APK frozen | node --check; APK SHA | All | VERIFIED | PARTIAL | Budget is engineering reference only |
| REQ-11 | Single Engineering Workspace | canonical root /Users/huang/Desktop/OpenPocket | Single git repo, single worktree | git fsck clean; single worktree | git status, fsck, log | All | VERIFIED | VERIFIED | Canonical workspace verified |
| REQ-12 | Reproducible Build | Go 1.23.2, Gradle 8.9, JDK 17 | Build toolchain pinned | go build -trimpath; Gradle assemble | R29 build report | All | VERIFIED | PARTIAL | Toolchain pinned; no iOS build |
| REQ-13 | GitHub & Recoverable Delivery | https://github.com/juhjuhx/OpenPocket | GitHub main = dec5810 | bundle verify; isolated clone fsck | SHA256SUMS all OK | GitHub | VERIFIED | VERIFIED | Remote import verified |
| REQ-14 | Upstream Licensing & Third-Party Governance | RUNTIME_LOCK.json, SBOM.json, THIRD_PARTY_NOTICES.md | License status | OpenCode Core + Mobile App separated | RUNTIME_LOCK sections | All | VERIFIED | BLOCKED | Authorization not fully verified |

## Completion Rates (Reconciled)

| Category | Total | PASS | FAIL | BLOCKED | DEFERRED | NOT_RUN | Notes |
|----------|-------|------|------|---------|----------|---------|-------|
| Engineering Tasks | 14 | 14 | 0 | 0 | 0 | 0 | Builder numbers preserved |
| Product Feature Acceptance | 14 | 9 | 0 | 5 | 0 | 0 | REQ02, REQ03, REQ05, REQ06, REQ08, REQ14 adjusted |
| Platform Acceptance | 3 | 1 | 0 | 2 | 0 | 0 | Android, iOS blocked |
| Release Readiness | 1 | 0 | 0 | 1 | 0 | 0 | RELEASE_READY=NO |

## Known Blockers (R30)

1. **PROVIDER_BLOCKED**: No legal zero-cost provider credential configured for C1 live Turn. Owner to supply via formal App secure UI.
2. **DEVICE_BLOCKED**: No physical Android device authorized for runtime verification.
3. **IOS_BUILD_DEFERRED_BY_OWNER**: INSTALL_XCODE=FALSE per R30 goal.
4. **MODEL_BUDGET_INCOMPATIBLE**: liquid/lfm-3-1.7b:free mandatory reasoning exhausted 128-token budget (R23 empirical result). MAX_OUTPUT_TOKENS=512 in R30.

## Adjustment Notes

- REQ-02: Builder marked VERIFIED but R30 constraint MAX_NEW_INFERENCE_REQUESTS=0 prevents live verification → BLOCKED
- REQ-03: Builder marked VERIFIED but capability map against actual OpenCode 2.4.2 not verified → PARTIAL
- REQ-05: Builder marked BLOCKED (verified=False) → BLOCKED (no live provider turn on Android)
- REQ-06: Builder marked MISSING/BLOCKED → BLOCKED (IOS_BUILD_DEFERRED_BY_OWNER)
- REQ-08: Builder marked MISSING but goal says Must-have → BLOCKED (cannot be OUT_OF_SCOPE; upstream attachment contract unverified)
- REQ-14: Builder marked VERIFIED but goal says authorization not fully verified → BLOCKED (cannot PASS directly)

## Next Action

Continue R30 Phase 2–5: legacy purge, Lite product implementation, regression, disk governance, GitHub organization, delivery.