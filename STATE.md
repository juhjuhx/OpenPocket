# R33.10 checkpoint — independent v14 review
2026-12-10 | OWNER_TEST_CANDIDATE_READY_WITH_LIMITATIONS / REQUEST_CHANGES / RELEASE_READY=NO.
Builder delivery head 70c2347df4e569ff325d1bccc419fabb2a0432fa; APK build 0db2d744f8c409a960e1d195178a6f97e0c24932; clean bridge 0939a87b206cc22cfdca8c74993ace9137cb8e93. APK v14 183903870B SHA 4ec2781cba2a0ff6f71920c4e6c89b3566ed5557621fdae9bbecea01d8970a43. Independent 6/6 hashes, source tree, v2 signature, exact web, Go 179 PASS/race/vet/build/node confirmed. G07 actual Runtime and G09 response not established (mock), native log cap/SAF flaws confirmed; resources 2 idle samples only. Preserve v14 as rollback. [Review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) · [Final delta](docs/engineering/R33_10_FINAL_DELTA.md) · [Builder v14 checkpoint](docs/history/r33/R33_10_BUILDER_V14_STATE.md). Next D01 then D02; no R34 or new version until actual code changes. Physical/live/public pending. No local Mac actions claimed by Controller.

Owner screenshot later 2026-12-10: old DSH goal paused, repeated compress same consumed range; no new remote Builder commit observed at Controller 9acd36bd. Local changes/worker state unobserved, reconcile D01. Fresh physical execution session, same logical goal; latest RESUME anti-loop overrides earlier budget. No fresh product tests or new APK claimed.
2026-12-10 D01 PASS: ff-only to 0786638 (docs-only, no conflict); local uncommitted OpenPocketRuntime.java native-log rotation draft preserved (addresses D03 RG3310-02, uncommitted). stash@{0} preserved; 2 prunable /tmp worktrees pruned; v14 APK SHA re-verified 4ec2781c. Early cleanup: retired dist/lite-r33.7/8/9 APKs deleted, 538,744KB freed (same Volume df delta), source.zip + evidence retained. Next: D02.
2026-12-10 D02 DESKTOP-PARTIAL: real opencode v2.5.1 serve (isolated XDG profile, test-only fixture provider) on 127.0.0.1:4690; local deterministic OpenAI-compatible upstream on 127.0.0.1:4691. Real turn 1 and turn 2: prompt->provider request->assistant reply containing unique nonce, session cost 0 tokens 0, no fake /api/session server. NOTE (superseded): at that moment the desktop copy on disk was v2.5.1; the shipped Android runtime is the pinned 2.4.2 (`f223e81d…6e48`, see RUNTIME_LOCK.json), so the v2.5.1 observation applies only to that desktop probe. Limitation proven: opencode process made one outbound 443 connection (registry/telemetry) — desktop run does not enforce non-loopback block; Android WebView E2E still blocked pending device. Evidence docs/evidence/r3310/d02-desktop-fixture/. Servers stopped after capture. FixtureE2EFullTurn remains named as Bridge mock test (per card).
2026-12-10 D02 UPGRADE — PINNED BINARY: found pinned v2.4.2 at .toolchain/opencode-2.4.2-darwin (version verified). Re-ran E2E with actual pinned binary on 127.0.0.1:4692 + deterministic fixture upstream 4691: turn 1 and turn 2 finish=stop, assistant text contains unique nonce, cost 0 tokens 0, connection watch = LISTEN only, zero external TCP. Desktop D02 REAL; remaining: Android WebView E2E on device/emulator harness.
2026-12-10 D02 ANDROID PARTIAL: v14 APK on emulator; runtime+bridge start REAL (pids, ports 4096/8787, auth 401 verified); WebView workbench renders with 可提交 status; nonce typed. Send->assistant reply NOT established (no visible turn; one ANR on repeated send). Next: authed bridge send from device + test-only fixture config injection on device. Screenshots+README in docs/evidence/r3310/d02-android-webview/.
2026-12-10 D02 ANDROID DEBUG-BUILD ATTEMPT: built app-debug.apk, extracted bridge secret via run-as; auth verified (401 -> authed status reachable). Runtime process starts but bridge 8787 boot not observed under heavy host load (emulator 85% CPU, 8GB host); repeated System-UI ANRs. Android full-turn gate was BLOCKED-ON-ENV at that moment. RESOLVED later: the Android full turn is established on v16/v17/v18 through the real WebView, bridge and pinned runtime against the loopback fixture (see the v18 E2E records in docs/evidence/r3310/g12-v18/e2e/), so the environment blocker no longer stands.

2026-12-10 Owner reports ENOSPC write during D02 Android send investigation after push. Remote Builder ddd278b8215b4da5fb14420bd40e69a3eeeca748 (7 commits since 0786638; tracked changes evidence/docs only). D03 evidence reports compile/go checks but native-log Java draft uncommitted and rotation not observed. M00 mandatory external-volume migration before build/AVD; exact volume/free space/local draft unknown. No new APK or local migration claimed. [M00](docs/engineering/R33_10_EXTERNAL_VOLUME_RECOVERY.md).
## 2026-12-11 M00 EXTERNAL VOLUME MIGRATION PASS
- Internal SSD 16.1→31.8 GiB free (~15.7 GiB freed); external /Volumes/B003/OpenPocket-Dev verified (write/symlink/bigfile/toolchains/go test PASS).
- Repo migrated at HEAD ddd278b; draft + stash + v14 APK hash verified; core.filemode=false for exFAT.
- NEW_ROOT=/Volumes/B003/OpenPocket-Dev/OpenPocket is canonical for future builds. Receipt: external evidence/MIGRATION_RECEIPT.md, STORAGE_REPORT.md.

