# R33.3 independent review — 2026-12-04
**Owner test candidate with limitations; REQUEST_CHANGES for production; RELEASE_READY=NO.**

Source: e0c8adc44f21addb87ace57a7f9cfb458a340f32, actual tree 9d9ea29983ee5386d63fe9b56358787fd4be5566; APK 186403018 bytes, SHA256 6fbb888f03444ebe786834b9e593c50f47036f7cb36072bba0f544e64e76aa93.

## Independently verified
- Uploaded 14/14 SHA256SUMS entries, four ZIP/APK CRC checks; 304/304 source ZIP blobs equal bundle HEAD; bundle verify/fsck; GitHub HEAD/tree confirmed.
- APK v2 RSA PKCS1 SHA256 signature and content digest verified offline using a local parser, certificate fingerprint 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92, not publisher certification. Binary manifest: versionCode 5, minSdk 26 targetSdk 35, no debuggable/testOnly flags, INTERNET only, exported launcher. 17 native entries + rootfs hashes match manifest/SBOM; all 3 source web assets are present byte-for-byte inside the bridge. Stale JS regression resolved.
- Fresh Go 1.23.2 Linux amd64: 122 tests/subtests PASS, 0 FAIL; vet, build and node syntax exit 0. Android emulator, upgrade and burn-in are Builder-reported, not independently replayed. Raw r33.3 logs absent from supplied review ZIP and tracked source.
- About description and 9 topics confirmed via GitHub; repository remains private and default main unchanged.

## Open findings
| ID | Severity | Evidence / required correction |
| --- | --- | --- |
| RG-333-01 | P0 | server.go:968–1015,1062–1126,455–468: local Provider registry is not an OpenCode config/auth integration. Arbitrary nonempty auth makes configured=true; selected endpoint/model unused by rt.models/chooseTask; /models returns unfiltered existing catalog and converts upstream error into 200 empty. Resolve with pinned runtime native authorization/config and actual catalog mapping; no paid inference, unsupported providers unavailable. |
| RG-333-02 | P0 | server.go:44–50,1222–1272 serializes Auth plaintext into workspace .gate-a1/providers.json, contrary to acceptance REQ09 no key persisted. A 0600 file is not an agent sandbox. Use canonical runtime credential mechanism, no duplicate store; migrate existing entries safely and require owner reauthorization if necessary. POST/DELETE must not report success on persistence failure. Atomic durable state; test failure/restart/revoke/concurrent writers. |
| RG-333-03 | P1 | main.go initializes global provider map only on local branch after private HTTPS branch; newHandler/loadProviders can assign to nil map in private mode. Use handler/runtime-owned initialized state across both modes, test preview/local/private and isolation; no hidden fallback. |
| RG-333-04 | P1 | Go build metadata in shipped bridge: vcs.revision=3e0a25b16493cc8571f26825302691ae06dd8830, vcs.modified=true. Bundle HEAD e0c8adc has actual tree 9d9ea29983ee5386d63fe9b56358787fd4be5566; claimed ac943a3ea5fc36318f4bd4d4706badfd995157ce is parent tree. The two commits differ only in Gradle version; exact web bytes match, but dirty Go build cannot prove exact full source provenance. Build from clean frozen source and record separate delivery commit. |
| RG-333-05 | P1 | Outer SHA256SUMS 14/14 pass; internal handoff hashes disagree for BUILD_INPUTS, RELEASE, source.zip, lite.bundle. INSTALL guide has stale v4 APK hash, recommends uninstall, mislabels API26 as Android5, inadequate initial space. Regenerate from final bytes; update preserving data and realistic disk guidance. |
| RG-333-06 | P1 | 30.2 minute burn-in, 20 cycles, v4→v5 upgrade reported; raw evidence missing, no independent device execution. Supply bounded redacted logs and exact tested APK identity; R32.1→current remains not run. |
| RG-333-07 | P1 | SBOM source pin stale; redistribution obligations still blocked. Complete PRoot/loader and Alpine corresponding source/license inventory or keep release blocked. |
| RG-333-08 | P2 | Builder confirms no file deletion in latest round. Candidate list sums to 2109307264 bytes, not stated 2107306848. Previous issue reports earlier purge; do not double count or infer current free space. Actual reference-aware cleanup and fresh df measurements needed. |
| RG-333-09 | P1 | Product REQ08 attachment remains partial; no live turn. Verify supported transport with fixture or explicit unavailable, do not claim upstream functionality. |

See prior [R3 findings](FOLLOWUP_R3.md). No new product code, public release, CI, main merge or R34 by Reviewer. For private installation test use existing signer update where compatible; do not enter real provider credentials until integration/storage corrected.
