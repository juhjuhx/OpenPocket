# OpenPocket Lite — R33.8 RESUME.md (FINAL CHECKPOINT)

Generated: 2026-12-08 18:00 +08:00
Branch: fix/openpocket-r33-runtime-uat @ ef4e88b (pushed to origin)
ROOT: /Users/huang/Desktop/OpenPocket

## Where we are
Owner physical-UAT P0 root-caused and fixed. APK versionCode 11 r33.8-owner-candidate delivered to Owner via present tool.
APK SHA256: 08bd45e82d440df8c2a4e0d46d13c9ea6e7caabe04b9b59b6d31709d528c46cb
Signer cert SHA-256: 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92 (same as R33.7 -> in-place upgrade, no uninstall)

## Root cause (CONFIRMED)
Go filepath.EvalSymlinks rewrote /data/user/0/.../workspace -> /data/data/.../workspace sent to OpenCode 2.4.2 session API. POST /api/session/{id}/prompt -> 404 LocationNotFoundError -> 502 state:unknown -> no UI response. Fix: Runtime.APILocation carries operator path form to session API; canonical Location for containment/journal; canonicalDir() normalizes Android aliases. Evidence: docs/evidence/r33.8/ROOT_CAUSE_LOCATION_404.md.

## Slices landed (commits)
- 3467190 root cause location fix
- 3d0cecb observed layered health in /pocket/status (RED/GREEN status_health_test.go)
- 86ae6b7 P1-11 edge-to-edge opt-out (WindowInsets)
- 3c83933 + ef4e88b redacted diagnostics bundle + /pocket/diagnostics + Android SAF ZIP export + settings action

## Regression (fresh at ef4e88b — all PASS)
go test -count=1 ./... -> ok 3.533s  go vet -> clean  go build -trimpath -> BUILD_OK  node --check web/app.js -> NODE_OK

## Gates (honest)
G01 PASS G02 PASS G03 PASS G04 PASS G06 PASS G14 PASS G15 PASS G16 PASS G18 PASS G19 PASS G20 PASS (APK presented).
NOT device-verified by DSH: G07 full WebView->fixture E2E (emulator host degradation); G10/G11 on-device SAF ZIP export (code+test+real bundle verified; Owner-side SAF action pending); G12 device verification pending.

## Stop conditions status
PHYSICAL_DEVICE_ACCEPTANCE_PENDING (vivo X200 Pro, Owner to install/verify).
LIVE_PROVIDER_VERIFIED=NO. MAX_LIVE_INFERENCE_REQUESTS=0. MAX_TEST_COST_USD=0.
RELEASE_READY=NO. R34 untouched (issue #2).

## Open work (Owner-side)
- Owner installs R33.8 APK on vivo X200 Pro (in-place upgrade over R33.7, same signer)
- Owner verifies SAF diagnostics ZIP export on device
- Owner confirms full send/turn chain on physical device

## GitHub Issue #1
Comments 7511669439 / 7512017542 / 7512443910 / 7513265102 posted and read back. Final APK hash 08bd45e8… locked in comment 7513265102.

## Delivery artifacts (dist/lite-r33.8/, gitignored, on disk only)
APK, source.zip, lite.bundle, openpocket-desktop-darwin-arm64, SHA256SUMS (regenerated at ef4e88b), lite-review-delivery.zip (SHA ad591aeb…74332), emulator-diagnostics.zip, plus acceptance/health contract/guide docs.

## Next action if resuming
Read STATE.md + TODO.md; if Owner reports physical-device acceptance, update Issue #1 and mark goal complete.