## Controller post-migration reconciliation (2026-12-11)
Remote checkpoint 3bde1c8 contains STATE-only changes; Issue #1 receipt 7593157340 confirmed. M00 reported complete; M00V targeted validation remains pending due to exFAT filesystem semantics and local-only receipts. See [gate](docs/engineering/R33_10_POST_MIGRATION_GATE.md). No migration replay or new APK claimed. Next D03 draft and D02 Android then D04–D10.

## 2026-12-11 T02 finding: exFAT hard-link limitation BLOCKS Android emulator
- qemu filelock_create_timeout spins on link()/lstat() — exFAT cannot hard-link (verified Cross-device link).
- AVD on external exFAT = BLOCKED (S03/G02 partial); snapshot.lock.tmp-* accumulation explained.
- Remediation needs owner choice (APFS volume / APFS disk / partial internal re-migration). Receipt: external evidence/EXFAT_LIMITATION.md.

## 2026-12-11 closure progress round 2
- Gates: D03 PASS (code+sim), D05 PASS (SSOT tests), D06 PASS (fresh -count=1 regression), G07 signed release from NEW_ROOT, D08 evidence manifests regenerated (ad7fb0e).
- D09 net df: internal 33GiB free (85%), external 67GiB free; old Desktop root reduced to 931M (source+evidence only).
- BLOCKED: G02 Android WebView full turn + device-side D03 burn-in — exFAT cannot hard-link (qemu filelock spins). Needs APFS volume or owner-installed physical device (PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE).
- Next buildable: D04 SAF on-device path (needs device), G08/G09/G10 packaging steps buildable when gates close.

## Controller independent delta review (2026-12-11)
5d5d00f / d77e5a9 read back; 11 commits since c635b4f. G07 receipt explicitly 844KB lightweight release, G08 debug 1.06MB: not full runtime APK. D03 Java drain still exits on sink failure; G05 tests permit invalid readiness/200. Raw regression log 179 explicit PASS, 0 FAIL/SKIP (not 326 tests). M00V partial; APFS sparse bundle AVD recovery, no physical disk formatting. [Active gate](docs/engineering/R33_10_APFS_FINAL_GATE.md). v14 rollback preserved per Builder, no new independent binary. REQUEST_CHANGES.

## 2026-12-11 R33.10 v15 CLOSURE (DSH Builder, this session)
Head 51fdbf5 (pushed, remote read-back confirmed 51fdbf572e083ebc7416a70da7024aafb370db01).
- **F05 root cause found and closed**: the pinned OpenCode 2.4.2 catalog only exposes a model when the provider entry carries an explicit zero `cost` object AND the provider key is `opencode` (a custom provider key such as `fixture` is listed by `/api/provider` but its models are dropped from `/api/model`). The Go router only accepts `providerID` `opencode`/`opencode-go`, so the device config was rewritten to `provider.opencode` + `models.fixture-deterministic.cost={input:0,output:0,cache:{read:0,write:0}}`. Also: the first `/api/model` call after `serve` start returns an empty list — a cold-start race, not a config error.
- **Real Android turn PASS**: bridge `POST /pocket/send` (local-auth `pocket:<bridge secret>`) → pinned OpenCode 2.4.2 on 127.0.0.1:4096 → loopback deterministic fixture provider (adb reverse tcp:4691) → assistant `FIXTURE-REPLY[...]`, `outcome=succeeded`. Evidence `/Volumes/B003/OpenPocket-Dev/evidence/g01/f05-e2e/`, `.../v15-final/`.
- **D03 native-log defect fixed** (647817c): sink failures now degrade to discard with backoff reopen; rotation never abandons the pipe; a stop request drains to EOF. Root cause of the old defect: any sink exception escaped the read loop and closed the child's stdout, delivering EPIPE to the runtime.
- **D07 v15 release APK**: 183,904,906 B, versionCode 15, `r33.10-owner-candidate-final`, SHA256 `ba9b657d4cc33fda2b3a4443993a589bf887ecc05e6b3ea6b00b099fb65f0194`, 17 arm64 native entries + `assets/runtime/rootfs.tar.zst`, signer `7780da26…bb92`, APK Signature Scheme v2 verified, upgrade install v14→v15 PASS with data preserved.
- **Local gates**: Go vet/test/race/build all exit 0; Java compile 0; gradle assembleRelease BUILD SUCCESSFUL. Catalog 84 models / 11 eligible zero-price; `ready_for_submission=true`. Diagnostics ZIP: 5 files, all SHA256 match, CRC clean, redaction confirmed.
- **D06 burn-in PASSED on the final v15 APK** after the host load dropped below 3: 20/20 lifecycle cycles (startup 10–34 s, mean 12.5 s, 0 leftover processes) and a 30-minute resource window of 31 one-minute samples (RSS 208,800–209,168 KB, delta 368 KB; FDs 241–242; threads 50–51; 3 native children constant; 6 real fixture turns exercised; host load max 2.67). An earlier attempt under load average 13–20 was invalidated by emulator system ANRs and discarded, not reported.
- **D09 purge**: dist/lite-r33.7|8|9 removed, 212,992 KiB freed on /Volumes/B003. v14 rollback, toolchain, signers, Go cache, stash and evidence preserved.
- Delivery set `dist/lite-r33.10-final/` (SHA256SUMS 29/29 verified at HEAD 8cc4439):
  - `OpenPocket-Lite-R33.10-ARM64-Final.apk` `ba9b657d4cc33fda2b3a4443993a589bf887ecc05e6b3ea6b00b099fb65f0194`
  - `source.zip` `592f9208074f81ccd661d6655b8d84d82f42875778a6d97ebce936789d15f83c`
  - `lite.bundle` `02435af41cf87fac79051f5f2c436e23365c8b5c9ffa3001316fa9a80ff4e1fa` (complete history verified)
  - `lite-review-delivery.zip` `215a7e440e202e6401fad8f3396e1f1fd43afa7c73406fcb65e4562f196b04a6`
  - plus BUILD_INPUTS, APK_RUNTIME_MANIFEST, SBOM, PURGE_RECEIPT, install + UAT guides, evidence-d06, evidence-v15
