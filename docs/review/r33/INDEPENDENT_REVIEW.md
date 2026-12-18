# R33 independent review — REQUEST_CHANGES

Reviewed 2026-12-03, uploaded lite-r33.zip SHA256 22822c10d60bb6db9a3a0a8b2394ce4c602d3caab21fdcd13604c69a44c85c54.
Bundle source 2df345b828f3d470de0906dc5efdfb15c94e3fd7, actual tree de21a1cefd2b70a5b2875c5d81081be08eb00ccf. Remote feature c998d2a1bc2af5197727e54ebdb4f0c10f6b30fb adds STATE.md only. Artifact SHA256 74eac6e1ed402f44e03586e1a44328f4fd2db5a890ac5419cbab21ffd522754f.

## Independent checks
Outer and nested ZIP CRC pass; 9/9 declared SHA256 files match (acceptance JSON itself is omitted from the manifest); bundle complete history/fsck pass; 299/299 source ZIP blobs match restored tree. Fresh isolated nonroot Go tests: 121 tests/subtests pass, 0 fail; Go vet and Node syntax pass; Linux build with -buildvcs=false passes (default VCS stamping blocked by sandbox ownership). Offline binary Android manifest: package app.openpocket.client, version 3, SDK 26/35, no debuggable flag, INTERNET only, Launcher exported=true. Offline v2 RSA-SHA256 signature and APK chunk digest verified; signer SHA256 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92, subject OpenPocket Debug. This is a test identity, not a commercial signing gate. No Android emulator or live provider execution by Reviewer.

## Open findings
| ID | Severity | Evidence and required repair |
| --- | --- | --- |
| RG-33-01 | P0 | APK bridge SHA 4fa324fa…c584 is unchanged; exact 23,673-byte R32.1 web/app.js is embedded, current 25,016-byte app.js is absent; GET /pocket/settings is absent. Fresh bridge and final APK identity must match current source. |
| RG-33-02 | P0 | web/app.js renderProviderSettings/openProviderSettings has status-only dialog and Close; server.go GET /pocket/settings equates runtime auth with Provider configuration. Implement actual upstream-supported configure/revoke/onboarding and honest status with fixture tests and real zero-inference probes. |
| RG-33-03 | P1 | Manifest gives incorrect PRoot/loader hashes and zstd placeholder; OpenCode path is wrong. Actual PRoot 68f1280728dd5e108f59c1a878f97b176e85e00e197ec0e68a5a47b0b0016b2e; loader 1da54355333cca3fb6ee10e3b82a24df24fb230c99241ce83809bf9e240609b5; zstd 60bd321b8e0f119389b2819556c796bfef153b63b54ec1ca34aa4f95a64dddec. OpenCode path lib/arm64-v8a/libopencode2_bin.so. Generate manifest from bytes; verify against independent provenance, not merely self-generated lock. |
| RG-33-04 | P1 | Launcher exported=true despite empty exportedComponents report. RELEASE/acceptance tree bbeafd73… differs from actual source tree; build lock tree stale; RELEASE has to-be-computed values. Generate source/build/artifact/remote receipt with distinct source and docs commits. |
| RG-33-05 | P1 | Live attachment branch rejects files until removed; preview or text citation is not upstream file transport. Actual 4 presets are writing/document/work/research, not 4 independently verified assistant roles. Verify capability gates and real interaction. |
| RG-33-06 | P1 | Acceptance entries count 9 PASS/5 PARTIAL/1 DEFERRED, summary says 7/5/1 and total 15. Keep original 14 REQs plus delivery separately. Issue 36/36 conflicts with upgrade NOT_RUN and missing gates; shell expansion left SHA fields blank. |
| RG-33-07 | P1 | 20 start-stop cycles reported, no full 30-minute measurement evidence; browser E2E not run per acceptance. Physical-device/upgrade/live tests remain unverified. |
| RG-33-08 | P1 | APK uncompressed total 344,604,862 bytes (native 296,558,643 B) before expanded rootfs; 200 MB installation guidance insufficient. Same test keystore identity configured in source; upgrade signer must be verified, never casually recommend uninstall or promise preserved app data. |
| RG-33-09 | P1 | Runtime redistribution obligations unresolved. APK includes 17 native entries including 2 small non-ELF files; verify origin/function/license for all, not just five main assets. |
| RG-33-10 | P2 | Included storage JSON describes R32 only; no R33 initial/final free bytes. Historical 2,523,228,160 bytes not a new R33 gain. Verify actual local cleanup, preserve required runtime and recovery. |
| RG-33-11 | P2 | README/mobile docs and root history not fully consolidated. The current documentation refresh fixes navigation and presentation; DSH must reconcile historical files and links without changing active code paths. |

## Gate
OWNER_TEST_CANDIDATE_WITH_LIMITATIONS / REQUEST_CHANGES / RELEASE_READY=NO. Correctable P0/P1 issues must be resolved on the current feature branch. No live inference, physical install, public release, main push, force push or CI dispatch authorized by this review. Use fresh evidence and correct private APK delivery, then independent re-review.
