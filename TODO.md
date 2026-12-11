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
- [ ] D09 actual final purge, net df
- [ ] D10 GitHub and real APK/ZIP delivery
OWNER_TEST_CANDIDATE_READY (local gates) / PHYSICAL_DEVICE_ACCEPTANCE_PENDING / LIVE_PROVIDER_VERIFIED=NO / RELEASE_READY=NO.
Open: on-device SAF share UI by Owner; Owner physical install; live provider acceptance. 