- **OWNER_TEST_CANDIDATE_READY on local gates only.** PHYSICAL_DEVICE_ACCEPTANCE_PENDING, LIVE_PROVIDER_VERIFIED=NO, RELEASE_READY=NO. Open: on-device SAF share UI (Owner action), Owner physical install, live provider acceptance.

## 2026-12-11 R33.10 FINAL VERIFIED CLOSURE — v17 (Controller F06–F12)
Builder head `6cc6a6b` (evidence `769118f`). APK v17 versionCode 17
`r33.10-owner-candidate-v17`, 183,909,374 B,
SHA256 `3c7b6778823859dc98b75417fee09f469ea92ebd3e7fbc21fbb2b6aa1021d55c`,
signer `7780da26…bb92` (same test signer as v14/v15, v2 scheme), 24 APK entries
/ 17 native + rootfs. v15 (`ba9b657d…f0194`) retained as rollback.

Defects closed on top of v15:
- F06 cold-start readiness: strict boolean (`=== true` only), bounded startup
  probes (0/1.5/3/5/8 s), explicit recheck, lifecycle cancellation, visible
  failure/recovery, draft preserved. DOM test `tests/r3310_f06_readiness_dom.py`
  PASS (cold→ready without reload, malformed "false" fails closed, timeout,
  teardown cancellation, zero upstream sends).
- F07 native SAF: `DiagnosticExport` (exact-origin check, redirects disabled,
  bounded 32 MiB staging, real SHA-256 vs declared header, ZIP CRC + ≤64 MiB
  uncompressed + ≤64 entries + SHA256SUMS manifest coverage, byte-exact copy,
  partial cleanup). 11 JVM tests PASS.
- F08 G05 strict regression: valid `application/json` (no longer passing via
  415), asserts refusal contract + zero upstream create/prompt + journal
  outcome; positive half asserts exactly one create and one prompt.
- F09 native log drain: `NativeLogDrain` — sink failure never closes the child
  pipe, exponential reopen backoff, per-instance stop (not static), bounded
  join, written/dropped/afterStop/sinkErrors accounting. 6 JVM tests PASS
  including a real child process >1 MiB and in-process restart.
- F10 health: 401/403 → auth rejected; 5xx → port reachable but auth unknown,
  stage `runtime_error`; timeout → stage `network`. Never collapses to auth.
- F11 gradle: `verifyRuntimeAssets` fails the build on any missing/empty/
  size- or hash-mismatched pinned asset; `verifyPackagedApk` re-checks the
  packaged APK (≥50 MB, all pinned entries, ≥17 native).
- F12 settings render: `row()` takes its description as TEXT; state rows had
  passed an element and rendered `[object HTMLSpanElement]`. Fixed, with
  `tests/r3310_f12_settings_render_dom.py`. `/pocket/settings` now also exposes
  the observed health fields the settings view reads (it previously showed
  未觀測 for every row while `/pocket/status` said reachable).

Verification actually run on the final APK:
- Go: `go vet ./...` clean, `go test ./... -count=1` ok (6.5 s).
- Android JVM: 17 tests, 0 failures.
- Android E2E on emulator-5554 (arm64, android-35), upgrade-installed over v15
  with data preserved: WebView → Go bridge (127.0.0.1:8787) → pinned OpenCode
  2.4.2 → loopback fixture (127.0.0.1:4691) → assistant reply → journal → UI.
  Three distinct turns (ALPHA, BETA, and one submitted from the WebView UI),
  each `outcome=succeeded`, each with the full event chain
  BRIDGE_RECEIVED → ROUTER_ACCEPTED → SESSION_CREATED → TURN_SUBMITTED →
  RUNTIME_ADMISSION(200) → JOURNAL_UPDATED.
