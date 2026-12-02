# R29_PRODUCT_REQUIREMENTS_MATRIX.md — OpenPocket Lite R29 Reconciliation

Status: R29 draft. Reconciles Owner requirements (goal OPENPOCKET-R29-CANONICAL-GITHUB-STORAGE-AND-REVIEW-CLOSURE) against current implementation. Each row independently verifiable; no single PASS aggregation. README claims are NOT treated as implementation evidence.

Source state: HEAD 7fda949 on branch feat/openpocket-lite-r24 (canonical root ~/Desktop/OpenPocket, single worktree, fsck clean). R23 historical anchor b9d8a6e preserved via tag recovery/r23-base-b9d8a6e.

| REQ | Owner Requirement | Current Implementation | Source Path | Function / Symbol | Evidence | Acceptance Criteria | Status | Gap | Next Action |
|-----|-------------------|------------------------|-------------|-------------------|----------|---------------------|--------|-----|-------------|
| REQ-01 | Unified assistant workspace | Web UI workbench shell (index.html/app.js/style.css) + Go bridge embedded server | web/*, main.go, server.go | /pocket/* handlers; embedded file server | Code exists; not re-verified in R29 | Loading/Empty/Success/Error render; no console errors | NOT_RUN | UI runtime not re-checked after R24 docs | R29-23 UI/UX acceptance |
| REQ-02 | OpenCode on main product path | Go bridge → OpenCode Core on loopback 127.0.0.1:4096 | main.go, server.go, runtime.go | resolveRepoRoot; Runtime struct; newHandler | Code exists | Loopback-only; no cwd fallback; explicit POCKET_ENABLE_LIVE opt-in | PARTIAL | Not re-tested with live OpenCode in R29 | R29-20 build verification |
| REQ-03 | Thin service routing, no Agent loop | Go bridge as thin adapter; no Agent loop symbols | server.go, router.go | newHandler; mux routes /pocket/* | Code reviewed | No second Agent engine/Runtime | DONE (design) | Needs code audit | R29-21 architecture audit |
| REQ-04 | Free-first & cost transparency | No hardcoded provider/model; MAX_TEST_COST_USD=0.00 | docs/engineering/CONTRACT.md Lite section; docs/security/RUNTIME_LOCK.json | admissionEligible | Code | No paid fallback; no auto-retry | PARTIAL | R23 OpenRouter liquid model references superseded | R29-28 requirements traceability |
| REQ-05 | Android on-device capability | Frozen R09 APK `1ceec623…59e5`; OpenPocketRuntime + Go bridge local auth | mobile/android/ | OpenPocketRuntime; MainActivity | R09/R10 emulator verified | APK SHA matches; emulator-5554 boots | PARTIAL | No new Android build in R29 yet | R29-20/R29-22 |
| REQ-06 | iOS thin frontend + legal service interface | iOS C1 source retained (source-only, no Xcode) | mobile/ios/*.swift | C1Client, C1Persistence, etc. | Headless swiftc 103/103 (stale R23 count) | No empty IPA; IOS_BUILD_DEFERRED | PARTIAL | Stale headless count; not re-verified | R29-20 Swift |
| REQ-07 | Conversation & task | JSON per-conversation store; Turn state machine | mobile/ios/C1Persistence.swift, C1Client.swift | save(); send(); cancel() | Headless tests (R23) | Record-first + index-second; unknownOutcome not resent | PARTIAL | Admission ledger retired in Lite | R29-21 |
| REQ-08 | Documents & attachments | Not implemented in Lite scope | — | — | — | — | OUT_OF_SCOPE | Lite is thin router; attachments deferred | Document as out of scope |
| REQ-09 | Native permission & secure storage | Android POCKET_LOCAL_AUTH=required; Keychain (iOS source) | mobile/android/AndroidManifest.xml; C1Keychain.swift | Basic realm OpenPocket local | R09/R10 verified | Credential never in URL/log/git | PARTIAL | Android provider settings UI not added | R29-11 if in scope |
| REQ-10 | Lightweight UI & performance | Material Design 1.0; vanilla HTML/CSS/JS; <100 KiB | web/ | app.js; style.css | Design only | Asset size not measured in R29 | NOT_RUN | Size measurement pending | R29-23 |
| REQ-11 | Single engineering workspace | ~/Desktop/OpenPocket; single worktree; no parallel builders | .git | — | git worktree list | One canonical ROOT | DONE | — | Maintain |
| REQ-12 | Reproducible build | Go stdlib; go build -trimpath; swiftc CLI | main.go; mobile/ios/scripts/build-cli.sh | go build; swiftc | R23 regression green | Fresh build passes; artifacts SHA-bound | PARTIAL | R24–R28 delivery not yet produced | R29-20/R29-30 |
| REQ-13 | Recoverable delivery + GitHub sync | Bundle + ZIP deliveries (r19–r23); no remote yet | dist/* | git bundle create | Bundle verify OK | Remote import to juhjuhx/OpenPocket | IN_PROGRESS | R29-24/25 pending | R29-24/25 |
| REQ-14 | Upstream authorization & third-party governance | Frozen R09 APK; OpenCode 2.4.2 pinned | docs/security/RUNTIME_LOCK.json | — | SHA verified | No unauthorized redistribution | DONE | — | Maintain |

Gap summary:
- REQ-08 (documents/attachments): OUT_OF_SCOPE for Lite thin router.
- REQ-04/05/06/10: PARTIAL — design/code exists but not re-verified under R29 constraints (Lite direction replaces R23 OpenRouter model assumptions).
- REQ-13: IN_PROGRESS — GitHub remote import not yet executed.

R29 Phase 3–5 will address gaps via architecture audit (R29-21), build verification (R29-20), GitHub import (R29-24/25), and delivery (R29-30).
