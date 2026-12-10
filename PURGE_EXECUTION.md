# PURGE_EXECUTION — OpenPocket Lite R33.9 storage closure cleanup execution record (2026-12-08)

Executed operations (single-writer, exact paths):

1. rm -rf mobile/android/app/build — Gradle intermediates (2,313,080 KiB claimed). APK already copied and SHA-pinned at dist/lite-r33.8; fully reproducible via Gradle assembleRelease. Status: deleted OK.
2. rm -rf dist/lite-r33.3 — Historical R33.3 delivery (438,928 KiB claimed). Superseded by R33.7/R33.8 deliveries; git history retains source. Status: deleted OK.
3. rm -rf dist/lite-r33.4 — Historical R33.4 delivery (467,688 KiB claimed). Superseded by R33.7/R33.8 deliveries; git history retains source. Status: deleted OK.
4. rm -rf dist/lite-r33.5 — Historical R33.5 delivery (467,656 KiB claimed). Superseded by R33.7/R33.8 deliveries; git history retains source. Status: deleted OK.
5. rm -rf dist/lite-r33.6 — Historical R33.6 delivery (467,616 KiB claimed). Superseded by R33.7/R33.8 deliveries; git history retains source. Status: deleted OK.
6. rm -rf .toolchain/b0 — Retired R0 baseline artifacts (363,096 KiB claimed). Superseded by R33 builds; no active reference. Status: deleted OK.
7. rm -rf .toolchain/r08-audit — Retired R08 audit leftovers (12,424 KiB claimed). No active reference. Status: deleted OK.
8. rm -rf .toolchain/r09-assets — Retired R09 assets (18,288 KiB claimed). Superseded by r33-assets. Status: deleted OK.
9. rm -rf .toolchain/androc-reference — Retired Androc research candidate (82,784 KiB claimed). Superseded by OpenCode 2.4.2 pinned runtime. Status: deleted OK.
10. rm -rf .toolchain/gradle-home-r338 — Retired Gradle home for R33.8 build (1,218,800 KiB claimed). No script references it; .toolchain/gradle-8.9 remains. Status: deleted OK.

Outcome:
- All 10 removals completed successfully; no failures.
- Only project-exclusive, reproducible or retired intermediate files removed.
- Preserved: .toolchain/gocache (401MB), .toolchain/go, .toolchain/android-sdk, .toolchain/gradle-8.9, .toolchain/r33-assets, .toolchain/b1-debug.keystore, dist/lite-r33.7, dist/lite-r33.8, docs/evidence/, git history, feat/openpocket-magpie-r34 branch.
- feat/openpocket-magpie-r34 NOT touched (remains at a82096277a837254e4d8bdeff2da800e2286c459).

Disk measured before cleanup: 13,743,392 KiB available (~13.1 GiB, 94% full)
Disk measured after cleanup: 16,667,204 KiB available (~15.9 GiB, 93% full)
Net reclaimed: 2,923,812 KiB (~2.78 GiB)

Note: APFS on macOS may not immediately reflect all freed bytes due to snapshot/local Time Machine retention. Measured via df (actual filesystem available bytes). No external mount / UUID / copy step needed: no approved external destination exists for this run.