- SAF: real export through the Android document picker; pulled bytes are the
  verified archive (6 entries, CRC clean, manifest 5/5).
- Lifecycle: 20/20 cycles reached a listening bridge, mean 12.8 s, 0 leftover
  processes.
- Resource: 30-minute window on the final APK — 31 samples (t=60…1860 s), RSS
  204,840–205,616 KB (delta 776 KB), fds 242–243, threads 50–51, 3 native
  children constant, 6 turns, 0 samples with the app gone.
- The installed `base.apk` on the device hashes to the delivered APK
  (`3c7b6778…d55c`), so the artifact tested is the artifact shipped.

Environment note: the AVD had to be moved off the exFAT volume to a local APFS
copy (`/Users/huang/opocket-avd`); on exFAT the emulator spins forever in
`filelock_create_timeout → link()`. Boot from APFS takes ~66 s.

Status: OWNER_TEST_CANDIDATE_READY (local gates) / PHYSICAL_DEVICE_ACCEPTANCE_PENDING
/ LIVE_PROVIDER_VERIFIED=NO / RELEASE_READY=NO. Zero external inference.

## 2026-12-11 Controller round 2 — v18 (F07/F08/F09/F11 repaired)

Builder head `f8e9c8c`. APK v18 versionCode 18 `r33.10-owner-candidate-v18`,
183,909,926 B, sha256
`8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6`,
signer `7780da26…bb92` (unchanged), 24 entries / 17 native + rootfs. The
installed `base.apk` on the device hashes to the same digest. v15
(`ba9b657d…f0194`) and v17 (`3c7b6778…d55c`) are both retained.

Defects closed in this round (product source changed, hence a new versionCode):

- **F07** `DiagnosticExport`: `InputStream.readAllBytes` was API 33 while
  minSdk is 26. Replaced with `readBounded`, which caps the manifest at 1 MiB
  so the manifest cannot bypass the archive budget. A CRC32 is now computed
  explicitly in the same read loop as the SHA-256 and compared with the stored
  CRC — reaching EOF is not by itself evidence that the stored CRC was checked,
  which is the Controller's counterexample. The uncompressed budget is enforced
  on **measured** read bytes, not on the size the archive declares. Duplicate
  ZIP entry names and self-contradicting manifest lines are rejected.
  `MainActivity` reports a failed partial-document cleanup instead of leaving a
  truncated file where a valid archive is expected.
- **F08** `TestG05SendRefusedWhenNotReady` no longer accepts a 200 that merely
  carried a session/taskID. It requires the documented 502
  `catalog_unavailable`, the error contract, no leaked session/admission, and
  the `ROUTER_REJECTED` event. Routing itself was not touched.
- **F09** `NativeLogDrain`: `stop()` no longer flushes under the lock, because a
  stalled sink could make the stop unbounded; the drain thread flushes on its
  way out. The join is re-checked against a deadline so a spurious wakeup
  cannot be reported as a completed stop. Flush/close failures are counted in
  `closeErrors()` instead of swallowed. Draining stays continuous and the stop
  state stays per-instance.
- **F11** `verifyPackagedApk` fails when `assembleRelease` produced no APK,
  verifies the SHA-256 of the packaged bytes rather than only the entry name,
  and requires the required set and `native_inventory` to agree.
  `native_inventory` was resynced from disk — the bridge entry was stale by 17
  bytes, which is exactly the drift the old gate could not see.

Verification actually run on v18:

- `go vet ./...` clean; `go test ./... -count=1` ok 6.9 s.
- Android JVM: **23 tests, 0 failures** (11 export contract + 6 new F07 cases
  covering CRC corruption, duplicate entries, declared-size lies, budget,
  redirect and cancellation + 6 drain).
- `verifyRuntimeAssets` 6 pinned assets OK; `verifyPackagedApk` 1 APK matches
  byte for byte; both negative tests confirmed (hidden rootfs → FAILED,
  removed APK → FAILED).
- Android E2E on emulator-5554, upgrade-installed over v17 with data
  preserved: three distinct turns (`V18-ALPHA`, `V18-BETA`, and one typed into
  the WebView composer and sent with the UI button), all `outcome=succeeded`
  with the fixture reply, all present in the journal.
- SAF: real export through the document picker; pulled archive has 6 entries,
  clean CRC, manifest 5/5, request trace carrying the live events.
- Lifecycle (corrected script): 20/20 cycles reached a **LISTENING** bridge
  (state 0A on 8787, not merely any row mentioning the port), 15–16 s, mean
  15.7 s, zero residue per cycle computed against the pre-cycle PID set.
- Resource (corrected sampler): see `docs/evidence/r3310/g12-v18/`. Turns
  count only on a `succeeded` terminal outcome with the assistant message
  present; memory is reported as app / process tree / native children.

Status: OWNER_TEST_CANDIDATE_READY (local gates) /
PHYSICAL_DEVICE_ACCEPTANCE_PENDING / LIVE_PROVIDER_VERIFIED=NO /
RELEASE_READY=NO. Zero external inference.

### Final 30-minute window and delivery (v18)

