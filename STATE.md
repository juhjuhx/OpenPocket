# OpenPocket — R33.8 Physical-UAT Runtime Hotfix State

> **2026-12-08 17:14 +08:00 (authoritative)**: Owner physical-UAT P0 (send yields no response) ROOT-CAUSED and FIXED. Branch `fix/openpocket-r33-runtime-uat` @ `87de9cb` (pushed). Delivered APK versionCode 11 `r33.8-owner-candidate`, SHA256 `861803b270d1ee4c1034bd4368ec3e0cf8429a92186d7fa1c45fd3ef1f080f78`, same signer `7780da26...bb92` (in-place upgrade, no uninstall). Root cause: Go `filepath.EvalSymlinks` rewrote `/data/user/0/.../workspace` -> `/data/data/.../workspace` sent to OpenCode 2.4.2 session API; `POST /prompt` -> 404 `LocationNotFoundError` -> 502 state:unknown. Fix: `Runtime.APILocation` carries operator path form; canonicalDir normalizes Android aliases; observed layered health in `/pocket/status`. RED/GREEN + full regression PASS. Issue #1 comments 7511669439 + amendment 7512017542 read back. See `docs/evidence/r33.8/ROOT_CAUSE_LOCATION_404.md`, `dist/lite-r33.8/`. PHYSICAL_DEVICE_ACCEPTANCE_PENDING (vivo X200 Pro), LIVE_PROVIDER_VERIFIED=NO, RELEASE_READY=NO. R34 untouched.

---

# OpenPocket — R33.7 Owner Candidate State

> **2026-12-08 terminal sync (authoritative)**: GitHub auth restored; `feat/openpocket-lite-r30` ff-synced from `8cca98d8` to controller docs-only HEAD `9a6fdb7` (local/remote 0 0). [R33_PTC_FINAL_RECONCILIATION.md](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md) read; terminal readback posted and verified on [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7503469261). Builder reports 26/26 local checksums; independent review confirms 24/24 actual delivered manifest, 311/311 source/bundle and 18/18 runtime assets. Corrected 14 REQ/G01–G16 counts; historical artifacts and stash retained. Do not reopen product build, repeat cleanup or start R34.

> **2026-12-08 prior controller checkpoint**: ANDROID_BINARY_FREEZE=R33.7; OWNER_TEST_CANDIDATE_READY_WITH_LIMITATIONS; RELEASE_READY=NO. Independent artifact review complete; current PTC evidence-only gaps in [final reconciliation](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md). No rebuild unless material reproducible defect. Source ZIP and bundle delivery snapshot is `78ebef5`, binary build `dc8a6e7`. R34 has separate experimental source, not activated in this R33 goal. Earlier Builder status below is historical.

## Identity
- PROJECT: OpenPocket Lite
- ROOT: `~/Desktop/OpenPocket`
- BRANCH: `feat/openpocket-lite-r30`
- BUILD HEAD: `dc8a6e7` (R7-11 RG-336 closure; tree `9255688e`)
- SOLE BUILDER: DSH · CONTROLLER/REVIEWER: ChatGPT
- RUNTIME: OpenCode 2.4.2 (embedded, ARM64) · MODE: RESUME_EXISTING
- R34 not activated by this goal; separate experimental branch exists (untouched)

## Phase
- **R33.7 owner candidate rebuilt and delivered.** Source review findings RG-336-01…06 closed; provenance failure (APK vs dist source mismatch) repaired by rebuilding APK, desktop binary, source.zip and bundle at one HEAD.
- Status: `R33_7_OWNER_CANDIDATE_READY` / `INDEPENDENT_ARTIFACT_REVIEW_COMPLETE_WITH_LIMITATIONS` / `RELEASE_READY=NO`.

