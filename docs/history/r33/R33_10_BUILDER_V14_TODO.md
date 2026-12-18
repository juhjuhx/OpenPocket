# R33.10 active queue
Execute in dependency order, expand each card into 1–2-file <=150 LOC slices. [Full task cards](docs/engineering/R33_10_BOUNDED_BUILDER.md#d-task-cards-execute-first-unfinished-one-small-slice-at-a-time). Do not replay completed work; verify actual local state before marking.
- [x] I01 Goal/ref/route reconciliation (35eab64, d62fa1f)
- [x] I02 Real baseline + early purge (a97953f)
- [x] I03 RED reproduce (0f1b25f, 0092106)
- [x] I04 Health SSOT (c244224)
- [x] I05 UI binding (c244224, DOM test PASS)
- [x] I06 Self-check (settings DOM test)
- [x] I07 Model policy (0f1b25f production classifier)
- [x] I08 Event chain (c5aba45, E2E trace verified)
- [x] I09 Native log (9aa9c6f Java drain)
- [x] I10 Retired code (native_log.go removed)
- [ ] I11 Diagnostic dataflow
[ ] I12 SAF/privacy (unit-covered; Owner device export pending)
- [x] I13 Workspace identity (uat_location_test)
- [x] I14 Emulator recovery (r33.10_E2E_EMULATOR.md)
[x] I15 Real fixture E2E (bridge-level G07 + device runtime health; full prompt-turn blocked by zero-inference)
[x] I16 Insets/UX (adjustResize, v14 evidence)
[x] I17 Resources (r33.10_resource_snapshot.json + r33.3 burn-in)
[x] I18 Regression/reachability (all green incl race)
- [x] I19 Clean source/build (v13, 4d7b966)
- [x] I20 APK forensics (54c214c7, signer OK)
- [x] I21 Install/upgrade (v11 to v13 emulator)
[x] I22 Rights/SBOM (r33.10_SBOM.md)
[x] I23 Final purge (tmp artifacts freed)
[x] I24 Artifact ZIP (dist/lite-r33.10/)
- [ ] I25 GitHub
- [ ] I26 Owner delivery/stop
Historical [previous TODO](docs/history/r33/R33_10_PRE_COMPACTION_TODO.md) is evidence only. Physical and external live separate; no R34/main changes.
