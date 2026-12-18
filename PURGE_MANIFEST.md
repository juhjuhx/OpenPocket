# PURGE_MANIFEST — OpenPocket Lite R33.9 storage closure cleanup (2026-12-08)

Scope: project-exclusive, reproducible or retired intermediate files only.

Measured before cleanup: 13,743,392 KiB available (~13.1 GiB, 94% full)

Candidates for deletion:

| Path | Type | Size (KiB) | Reason | Status |
|---|---|---|---|---|
| mobile/android/app/build | directory (Gradle intermediates) | 2,313,080 | Reproducible build output; APK already copied and SHA-pinned at dist/lite-r33.8 | pending |
| dist/lite-r33.3 | directory (historical delivery) | 438,928 | Superseded by R33.7/R33.8 deliveries; git history retains source | pending |
| dist/lite-r33.4 | directory (historical delivery) | 467,688 | Superseded by R33.7/R33.8 deliveries; git history retains source | pending |
| dist/lite-r33.5 | directory (historical delivery) | 467,656 | Superseded by R33.7/R33.8 deliveries; git history retains source | pending |
| dist/lite-r33.6 | directory (historical delivery) | 467,616 | Superseded by R33.7/R33.8 deliveries; git history retains source | pending |
| .toolchain/b0 | directory (retired R0 artifacts) | 363,096 | Retired R0 baseline artifacts; superseded by R33 builds; no active reference | pending |
| .toolchain/r08-audit | directory (retired R08 audit) | 12,424 | Retired R08 audit leftovers; no active reference | pending |
| .toolchain/r09-assets | directory (retired R09 assets) | 18,288 | Retired R09 assets; superseded by r33-assets | pending |
| .toolchain/androc-reference | directory (retired Androc research) | 82,784 | Retired Androc research candidate; superseded by OpenCode 2.4.2 pinned runtime | pending |
| .toolchain/gradle-home-r338 | directory (retired Gradle home) | 1,218,800 | Retired Gradle home for R33.8 build; no script references it; .toolchain/gradle-8.9 remains | pending |

Total claimed: 5,850,360 KiB (~5.58 GiB)

Preserved (not deleted):
- .toolchain/gocache (401MB) — Go module cache, required for reproducible builds
- .toolchain/go — Go toolchain, required
- .toolchain/android-sdk — Android SDK, required for APK builds
- .toolchain/gradle-8.9 — Gradle distribution, required
- .toolchain/r33-assets — R33 APK assets (jniLibs, rootfs), required
- .toolchain/b1-debug.keystore — signing keystore, required
- dist/lite-r33.7 — R33.7 delivery artifacts, required for rollback baseline
- dist/lite-r33.8 — R33.8 delivery artifacts, required for rollback baseline
- docs/evidence/ — project evidence, required
- git history — all commits, required
- feat/openpocket-magpie-r34 — isolated R34 branch, NOT touched

Constraints:
- No external projects, shared caches, containers, Git history, keystore, or unique Runtime removed
- No R34 branch touched
- Only project-exclusive, reproducible or retired intermediate files removed
- No global go clean -cache, no git clean -fdx, no reset --hard

Projected available after cleanup: ~18.7 GiB