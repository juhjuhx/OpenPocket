# R34 Progress State

## R8 current source (C80/C81)
- PR #3 fix/openpocket-r33-runtime-uat · reviewed input 23671c1b3d589d09f850df578b21cb0ba2c72eae
- Source HEAD `3316d3a0a5325217206f7f2e6444d6062be022cc` (pushed; remote read-back equal)
- CI run 49745129130 on 3316d3a — SUCCESS (`verify` + `bridge-exact`, Go 1.23.12)
- CI bridge (built by `bridge-exact` from this HEAD, temporary, deleted):
  `67cf4248095039c2c80813cb481eb7659dfe15694699b7760c9dd61c47e64c24` (linux/arm64)
- Earlier R8 run 49573579994 (#71) bridge: `fd71ccf1…` (historical, not current)
- C80 applied: strict agent registry gate, session agent binding before registry
  lookup, hard routing-identity persist failure; tests
  `TestR7AgentBoundary` (5/5), `TestR7AgentBoundarySameModelReuse`
  (in-memory, after-restart), `TestR7AgentBoundaryJournalWriteFailure`
  (routing-identity-not-persisted, journal-unavailable), `TestR34AgentWire` (6/6)
- C81 state only. C82 read-only APK/disk check done. C83 PR/run check done.
- C74 package identity: source HEAD, CI bridge, APK embedded bridge and signer
  are distinct and must not be conflated (see below).
- Live, physical, provenance and public distribution remain HOLD.
- Historical v19 bytes below do not establish coverage of this revision.

## Historical delivery record
- REPO juhjuhx/OpenPocket, branch `fix/openpocket-r33-runtime-uat`
- PREVIOUS BASE `4e31fe9b522831f0ed56951489446fba8ee28efa`
- R34 HEAD `978edd8a13d6f12e8ee7f94734bf404cd33c7c5c` (pushed; remote read-back equal)
- CI: run 49248432970 on 978edd8 — SUCCESS

## v19 artifact (historical, unchanged bytes)
- `dist/lite-r34-v19/OpenPocket-R34-ARM64-v19.apk`
- SHA256 `56688d9c6a95e10fe19f0327f8cf4a40ba7a581fe0337ba0b65a47bc188fea1b`
- 183,934,066 B · versionCode 19 · `r34-owner-candidate-v19`
- signer `7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92`
  (DN `CN=OpenPocket Debug, OU=OpenPocket, O=OpenPocket, L=Taipei, ST=Taiwan, C=TW`),
  APK Signature Scheme v2, 1 signer, RSA 2048
- APK embedded bridge: `676c9abc2577497f436e960aa17e2d2942d863a3f5d6e46663646405044f189a`
  (present exactly once among 15 direct ELF entries; built from the 978edd8a-era source)
- `verifyPackagedApk` PASS; `SHA256SUMS` and `OWNER-UAT.md` in the same directory
- Identity distinction: source HEAD `3316d3a` ≠ CI bridge `67cf4248…` ≠ APK
  embedded bridge `676c9abc…`; APK predates C80/C81 source and was not rebuilt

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
