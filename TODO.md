# R33.10 final delta queue
[Review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) · [Do/Run/Verify](docs/engineering/R33_10_FINAL_DELTA.md) · [Prior Builder checklist](docs/history/r33/R33_10_BUILDER_V14_TODO.md). Keep verified v14 gates; do not rerun historical goal wholesale.
- [x] M00 external-volume migration (Builder reported, remote receipt confirmed; [receipt](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7593157340))
- [x] M00V exFAT hard-link limitation confirmed as the emulator boot cause; the external APFS sparse bundle is damaged and left untouched; the working AVD is the local APFS copy at `/Users/huang/opocket-avd` (`ANDROID_AVD_HOME`). No further migration without authorization.
- [x] D01 reconcile/freeze/space (0786638, worktrees pruned, 538MB freed)
- [x] D02 desktop pinned-2.4.2 REAL turns PASS; Android full turn PASS on emulator (bridge -> pinned OpenCode 2.4.2 -> loopback fixture -> assistant reply)
- [x] D03 native-log sink-failure defect fixed (pipe never closed on ENOSPC/rotation/restart), Java compile + Go suite PASS
- [~] D04 diagnostics ZIP verified on device: 5 file digests match, CRC clean, redaction confirmed; SAF share UI still needs Owner
- [x] D05 strict readiness/refusal tests PASS; on-device ready_for_submission=true with 84-model catalog
- [x] D06 Go vet/test/race/build all 0; 30-minute resource window (31 samples: RSS delta 368 KB, FDs 241-242, threads 50-51, 3 native children, 6 real turns) and 20/20 lifecycle cycles (mean 12.5 s, 0 leftover) on the final v15 APK
- [x] D07 v15 full-runtime release APK: 183,904,906 B, 17 native entries + rootfs, signer 7780da26...bb92, v2 verified
- [x] D08 BUILD_INPUTS/APK_RUNTIME_MANIFEST/SBOM/SHA256SUMS/source.zip/guides in dist/lite-r33.10-final
- [x] D09 actual final purge, net df (retired r33.7/8/9 outputs deleted, receipt in delivery)
- [x] D10 GitHub and real APK/ZIP delivery (v17 delivery in dist/lite-r33.10-v17)
OWNER_TEST_CANDIDATE_READY (local gates) / PHYSICAL_DEVICE_ACCEPTANCE_PENDING / LIVE_PROVIDER_VERIFIED=NO / RELEASE_READY=NO.
Open: on-device SAF share UI by Owner; Owner physical install; live provider acceptance. 

## 2026-12-11 Controller F06–F12 round (v17)
- [x] F06 cold-start readiness (strict boolean, bounded probes, cancellation, draft preserved) — DOM PASS
- [x] F07 native SAF export (origin, no redirects, real SHA-256, ZIP CRC/limits/manifest, staged copy, cleanup) — 11 JVM tests PASS
- [x] F08 G05 strict regression (valid JSON, exact contract, zero upstream side effects, journal outcome) — PASS
- [x] F09 native log drain (sink never closes pipe, process-scoped stop, bounded join, accounting) — 6 JVM tests PASS
- [x] F10 health 401/403 vs 5xx vs timeout — PASS
- [x] F11 gradle pinned-asset enforcement + packaged APK verification — negative test confirmed
- [x] F12 delivery integrity + settings render fix (`[object HTMLSpanElement]`) — DOM PASS
- [x] v17 APK built, upgrade-installed, E2E on device (3 turns), SAF export, 20/20 lifecycle
- [x] 30-min resource window on v17: 31 samples, RSS delta 776 KB, fds 242-243, 3 native children constant, 6 turns, no app death
- [ ] Owner physical-device acceptance (PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE)
- [ ] Live provider verification (LIVE_PROVIDER_VERIFIED=NO)

## 2026-12-11 Controller BOUNDED-FINAL-GATE round (v18)

TASK A — remaining actual defects, all closed in source and rebuilt:
- [x] F07 `DiagnosticExport` no longer uses `InputStream.readAllBytes` (API 33); the
      manifest goes through `readBounded` with a 1 MiB cap, so the class runs on
      minSdk 26. CRC32 is computed explicitly in the same read loop and compared
      with the stored CRC, because reaching EOF does not prove the CRC was
      checked. The uncompressed budget is enforced on measured bytes rather than
      the declared size. Duplicate ZIP names and self-contradicting manifest
      entries are refused. A failed partial SAF cleanup is reported.
- [x] F08 `TestG05SendRefusedWhenNotReady` no longer accepts a 200 that carried a
      session/taskID; it requires the 502 `catalog_unavailable` contract, no
      leaked session or admission, and the `ROUTER_REJECTED` event. Routing code
      was not touched.
- [x] F09 `NativeLogDrain.stop()` no longer flushes under the lock, so a stalled
      sink cannot make the stop unbounded. The join is re-checked against a
      deadline. Flush/close failures are counted in `closeErrors()`.
- [x] F11 `verifyPackagedApk` fails when no release APK exists, verifies the
      SHA-256 of the packaged bytes rather than the entry name, and requires the
      required set and `native_inventory` to agree; `native_inventory` is
      resynced from disk.
- [x] versionCode 18 built because the product source changed; signer unchanged
      (`7780da26…bb92`), APK `8ab722b3…b3a6`, 183,909,926 B.
