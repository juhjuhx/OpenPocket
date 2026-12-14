# R34 Progress State

## Baseline
- REPO juhjuhx/OpenPocket, branch `fix/openpocket-r33-runtime-uat`
- REMOTE_BASE `d11452a816423b6136c5eacaf6ffc43ac83f3faa` (unchanged, not yet committed)
- Workspace `/Users/huang/Desktop/OpenPocket` (session cwd; B003 clone is older at ef32e2c)

## Completed with evidence
- R34-01 Controller frontend patch applied (83+/60-, 4 files, blob hashes verified)
- R34-05 router schema: `Model.Type *string` (nil=chat), Capabilities{Tools,Input,Output}, Search removed, single `modelRefusalReason` + `eligible`, `pick`/`chooseTask` with userRequested + websearchAvailable
  - `TestR34WireEligibility` 26/26 PASS
  - full `go test ./...` PASS (was 38 failures → 0)
  - three historical failures fixed: `TestBridgeReportsInterruptConfirmedNotStopped` (truncated JSON fixture), `TestR03DistinctPermissionReplyMustNotPersistTerminalEarly`, `TestR03PermissionListFailureAfterReplyReportsUncertainty` (missing capabilities in r03 fixture)
- R34-06 stop/recovery: terminal preservation in reconcileAndPersist, requestID-bound stop with 409/reuse, stop_requested preserved in reconcileTimeline, app.js single watcher with generation identity, 45s hint / 120s cap, cancelPoll on navigation/lifecycle
  - `TestR34StopContract` 5/5 PASS
- R34-03 OAuth: connect/status/complete/cancel endpoints, catalog+integration refresh after completion, provider UI with start/complete/cancel and polling
  - `TestR34OAuthLifecycle` PASS, `TestR34OAuthRejectsImplicitStart` PASS
- R34-07 registry: location-scoped reads, envelope validation, identity/duplicate rejection, per-registry status, hidden agent filtering, skill path/content never projected
  - `TestR34RegistryProjection` 15/15 PASS, `TestR34RegistrySettingsIntegration` PASS
  - Tools page renders real registry with separate available/empty/rejected/unknown states

## Gates (all green at last run)
go build ./... · go vet ./... · go test ./... (12.2s) · go test -race ./... (14.1s) · node --check web/app.js · git diff --check

## Remaining queue
- R34-08 Material 1 real Android DPI/font/IME phone+tablet verification
- R34-09 diagnostics completeness (model/agent/provider/admission/terminal), redaction
- R34-10 v19 ARM64 APK build + signing verification
- R34-11 emulator/runtime/visual/perf/GitHub/private delivery

## Notes
- Do not rebuild v18; do not touch Release 479660282 / tag / signer.
- Single writer. Commit + fast-forward push to the existing feature branch when the vertical slice is complete.