## Product artifact (dist/lite-r33.7/)
- `OpenPocket-Lite-R33.7-ARM64-OwnerCandidate.apk` — SHA256 `e13f2f8ab04d0cfbb85f9ad00885a8a23577990ee0ee6cc3dd8cb4c57cddd6ee`, 183,846,342 B, versionCode **10**, versionName `r33.7-owner-candidate`, minSdk 26 / targetSdk 35, arm64-v8a, debuggable=false, INTERNET only, apksigner v2, signer cert SHA256 `7780da26…4bb92`.
- `openpocket-desktop-darwin-arm64` — `9ca7e654…48b59`, 6,584,882 B.
- `source.zip` (git archive at build HEAD), `lite.bundle` (full history, verified), `SHA256SUMS`, `BUILD_INPUTS.json`, `APK_RUNTIME_MANIFEST.json` (18 entries/339,661,432 B), `SBOM.json`, `R33_ACCEPTANCE.md`, `R33_GATE_MATRIX.md`, `R33_STORAGE_REPORT.md`, `RELEASE.txt`, `R33_REVIEW_HANDOFF.md`, `lite-review-delivery.zip`.

## RG-336 closure (commit dc8a6e7)
- **01** credential migration fail-closed: raw-byte proof secret/`auth` key removed; save/rename failure → status `failed`, provider endpoints 503, plaintext retained; retry succeeds.
- **02** startup order: single provider map init before both modes; duplicate reset in `main.go` removed; single-mutex test.
- **03** `/{id}/models` filters provider **and** model; handler tests cover selected pair, same model ID across two providers, no legacy record → 404, catalog unavailable → 503, empty catalog.
- **04** settings honest: `runtime_configured` (config only) vs `runtime_authenticated` (real `GET /api/model` probe), `catalog_model_count`, `catalog_available`, `runtime_status_detail`; 401/offline/empty negative tests.
- **05** artifact/source identity: APK + source.zip + BUILD_INPUTS at one HEAD; embedded bridge SHA verified against disk/manifest.
- **06** handler-level regression coverage in `a4_provider_test.go`.

## Verification (fresh)
- `go test -count=1 ./...` PASS — **113 tests**, `ok openpocket`.
- `go vet ./...` clean; `go build -trimpath` OK; `node --check web/app.js` OK.
- `apksigner verify` v2 PASS; aapt versionCode 10.
- In-place upgrade R33.6 (v8) → R33.7 (v10), same signer: PASS, app data preserved.
- 30-minute emulator burn-in on `OpenPocket_R33_6` (Android 15 / API 35, arm64): 31 samples / 1856 s / 0 DEAD; app RSS 79,818→81,389 kB, OpenCode RSS 237,924–249,724 kB, runtime 3 processes throughout. See `docs/evidence/r33.7/burnin-r337-v10.log`.
- No live model turn (zero budget / no credential): `LIVE_PROVIDER_VERIFIED=NO`.
- Emulator only; no physical device.

## External gates (unchanged, not self-unlocked)
- `PROVIDER_BLOCKED` — no authorized zero-cost credential for a live model turn.
- `DEVICE_BLOCKED` — no authorized physical Android device.
- `IOS_BUILD_DEFERRED_BY_OWNER` — no Xcode.
- `THIRD_PARTY_REDISTRIBUTION_BLOCKED` — PRoot/Alpine/OpenCode redistribution pending Owner.
- Production signing / store release not authorized; debug keystore only.
- `RELEASE_READY=NO`; public release, main push, force push, Actions dispatch prohibited.

## Storage
- Cleanup reclaimed 1,411,628 KiB (app/build 1.1 GB, superseded archive 228 MB, retired experiment leftovers). Go GOCACHE/toolchains/release artifacts preserved. Details: `dist/lite-r33.7/R33_STORAGE_REPORT.md`.

## Next
1. Independent reviewer re-reads APK/source/bundle hashes and RG-336 evidence (Issue #1).
2. Owner installs same-signer APK; external gates only Owner can unlock.
3. Do not start R34.