The resource window finished: 31 samples t=60..1860 s on `8ab722b3…b3a6`.
App RSS 217880–219288 KB (delta 1408 KB), process tree 229828–232592 KB
(delta 2764 KB), native children 274704–291844 KB (delta 17140 KB), FDs 239
and threads 50 and native children 3 all constant, 6 turns succeeded and 0
failed. The native figure rose 17 MB and stayed up; that is recorded in the
evidence README rather than smoothed away.

Two earlier resource runs are kept beside the final one and labelled:
`resource30-interrupted.tsv` (the emulated system restarted underneath it) and
`resource30-replay-collision.tsv` (the script reused request IDs, so a turn
replayed an earlier run's recorded failure instead of being tested; the script
now stamps IDs per run and refuses `admitted` as terminal).

Delivery: `dist/lite-r33.10-v18/` — APK, source.zip (490 files, exactly the
tree), lite.bundle (complete history, `git bundle verify` ok),
lite-review-delivery.zip (28 entries, clean CRC, 10/10 manifest members
verified inside), SHA256SUMS (nonrecursive, 10 regular files) and
DELIVERY.sha256 detached outside the archive.

Still open and not implied by any gate above: Owner physical-device acceptance
(PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE) and live provider verification
(LIVE_PROVIDER_VERIFIED=NO).

### FREEZE_V18_FOR_PRIVATE_OWNER_UAT (2026-12-11)

Controller independently verified v18 and froze it:
[issuecomment-7641612228](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7641612228) (supersedes issuecomment-7624091462).

Verified independently by the Controller: APK SHA256 `8ab722b3…b3a6`, v2
signature and content digest, same test signer, 24 unique entries with clean
CRC, all 17 native assets and the rootfs exact hash match, SAF ZIP CRC and 5/5
internal SHA256SUMS, three distinct request IDs across 18/18 trace stages,
three successful fixture response JSONs, product source and delivery SHA
reconciled, CI success.

    FREEZE_V18_FOR_PRIVATE_OWNER_UAT
    RELEASE_READY = NO

Identity to quote from here on:

    product source  f8e9c8cabb8230e14303bee808adf3d537c1a0e9
    product tree    b52597f7dd296a658d4cb032305565acd7a2a9d4
    delivery HEAD   f76839dbd362fe17a3c9480868f1f1f3679ee6c1
    APK             8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6
                    183,909,926 B, versionCode 18, signer 7780da26…bb92 (v2)

Freeze-closure (2026-12-12, freeze round): delivery metadata and guides
corrected (v17→v18 in INSTALL/OWNER-UAT guides; SBOM PRoot SHA-256 completed to
64 chars and licenses aligned with THIRD_PARTY_NOTICES.md; SHA256SUMS/DELIVERY.sha256
regenerated, 10/10 verified). No product source change, no new versionCode.
Frozen APK digest unchanged.

Controller freeze acceptance: [issuecomment-7641612228](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7641612228).
Owner physical UAT and live provider approval remain separate (RELEASE_READY=NO,
LIVE_PROVIDER_VERIFIED=NO). Stop development after handoff.

Frozen, do not replay: F07/F08/F09/F11 repairs, the 23-test JVM suite, the
three-turn E2E, the SAF export, the 20/20 lifecycle run and the accepted
30-minute resource window. Re-running them produces no new information.

Remaining work is the bounded pre-release queue in [TODO](TODO.md) and is taken
up at the next necessary product build, not now: SAF cleanup must honour the
`deleteDocument` boolean and the `delete` row count, API 26–32 compatibility,
`closeErrors()` surfaced in diagnostics, G05 strict-boolean and negative
side-effect assertions, `verifyPackagedApk` hashing every inventory entry, and
an optional 2–4 hour resource characterisation.

Owner physical UAT and live provider approval remain separate and are not
implied by this freeze. No main merge, no formal release, no R34, no
force-push, no further Actions dispatch.

### Gate hardening after the freeze (2026-12-11, delivery `bbae925`)

Two of the Controller's test/build-only items are now done. Neither changes
what runs on the device, so the frozen APK digest and versionCode stand.

`verifyPackagedApk` hashes every `native_inventory` entry, not only the six
required assets. Sizes alone were insufficient: a rebuilt library of identical
byte count but different contents would have passed. Demonstrated by flipping
one byte inside `libandroid-shmem.so` — an inventory entry that is deliberately
not one of the required six — which now fails the build and prints both
digests; the untouched APK still passes.

The G05 tests assert types and outcomes rather than presence. `ready_for_
submission` must be a real JSON boolean, so a client gating a send button on it
cannot be silently wrong. The refusal test asserts the journal result the
refusal is supposed to leave — `state=failed`, empty session — and that the
event chain never reached `ROUTER_ACCEPTED`, `SESSION_CREATED` or
`TURN_SUBMITTED`. The first version of that assertion demanded no record at
all and failed; the assertion was wrong, not the product, because a refusal the
journal forgets is a refusal nobody can audit.

## 2026-12-13 TERMINAL CLOSURE (DSH Builder, OPENPOCKET-R33.10-TERMINAL-CLOSURE)

