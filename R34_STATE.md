# R34 Progress State

## R8 reviewed source
- PR #3 fix/openpocket-r33-runtime-uat · reviewed input 23671c1b3d589d09f850df578b21cb0ba2c72eae
- Run 49573579994 (#71) SUCCESS. Merge probe 79af235. Exact bridge job 152645408729 Go 1.23.12 linux/arm64 SHA256 fd71ccf14cab7c410282b7606fa1c88fb0e72a318d84c2e935293ab9b035809f. Temporary output removed.
- C73 passed for Go only. C72 reopened due to invalid model fixture, registry error handling and same-model reuse. See issue #2 for subsequent SHA receipts.
- C71 no reclaim reported. C74 package identity pending. C75 NOT_EXECUTED. Live, physical, provenance and public distribution HOLD.
- Historical v19 bytes below do not establish coverage of this revision.

## Historical delivery record
- REPO juhjuhx/OpenPocket, branch `fix/openpocket-r33-runtime-uat`
- PREVIOUS BASE `4e31fe9b522831f0ed56951489446fba8ee28efa`
- R34 HEAD `978edd8a13d6f12e8ee7f94734bf404cd33c7c5c` (pushed; remote read-back equal)
- CI: run 49248432970 on 978edd8 — SUCCESS

## v19 artifact
- `dist/lite-r34-v19/OpenPocket-R34-ARM64-v19.apk`
- SHA256 `56688d9c6a95e10fe19f0327f8cf4a40ba7a581fe0337ba0b65a47bc188fea1b`
- 183,934,066 B · versionCode 19 · `r34-owner-candidate-v19`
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

## Round4 R2 follow-up (this session)
- S-RECONCILE receipt: `docs/evidence/r34/ROUND4_R2_RECONCILE.md`
- R34-ROUTE explicit canonical model selection + durable fingerprint (10/10 + HTTP contract)
- R34-RESEARCH typed refusal WEB_SEARCH_UNAVAILABLE + intent/agent contract (2 tests)
- R34-EVIDENCE sanitized public agents.json, raw private retained, binary identity observed
- R34-LIVE root cause: stale F05 fixture config pointing at dead 127.0.0.1:4691; no authorized provider
- Final bridge rebuilt from source 676c9abc…, lock resynced
- Device E2E was on prior v19 bytes; not re-run on final
