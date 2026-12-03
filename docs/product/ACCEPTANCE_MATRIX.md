# ACCEPTANCE_MATRIX.md — OpenPocket Lite R24–R28

Status: R24 draft. Acceptance criteria A–O per goal. Each item independently verifiable; no single PASS aggregation.

| ID | Criterion | Verification method | Status |
|----|-----------|---------------------|--------|
| A | Workbench UI renders (Loading / Empty / Success / Error states) | Open index.html in browser; confirm no console errors | NOT_RUN |
| B | Thin service routing forwards requests/responses without Agent loop | Inspect Go bridge handler code; no Agent loop symbols | DONE (design) |
| C | Upstream permission requirements presented & returned correctly | Code review of /pocket/* handlers + origin check | DONE (design) |
| D | Platform adaptation: Android Standalone + Connected entry modes | MainActivity.java read; APK frozen `1ceec623…59e5` | DONE (R09/R10) |
| E | User preference + necessary state persisted locally (JSON, no credentials) | C1Persistence retired per R31-07 (commit 9d15957); Lite local-state path TBD — not C1 | SUPERSEDED |
| F | No credentials logged or exposed (URL/localStorage/Intent/logcat/git) | Secret scan + code review | DONE (scan) |
| G | Go bridge loopback-only; no LAN/public exposure | Network bind check; CSP header | DONE (code) |
| H | Live mode requires explicit opt-in (POCKET_ENABLE_LIVE=yes + agent + repo root) | main.go gate; no cwd fallback | DONE (code) |
| I | Zero-cost budget enforced: MAX_TEST_COST_USD=0.00, MAX_OUTPUT_TOKENS=512 | C1ProviderConfiguration retired per R31-07; Lite zero-cost budget policy TBD | SUPERSEDED |
| J | No auto-retry / unknown-as-success; unknownOutcome distinguishable | C1Client retired per R31-07; Lite four-state UX TBD | SUPERSEDED |
| K | iOS source-only; no Xcode/simulator build; no empty IPA | xcodebuild absent; INSTALL_XCODE=FALSE | DONE (env) |
| L | No second Agent Runtime / SQLite / new third-party packages | Code inventory | DONE (design) |
| M | UI first-party < 100 KiB compressed; no remote fonts/glass blur/large framework | Asset size check | NOT_RUN |
| N | Atomic local commit; no GitHub push/merge/Actions/force-push | git log; remote absence | DONE (policy) |
| O | dist/lite-r28/ SHA-bound delivery verified (ZIP CRC, bundle verify, shasum -c) | Verification commands | NOT_RUN |

**Gate:** RELEASE_READY=NO until live provider turn verified. Target: OPENPOCKET_LITE_REVIEW_PENDING / ANDROID_LITE_PREVIEW_READY (if APK builds) / IOS_NATIVE_BUILD_DEFERRED_BY_OWNER / SERVICE_LIVE_NOT_RUN.
