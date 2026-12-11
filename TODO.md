# R33.10 final delta queue
[Review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) · [Do/Run/Verify](docs/engineering/R33_10_FINAL_DELTA.md) · [Prior Builder checklist](docs/history/r33/R33_10_BUILDER_V14_TODO.md). Keep verified v14 gates; do not rerun historical goal wholesale.
- [x] M00 external-volume migration (Builder reported, remote receipt confirmed; [receipt](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7593157340))
- [~] M00V exFAT verified incomplete; [APFS AVD recovery and artifact gate](docs/engineering/R33_10_APFS_FINAL_GATE.md) mandatory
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
      by the product. It is preserved as `resource30-interrupted.tsv` with
      `resource30-interruption.txt`; a replacement run is in progress.
- [x] ALPHA/BETA are recorded as v16 evidence; v18 has its own turn records.

TASK C — packaging:
- [x] `dist/lite-r33.10-v18/`: APK, `BUILD_INPUTS.json`, `APK_RUNTIME_MANIFEST.json`
      (24 entries, 17 native, per-entry SHA-256), `SBOM.json`, `RELEASE.txt`,
      guides, `evidence/`.
- [ ] source.zip / lite.bundle / lite-review-delivery.zip / SHA256SUMS / detached
      archive digest.
- [ ] STATE/RESUME reconciliation, push `fix/openpocket-r33-runtime-uat`, remote
      read-back, Issue #1 update.

- [ ] Owner physical-device acceptance (PHYSICAL_DEVICE_INSTALL_BY_DSH=FALSE)
- [ ] Live provider verification (LIVE_PROVIDER_VERIFIED=NO)