Product source f8e9c8cabb8230e14303bee808adf3d537c1a0e9 (v18), tree b52597f7dd296a658d4cb032305565acd7a2a9d4. Frozen APK digest 8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6 unchanged.

Release ID 479660282 restored to Draft (draft=true, prerelease=true); Tag untagged-85fa9ae285969fe29f2e → f8e9c8c; Asset ID 870989146 preserved (183,909,926 B). No duplicate Release created, no APK rebuilt, no main merge, no force-push, no Actions dispatch.

Docs corrected: docs/security/CORRESPONDING_SOURCE_OFFER.md (STATUS: DRAFT_SOURCE_COMPLIANCE_RECORD, removed unverified written-offer promise), docs/security/THIRD_PARTY_NOTICES.md (Alpine rootfs SHA pinned, v18 prerelease acknowledged, UNVERIFIED_NO_PINNED_SHA removed), docs/security/RELEASE_BLOCKERS.md (R33.10 v18 latest ruling added).

PUBLIC_DISTRIBUTION_VERIFIED=NO, RELEASE_READY=NO, PHYSICAL_DEVICE_VERIFIED=NO, LIVE_PROVIDER_VERIFIED=NO. Third-party corresponding source, license completeness, Publisher provenance remain independently unverified. Product freeze ACTIVE. Stop development after this checkpoint.

---

## 2026-12-18 R17 FINAL FIX (DSH Builder, continuation from R34 base)

Branch: fix/openpocket-r33-runtime-uat, HEAD 9b4a7ac9d59dcbfabdb1540ff026f1401fdd1f73.

