# R33.8 Physical-UAT Runtime Hotfix — Task Board (FINAL, 2026-12-08)

- [x] P0-01 recovery: isolated branch fix/openpocket-r33-runtime-uat from 5f8ef8b; R33.7 artifacts/keystore/stash/R34 preserved
- [x] P0-02 reproduce + root cause: 502/404 LocationNotFoundError; controlled A/B proved path-form failure — docs/evidence/r33.8/ROOT_CAUSE_LOCATION_404.md
- [x] P0-03 processes/ports ownership observed (PRoot/OpenCode 4096 / bridge 8787, loopback only)
- [x] P0-04 observed layered health in /pocket/status (RED/GREEN status_health_test.go), commit 3d0cecb
- [x] P0-05 APILocation fix + canonicalDir Android alias (RED/GREEN uat_location_test.go), commit 3467190
- [x] P0-06 APK versionCode 11 rebuilt at ef4e88b, signer verified, embedded bridge hash matched, delivered to Owner via present, branch pushed, Issue #1 readback
- [x] P0-08/09/10 diagnostics backend + /pocket/diagnostics + Android SAF ZIP export + settings action (3c83933, ef4e88b); real redacted bundle emulator-diagnostics.zip verified; on-device SAF export pending Owner action
- [ ] P1-11 WindowInsets fix built (styles.xml windowOptOutEdgeToEdgeEnforcement); device verification pending
- [ ] P0-07 WebView→real OpenCode fixture E2E — emulator host degradation; API-level Admission verified; full UI turn pending
