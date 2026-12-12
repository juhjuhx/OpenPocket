# ACCEPTANCE_MATRIX.md — OpenPocket Lite R24–R28

Status: R24 draft. Acceptance criteria A–O per goal. Each item independently verifiable; no single PASS aggregation.

| ID | Criterion | Verification method | Status |
|----|-----------|---------------------|--------|
| A | Workbench UI renders (Loading / Empty / Success / Error states) | Open index.html in browser; confirm no console errors | NOT_RUN |
| B | Thin service routing forwards requests/responses without Agent loop | Inspect Go bridge handler code; no Agent loop symbols | DONE (design) |
| C | Upstream permission requirements presented & returned correctly | Code review of /pocket/* handlers + origin check | DONE (design) |
| D | Platform adaptation: Android Standalone + Connected entry modes | MainActivity.java read; APK frozen `1ceec623…59e5` | DONE (R09/R10) |
| E | User preference + necessary state persisted locally (JSON, no credentials) | Lite local-state path TBD under R31-13/R31-14 (JSON atomic store, no SQLite, no credentials in export) | SUPERSEDED (C1 removed); Lite TBD |
| F | No credentials logged or exposed (URL/localStorage/Intent/logcat/git) | Secret scan + code review | DONE (scan) |
| G | Go bridge loopback-only; no LAN/public exposure | Network bind check; CSP header | DONE (code) |
| H | Live mode requires explicit opt-in (POCKET_ENABLE_LIVE=yes + agent + repo root) | main.go gate; no cwd fallback | DONE (code) |
| I | Zero-cost budget enforced: MAX_TEST_COST_USD=0.00, MAX_OUTPUT_TOKENS=512 | Code review CONTRACT.md H3 + cost policy gate (R31-10); C1 config retired per R31-07; Lite zero-cost policy defined | DONE (design) |
| J | No auto-retry / unknown-as-success; unknownOutcome distinguishable | Code review Lite four-state UX (Loading/Empty/Success/Error/Cancelled/UnknownOutcome); no auto-resend (R31-10) | DONE (design) |
| K | iOS source-only; no Xcode/simulator build; no empty IPA | xcodebuild absent; INSTALL_XCODE=FALSE | DONE (env) |
| L | No second Agent Runtime / SQLite / new third-party packages | Code inventory | DONE (design) |
| M | UI first-party < 100 KiB compressed; no remote fonts/glass blur/large framework | Asset size check: web/assets total 34,600 bytes < 100 KiB (R30-15 verified) | DONE (R30-15) |
| N | Atomic local commit; no GitHub push/merge/Actions/force-push | git log; remote absence | DONE (policy) |
| O | dist/lite-r30/ SHA-bound delivery verified (ZIP CRC, bundle verify, shasum -c) | Verification commands run at HEAD 9d15957 (R30-38/R31-02); ZIP CRC OK, bundle verify OK, shasum -c OK | DONE (dist/lite-r30) |

**Gate:** RELEASE_READY=NO until live provider turn verified. Target: OPENPOCKET_LITE_REVIEW_PENDING / ANDROID_LITE_PREVIEW_READY (if APK builds) / IOS_NATIVE_BUILD_DEFERRED_BY_OWNER / SERVICE_LIVE_NOT_RUN.