- [x] Go `vet` + `test -count=1` PASS; `:app:testDebugUnitTest` 23 tests 0 failures;
      `verifyRuntimeAssets` 6 pinned assets; `verifyPackagedApk` byte-for-byte.
- [x] F11 negatives: no APK → FAIL as required; one corrupted packaged entry →
      FAIL as required; restore → PASS.
- [x] E2E on v18: three distinct turns (`V18-ALPHA`, `V18-BETA`, UI `V18-UI-OK`),
      all `outcome=succeeded` with the fixture reply and the journal settled.
- [x] SAF export on v18 through the real document picker: 6 entries, CRC clean,
      manifest 5/5, `request-trace.jsonl` carrying live events.
- [x] Visible failure and recovery captured: the runtime auth probe failed with
      `Failed to connect to /127.0.0.1:4096`, the UI showed `重試`/`停止`, and
      retry recovered to `ready_for_submission=true`.

TASK B — evidence correction:
- [x] `evidence/v18/lifecycle-v18.sh` requires TCP_LISTEN (state 0A) on the
      bridge port instead of any row mentioning it, records the app and bridge
      PIDs per cycle, scopes residue to PIDs this cycle could have created, and
      stamps each row with the APK digest. Result: 20/20 cycles, 15–16 s,
      mean 15.7 s, zero residue.
- [x] `evidence/v18/resource30-v18.sh` counts a turn only when the terminal
      outcome is `succeeded` and the journal carries an assistant message,
      reports app RSS, process-tree RSS and native RSS separately, and stamps
      the APK digest. It caught a real failure the old script would have counted:
      `cr-b18-B18-15` `failed` with `runtime connection failed`.
- [x] The first 30-minute run was interrupted by an emulated-system restart, not
      by the product: preserved as `resource30-interrupted.tsv` with
      `resource30-interruption.txt`. A second run was invalidated by a defect in
      the script itself (reused request IDs replayed an earlier recorded
      failure): preserved as `resource30-replay-collision.tsv`.
- [x] Final accepted 30-minute window on v18: 31 samples t=60..1860 s, app RSS
      217880-219288 KB (delta 1408), process tree 229828-232592 KB (delta 2764),
      native 274704-291844 KB (delta 17140), FDs 239 / threads 50 / native
      children 3 constant, 6 turns succeeded and 0 failed. The native figure
      rose 17 MB and stayed up; that is recorded, not explained away, and RSS
      alone is not treated as proof of a leak.
- [x] ALPHA/BETA are recorded as v16 evidence; v18 has its own turn records.

TASK C — packaging:
- [x] `dist/lite-r33.10-v18/`: APK, `BUILD_INPUTS.json`, `APK_RUNTIME_MANIFEST.json`
      (24 entries, 17 native, per-entry SHA-256), `SBOM.json`, `RELEASE.txt`,
      guides, `evidence/`.
- [x] source.zip (490 files, exactly the tree) / lite.bundle (complete history) /
      lite-review-delivery.zip (28 entries, 10/10 members verified inside) /
      nonrecursive SHA256SUMS (10 files) / detached DELIVERY.sha256.
- [x] STATE/RESUME reconciliation, push `fix/openpocket-r33-runtime-uat` at
      `f76839dbd362fe17a3c9480868f1f1f3679ee6c1`, remote read-back matched,
      Issue #1 updated
      ([comment](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7641612228)).

- [ ] Owner physical-device acceptance (PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE)
- [ ] Live provider verification (LIVE_PROVIDER_VERIFIED=NO)

## 2026-12-11 Controller OWNER-UAT-FREEZE — bounded pre-release queue (v18 frozen)

v18 is frozen for private Owner UAT. Decision:
[issuecomment-7641612228](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7641612228) (supersedes issuecomment-7624091462).
RELEASE_READY=NO. No APK version increment for test or documentation changes
alone; the items below are taken up at the next necessary product build.

At that build:
- [ ] `MainActivity` SAF cleanup must respect both the `deleteDocument` boolean
      return and the `ContentResolver.delete` row count. Test the three cases:
      false, zero, and thrown exception. The current code treats a non-throwing
      call as success, which is not the same thing.
- [ ] Verify API 26–32 compatibility for the diagnostics path.
- [ ] Surface `NativeLogDrain.closeErrors()` through the existing diagnostics
      bundle, so a short log tail is visible without reading code.

Test/build-only (no product behaviour change):
- [x] G05 strict-boolean and explicit negative side-effect/journal assertions.
      `ready_for_submission` must be a JSON boolean; the refusal test asserts
      the recorded state is `failed` with an empty session and that the event
      chain never reached ROUTER_ACCEPTED, SESSION_CREATED or TURN_SUBMITTED.
- [x] `verifyPackagedApk` hashes every entry in `native_inventory`, not only
      the six required assets.
- [x] Bound to the actual build output: the task reads `outputs/apk` and fails
      when no release APK is present, rather than trusting a prior artifact.

Resource (P2, not a reason to rewrite the Runtime):
- [ ] If a longer characterisation is wanted, run a 2–4 hour fixed workload with
      recursive PID ownership, PSS / private dirty, real timestamps, an idle
      period, and per-turn terminal evidence. Rejected runs stay on disk. No
      claim of a leak from RSS alone.
