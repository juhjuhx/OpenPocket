# R34 Progress State

## Delivery identity
- REPO juhjuhx/OpenPocket, branch `fix/openpocket-r33-runtime-uat`
- PREVIOUS BASE `d11452a816423b6136c5eacaf6ffc43ac83f3faa`
- R34 HEAD `aa94634fd1b6f282931ff85471b494fef6920fb2` (pushed; remote read-back equal)
- CI: run 49237584618 on aa94634 — SUCCESS
- Workspace `/Users/huang/Desktop/OpenPocket`

## v19 artifact
- `dist/lite-r34-v19/OpenPocket-R34-ARM64-v19.apk`
- SHA256 `c5aae431aaad5349ee3d0b5a4c7d2f038b6d063bb434aebc856c39e5b3185421`
- 183,927,782 B · versionCode 19 · `r34-owner-candidate-v19`
- signer `7780da26…bb92`, APK Signature Scheme v2, 1 signer
- `verifyPackagedApk` PASS; bridge rebuilt from this source, lock resynced
- `SHA256SUMS` and `OWNER-UAT.md` in the same directory

## What shipped
- R34-01 Controller frontend patch (4 files, blob hashes verified)
- R34-05 router schema: optional `type`, tools/input/output capabilities, no
  `search`, one shared classifier — `TestR34WireEligibility` 26/26
- R34-06 stop/recovery: requestID-bound stop, terminal preservation,
  stop_requested retention, single-generation watcher with 45 s/120 s budgets
  — `TestR34StopContract` 5/5
- R34-03 native device login: start/status/complete/cancel + catalog refresh
  — lifecycle and implicit-start tests pass
- R34-07 registry projection: location-scoped reads, envelope/identity
  validation, per-registry status, hidden-agent filter, no path/content leak
  — `TestR34RegistryProjection` 15/15, settings integration pass
- R34-08 Material DOM: 11/11 viewports, no overflow, 0 page errors, 0 POSTs
- R34-09 diagnostics: provider/model/agent/admission + terminal outcome
- R34-10 build: v19 built, signed, verified, installed on emulator-5554
- R34-11 device evidence in `docs/evidence/r34/v19-e2e/`

## Device facts (evidence-backed)
- catalog 84 models / 11 eligible, ready=true
- registries available: 6 agents (incl. `pocket-chat`, `pocket-work`), 3 skills,
  5 websearch providers
- a real turn was admitted to `opencode/tidepool-alpha-free` and reached a
  terminal `failed` outcome instead of hanging
- the failure is `provider.transport ECONNREFUSED`: no reachable/authorized
  provider on this emulator

## Not verified
- Live provider inference (`LIVE_PROVIDER_VERIFIED=NO`)
- Physical device install
- Public distribution (`RELEASE_READY=NO`, `PUBLIC_DISTRIBUTION=HOLD`)

## Rules still in force
No main merge, no force push, no v18 Release/tag/signer change, no paid
fallback, no unauthorized external inference, single writer.
