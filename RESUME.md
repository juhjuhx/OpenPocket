# RESUME — OpenPocket R33.8 Physical-UAT Runtime Hotfix (ACTIVE)

2026-12-08 17:00 +08:00. Goal goal-fa4c9e88-6e24-4bc6-ba34-f68e4c7b951d ACTIVE (do not start R34). Branch `fix/openpocket-r33-runtime-uat` @ `919ad294` (pushed, in sync with origin/fix/openpocket-r33-runtime-uat). Base R33.7 frozen head 5f8ef8b; product fix commit 3467190; delivery commit 919ad29.

## DONE (verified)
- P0-01 recovery: isolated fix branch from controller 5f8ef8b; R33.7 APK/source/bundle/keystore, stash@{0}, R34 worktree (a820962) preserved.
- P0-02 root cause CONFIRMED: Go `filepath.EvalSymlinks` rewrote `/data/user/0/.../workspace` -> `/data/data/.../workspace` sent to OpenCode 2.4.2 `POST /api/session`; `POST /prompt` -> 404 `LocationNotFoundError` -> 502 state:unknown, no UI response. Controlled A/B proved /data/user/0 form -> 200 Admission, /data/data -> 404. Evidence `docs/evidence/r33.8/ROOT_CAUSE_LOCATION_404.md` + ANR/UI logs.
- P0-05 fix: Runtime.APILocation (operator path form) for session API; canonical Location for containment; canonicalDir normalizes /data/user/<N>/. RED/GREEN `uat_location_test.go` both PASS; full go test/vet/build + node --check clean. No zero-price gate relaxation, no second provider loop.
- P0-14 APK built: versionCode 11 r33.8-owner-candidate, SHA256 `490b24b0e0a8ba7f4577fe6dccebd3d1b1c6c142ec34bda627f7cf58240e7460`, signer `7780da26...bb92` (same as R33.7), fixed bridge `d77beb05...486` embedded, apksigner v2 PASS. In-place v10→v11 upgrade on emulator preserved firstInstallTime.
- P0-17 delivery: `dist/lite-r33.8/` full set (APK, desktop, source.zip at 919ad29, lite.bundle, SHA256SUMS 12/12 OK, BUILD_INPUTS, RUNTIME_PORT_MAP, DIAGNOSTICS_SCHEMA, RUNTIME_HEALTH_CONTRACT, REQUEST_TRACE_SAMPLE, R33_8_UAT_FIX_REPORT, R33_STORAGE_REPORT, SKILL_RECEIPT, RELEASE.txt, lite-review-delivery.zip SHA 920e4512...). APK + RELEASE + review ZIP presented to Owner via file cards.
- P0-18 GitHub: branch pushed; Issue #1 comment `7511669439` posted and read back (juhjuhx, 2026-12-08T08:59:59Z). No main/force/Actions.

## OPEN (continue in next round)
- P0-04 real layered health contract: docs written (RUNTIME_HEALTH_CONTRACT.md) but `/pocket/status` still only `live:rt!=nil`; implement observed fields + negative tests.
- P0-06 send chain observability: error stages already return 502 with state:unknown; UI still shows only notice text; needs explicit stage/code rendering.
- P0-08/09/10 diagnostics center + structured logs + SAF ZIP export: schema only, NOT implemented/shipped. Must not claim shipped.
- P1-11 WindowInsets status-bar overlap: not touched.
- P0-07 real OpenCode fixture E2E via WebView: not completed (emulator degraded). PHYSICAL_DEVICE_ACCEPTANCE_PENDING.
- P0-13 fresh regression: already PASS for current slice; re-run after each further slice.
- P0-16 storage: initial 15GiB → final 14GiB; isolated gradle-home-r338 added; no global cleanup.

## ENVIRONMENT NOTES
- Emulator-5554 becomes degraded after hot-swap experiment: system_server repeated ANR, host load ~30, app 90s runtime-health window exceeded. Reboot did not fully recover. Do NOT claim vivo/physical pass.
- Compression service repeatedly FAILED (budget exhausted) — do not retry unchanged.
- Go: `.toolchain/go/bin/go`; Java `/opt/homebrew/opt/openjdk@17`; Gradle 8.9 needs `GRADLE_USER_HOME=.toolchain/gradle-home-r338 --no-watch-fs` (global daemon VFS hang).
- R34 (issue #2) untouched; START_R34=FALSE. LIVE_PROVIDER_VERIFIED=NO; MAX_LIVE_INFERENCE_REQUESTS=0; RELEASE_READY=NO.