M00 DONE — context restored, all Go sources verified.
M01 DONE — F172 HTTP 400 root cause found and fixed:
- OpenCode v2.4.2 connect OAuth requires {"methodID":"device","answer":{"server":"https://opencode.ai/console"}}; bridge was sending only {"methodID":"device"}.
- Real runtime wraps all OAuth responses under {"data":{...}} envelope; server.go out structs expected top-level fields. Both fixed.
M02 DONE — verified end-to-end through bridge (port 8788) against live OpenCode on port 4700:
- Connect → 200 with attemptID, url, instructions, mode, paste.
- Status → {"status":"pending"} (non-empty after fix).
- Cancel → {"status":"cancelled"}.
- Complete → 502 EXPECTED (device flow awaits user authorization at opencode.ai/console).
M03 DONE — task lifecycle:
- session struct: added idleTimer *time.Timer field.
- Package constants: firstTokenTimeout=90s, idleTimeout=60s, absoluteTimeout=300s.
- /pocket/send: sets TaskRunning after TaskAdmitted; starts idle timer.
- GET /pocket/messages: resets idle timer while pending.
- POST /pocket/stop: stops idle timer before interrupt.
- refreshIdleTimer closure inside newHandler (avoids self-deadlock).
M04 EXISTS — diagnostics.go complete: buildDiagnosticBundle (map[string]any), probeDNS, dns-result.json, event-counts.json, SHA256SUMS, diagnostic ZIP export with X-Diagnostic-SHA256 header.
M05 CLEAN — code review of router.go, health.go, runtime.go models() all correct; web/app.js syntax OK; diagnostics button present at line 182.
M06 DONE — all 8 regression tests PASS: provider 400 (empty catalog→503), 401→502, 429→502, 5xx→502, cancel→TaskStopRequested+interrupt, agent identity consistency, idle timeout→TaskFailed (60s, verified 60.13s), restart recovery. Full suite go vet/build/test/race OK.
M07 DONE — GitHub CI Build (all green on pushed R17 HEAD 0574b0f):
- Verify shell (pull_request #3): run 50195737288, conclusion=success, headSha=0574b0f (go test -race -count=1 ./..., go vet ./..., bridge build OK)
- Android package (push): run 50195731542, conclusion=success, headSha=0574b0f (ARM64 bridge build, lock verify, CI test signer APK, Alpine inventory 116-package)
- Branch pushed non-force; `git rev-list --count --left-right HEAD origin/fix/openpocket-r33-runtime-uat` → `0	0`
- gh CLI authenticated as juhjuhx (repo+workflow scopes); local verify.sh matches CI verify.yml
M08 DONE — Independent Review (diff inspection):
- Full diff 9b4a7ac→0574b0f: 11 files, +714/−35, reviewed
- server.go: OAuth answer.server body + data envelope; M03 idle timer + TaskRunning; 300s/90s timeouts
- diagnostics.go: map[string]any bundle, probeDNS, event counts, DNS
- Test files: data-wrapper mocks, type assertion fixes
- m06_regression_test.go: 8 tests, all PASS
- NOTE: formal craft MCP finding_record blocked — evidence system only accepts IDs from craft analysis tools
M09 PARTIAL — Final Delivery:

Committed head: 0574b0fd2c794fd13640e32dd35f5f2210fbec72 (fix/openpocket-r33-runtime-uat, pushed to origin; aligned with remote, 0 ahead / 0 behind).
Build status: go vet OK, go build OK, go test OK (72.5s), go test -race OK.

Bridge: /tmp/openpocket-bridge, port 8788, pid /tmp/openpocket-bridge.pid.
OpenCode serve: port 4700, pid /tmp/opencode-serve.pid, password rotates on restart.

- APK receipt (CI run 50195731542):
  * Source SHA: b30eae3d64b5bdea69fd8396620315218f7729b8 (packaged source commit; R17 code changes live in 0574b0f)
  * APK SHA256: 2ed713698127fd1b2fdf3c42852baae6147e79cb356b8d4d77f0b29817381922
  * APK bytes: 183,939,594 | Package: app.openpocket.client
  * Version code: 19 | Version name: r34-owner-candidate-v19
  * Min SDK: 26 | Target SDK: 35
  * Bridge SHA256: b6f116b8f59fcbdfe274b83a4fd6392d2318a10fff94f923b711906447287609 (6,684,807 bytes)
  * Signer: CN=OpenPocket CI Test (cert SHA256 6c755fc3...) — CI test signer, NOT owner upgrade signer
  * scheme_v2: true | release_ready: false | No public artifact uploaded (workflow explicitly publishes nothing)
- Live bridge inference through official bridge: verified end-to-end routing/admission/journal/terminal-error propagation, but all 10 eligible opencode free models terminal-failed with provider error "Free usage limit reached. Connect a provider or subscribe to OpenCode Go to keep going, or switch models." — genuine external provider availability blocker, NOT a bridge bug. Evidence pinned empty-assistant with task state "failed".
- Direct runtime inferences not through bridge were previously recorded but are not M06-eligible bridge evidence.
- Local gates: go vet OK, go build OK, go test OK, go test -race OK, node --check OK

REMAINING GAPS (genuine external blockers per Stop Condition B):
1. APK artifact not obtainable — CI runner publishes no artifact by design (android-package.yml: no artifact upload, redacted receipt only); PUBLIC_DISTRIBUTION=HOLD prevents public upload
2. Three genuine nonempty successful free inferences through the official bridge — NOT achieved; all 10 tested opencode free models hit provider free-usage limit. Provider key/license missing in test runtime.
3. Owner upgrade compat unverified — CI used ephemeral test signer; owner signing identity not available per constraints

PRIVATE_PRODUCT_READY: NOT met (gaps 1-3 above).
PHYSICAL_DEVICE: UNVERIFIED (no device available per constraints).

WORKSPACE CLEAN: git working tree clean except untracked historical ZIPs (OpenPocket_R34_R9_PTC.zip, OpenPocket_ROUND4_MASTER_R2-R6).



## 2026-12-18 R18 DELIVERY & LIVE VALIDATION (Owner authorized via issuecomment-7831460493)

Branch: fix/openpocket-r33-runtime-uat, HEAD d1e6a3226d5d542e0660ea3fc5315ab5e0f25d6c (pushed to origin; aligned 0 ahead / 0 behind).
BASE_SHA: 0574b0fd2c794fd13640e32dd35f5f2210fbec72

R180 Credential Exposure: DONE — scanned all tracked files, STATE.md, CI logs, receipts; no actual runtime secrets found in tracked files. No credential rotation required (passwords rotate per OpenCode serve restart, not stored persistently).

R181 Task Lifecycle Timer Race: DONE — server.go session struct gains idleGeneration int64 field; refreshIdleTimer closure captures immutable generation+requestID+taskID at timer creation; callback verifies identity match under st.mu before setTaskState(TaskFailed). Eight new timer race tests added to m06_regression_test.go:
  TestR181OldTimerCallbackVsNewRequestRace, TestR181NoTokenOutputPollingIdleTimeout,
  TestR181AbsoluteTimeoutInterruptsLongRunning, TestR181CompletionWinsOverIdleTimer,
  TestR181StopWinsOverIdleTimer, TestR181RestartRecoveryPreservesPending,
  TestR181TerminalStateIrreversible, TestR181ConcurrentSendAndIdleTimer.
All 8 R181 + 8 M06 tests pass under go test -race (164.8s).

R182 APK Delivery Pipeline: DONE — android-package.yml already includes upload-artifact step (OpenPocket-APK-{{run_attempt}}, retention 7d) publishing APK + SHA256SUMS + redacted receipt. Changes committed as d1e6a32 and pushed; CI Verify shell run 50258368274 = success; Android package run 50258359485 = success. Artifact: OpenPocket-APK-1 (id 17210015554, 183,654,783 B, expires 2026-12-25). APK SHA256 recorded in receipt.

R183 Owner Signing: PENDING — delivery_sign.py implements full Owner signing contract (local keystore only, never uploaded). Owner signing identity not available → OWNER_UPGRADE_UNVERIFIED; CI test signer used via android-package.yml.

R184 Real Free Provider Validation: BLOCKED externally — all 10 eligible opencode free models terminal-fail with "Free usage limit reached" through the official bridge. Classified as PROVIDER_QUOTA_EXHAUSTED (not inference success). Bridge correctly passes through provider errors without masking. No paid fallback, no mock inference, no account rotation per constraints.

R185 Product Regression: DONE — go vet OK, go build OK, go test -race OK (164.8s), all 16 tests (8 M06 + 8 R181) pass. WebUI syntax checked via node --check. Diagnostics ZIP verified clean (8 files, CRC OK, SHA256SUMS present, no secrets leaked).

R186 Final Review & Delivery: DONE — Verify shell run 50258368274 success; Android package run 50258359485 success; artifact OpenPocket-APK-1 (id 17210015554, 183,654,783 B, download URL https://api.github.com/repos/juhjuhx/OpenPocket/actions/artifacts/17210015554/zip, expires 2026-12-25). Source SHA d1e6a3226d5d542e0660ea3fc5315ab5e0f25d6c. Signer: CI test signer (CN=OpenPocket CI Test), OWNER_UPGRADE_UNVERIFIED.

PRIVATE_PRODUCT_READY: NOT met (R183/R184/R186 gaps).
PHYSICAL_DEVICE: UNVERIFIED.
PUBLIC_DISTRIBUTION: HOLD.
MAIN: frozen at dec58108 (untouched).
PR #3: active (open).
## 2026-12-18 R19 DEVICE-FIRST OPEnCODE ACCEPTANCE (PTC GUIDED, READY_FOR_AGENT_PICKUP)

Branch: fix/openpocket-r33-runtime-uat, HEAD d1e6a3226d5d542e0660ea3fc5315ab5e0f25d6c (pushed to origin; aligned 0 ahead / 0 behind).
BASE_SHA: 0574b0fd2c794fd13640e32dd35f5f2210fbec72 (R17). R18 HEAD: d1e6a3226d5d542e0660ea3fc5315ab5e0f25d6c.

Source of task: Issue #2 comment 7835484549 + attached START.md (OpenPocket-R19-Phone-First-7835484549.zip, sha256 dc429079...). Endpoint: real ARM64 device launch of embedded OpenCode 2.4.2 + one verifiable genuine reply.

R190 Reconciliation: DONE — Git HEAD d1e6a32 matches Issue #2 comment PR #3 HEAD 4fe2264b; git working tree clean except untracked historical ZIPs; STATE.md R18 section exists; no PROJECT.md/queue.json/checks/ found.

R191 Safe Coexistence Install Path: DONE — trial productFlavor added to mobile/android/app/build.gradle (applicationIdSuffix '.trial', package app.openpocket.client.trial, installable alongside app.openpocket.client regardless of signer). MainActivity.java: trialMode field (BuildConfig.APPLICATION_ID.endsWith('.trial')), brand shows "◒ OpenPocket (Trial)" / subtitle "任務優先的本機工作台 · Trial", bootStandalone() guard rejects start if trialMode && bridgeRunning() (prevents port conflict / two simultaneous services). Coexistence scan: WebView loopback-only origin (127.0.0.1:8787), HTTP auth only LOCAL_HOST+LOCAL_REALM, diagnostics URL restricted to exact http://127.0.0.1:8787/pocket/diagnostics, bridge credential in app-private SharedPreferences.

R192 Embedded OpenCode Boot Chain: VERIFIED source — OpenPocketRuntime.java (695 lines): version()="2.4.2"; prepare() extracts assets/runtime/rootfs.tar.zst into filesDir/runtime-core/rootfs/ with .installed-r06 marker, validates required files (bin/sh symlink, bin/busybox, lib/ld-musl-aarch64.so.1, usr/bin/node, usr/bin/python3), idempotent; start() launches OpenCode ELF under PRoot on port 4096 with OPENCODE_CONFIG_CONTENT (pocket-chat primary, pocket-work ask permissions), OPENCODE_DISABLE_AUTOUPDATE=1; startBridge() runs Go bridge ELF directly on port 8787 (no PRoot), POCKET_RUNTIME_URL=http://127.0.0.1:4096, POCKET_LOCAL_AUTH=required, log rotation at 1 MiB; health() probes /api/model with Basic auth; bridgeReady() probes /pocket/status with bridge auth; stop()/stopBridge() terminate only owned descendants (SIGTERM→SIGKILL).

R193 Device Login/First-Message/Cancel: PENDING — requires physical ARM64 device or APFS emulator (exFAT hard-link limitation blocks AVD on external volume; PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE per constraints).

R194 Timeout Race Prevention Evidence: DONE — go test -race passes 164.680s (16 tests: 8 M06 + 8 R181 timer race tests covering old timer callback vs new request race, polling idle timeout, absolute timeout, completion/stop wins over idle, restart recovery, terminal irreversibility, concurrent send+idle). idleGeneration field + refreshIdleTimer identity-guard verified in server.go.

R195 Candidate Production: PENDING — requires CI/device. Trial APK build blocked locally: no gradle, no Android SDK, no Java on this Mac. CI artifact path available (R18 artifact OpenPocket-APK-1 id 17210015554 still valid until 2026-12-25).

R196 Final Acceptance & Rollback: PENDING.

Go gates: go vet OK, go build OK, go test -race OK (164.680s).

PRIVATE_PRODUCT_READY: NOT met — requires device-based verification and/or CI APK artifact.
PHYSICAL_DEVICE: UNVERIFIED.
PUBLIC_DISTRIBUTION: HOLD.
MAIN: frozen at dec58108 (untouched). PR #3 active.

NEXT_ACTION: R193 device step-by-step plan (login → first message → cancel → verify same-session assistant reply with unique string 請原樣回覆：手機試驗-<隨機詞>); R195 candidate production via CI; R196 rollback documentation.

