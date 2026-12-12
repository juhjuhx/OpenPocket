# OpenPocket Lite
**A lightweight, mobile-first personal AI workspace powered by OpenCode.**

個人優先、手機為主的 AI 工作台。統一個人助理、寫作翻譯、研究分析與工程任務的入口，利用 OpenCode 處理模型服務、Agent loop 與受權工具；OpenPocket 專注於輕量介面、平台適配及任務呈現。

[Product / 產品](#product) · [Platforms / 平台](#platforms) · [Quick start](#quick-start) · [Architecture](#architecture) · [Repository guide](docs/REPOSITORY_GUIDE.md) · [R33 progress](https://github.com/juhjuhx/OpenPocket/issues/1)

> **Current closure gate (2026-12-11):** [APFS AVD recovery and full APK gate](docs/engineering/R33_10_APFS_FINAL_GATE.md). v17 is the current candidate: 183,909,374-byte ARM64 release APK, 24 entries / 17 native + rootfs, same signer. Controller defects F06–F12 are closed (cold-start readiness, native SAF export, strict G05 regression, native log drain, health classification, gradle asset enforcement, delivery integrity + settings render). Android WebView→bridge→pinned OpenCode 2.4.2→loopback fixture full turns pass on the emulator, SAF export verified, 20/20 lifecycle. Physical device, live provider and public release remain open. RELEASE_READY=NO.

> **Low-context Builder recovery:** [Fresh-session resume](RESUME.md) · [Bounded execution contract](docs/engineering/R33_10_BOUNDED_BUILDER.md). DSH/Magpie is the development transport, not the Android product Runtime. Do not import old conversation/attachments into a new Builder session.

> **Current Android: R33.10 v17 private Owner test candidate.** 183,909,374 bytes, APK SHA256 `3c7b6778823859dc98b75417fee09f469ea92ebd3e7fbc21fbb2b6aa1021d55c`, versionCode 17, same signer `7780da26…bb92` (APK Signature Scheme v2). v15 (`ba9b657d…f0194`) remains the verified rollback. Verified locally on v17: upgrade install v15→v17 with data preserved, runtime processes (PRoot/OpenCode 4096/bridge 8787), catalog 84 models with 11 zero-price eligible, `ready_for_submission=true`, three distinct turns returning assistant replies through the loopback fixture provider (two driven over the bridge, one submitted from the WebView UI), a real SAF export whose pulled bytes match the verified archive (6 entries, CRC clean, manifest 5/5), 20/20 lifecycle cycles (mean 12.8 s, 0 leftover), and Go vet/test plus 17 Android JVM tests. Physical device and live provider remain open; [v14 review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) · [final delta](docs/engineering/R33_10_FINAL_DELTA.md) · [active queue](TODO.md). RELEASE_READY=NO.

> R33.9 v12 is historical. [R33.9 review](docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md).

> **Historical Android: R33.8 private diagnostic candidate (v11), REQUEST_CHANGES.** Build `ef4e88b`, APK SHA256 `08bd45e82d440df8c2a4e0d46d13c9ea6e7caabe04b9b59b6d31709d528c46cb`. Same test signer; 20/20 supplied checksums, 339/339 source files, v2 signature and 155 independent Go test/subtest passes verified. Emulator A/B admission evidence supports the workspace-path fix; full real Runtime E2E, device SAF export, physical UI and live provider acceptance remain unverified. [R33.8 independent review](docs/review/r33/R33_8_INDEPENDENT_REVIEW.md). R33.7 below is the historical rollback baseline; R34 is isolated. RELEASE_READY=NO.

> **Private development · Owner test candidate · RELEASE_READY=NO**
>
> R33.7 Android owner-test candidate: actual APK, all 18 runtime hashes, v2 signature and both independently reproduced Go binaries verified. PTC terminal sync restored and verified on GitHub. Independent supplement reconciliation: 24/24 actual supplied manifest rows matched, source/bundle 311/311; Builder reports 26/26 for a different local manifest. See [terminal reconciliation](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md). Physical device, live model authorization and public release remain pending. See [independent artifact review](docs/review/r33/R33_7_INDEPENDENT_ARTIFACT_REVIEW.md) and [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1).

<a id="product"></a>
## Product / 產品
| Intended workspace | Purpose |
| --- | --- |
| Personal assistant | Everyday questions, summaries and personal work |
| Writing & translation | Draft, revise, translate and organize text |
| Research & analysis | Research and synthesis when the service supports search |
| Engineering & tasks | Sessions, task events and explicitly authorized tools |

These are intended service categories; navigation tabs and live capability acceptance are distinct. Current UI includes writing, document, work and research presets plus conversation/task/file/tool/settings views. OpenCode owns inference, provider management, tool execution and context handling. No second agent engine. Unknown prices are not free, and unknown capabilities must not be presented as supported.

<a id="platforms"></a>
## Platforms / 平台
| Platform | Design | Current status |
| --- | --- | --- |
| Android ARM64 | Java WebView, embedded Go bridge, OpenCode 2.4.2 with PRoot/Alpine | R33.10 v17 full-runtime release APK (17 native entries + rootfs); bridge→pinned OpenCode→loopback fixture turns verified on emulator, SAF export verified, 20/20 lifecycle; v15 preserved as rollback; physical/live acceptance pending. |
| macOS / Linux / Windows | Go console-hosted browser UI, external authorized OpenCode runtime | Go source builds; cross-build outputs do not prove device execution. |
| iOS | SwiftUI connected remote client | Source only; C1 retired, native build deferred. No IPA/local iOS runtime claimed. |

### Android owner test
R33.10 v17: `OpenPocket-Lite-R33.10-ARM64-v17.apk` (SHA256 `3c7b6778…d55c`, versionCode 17); v15 `OpenPocket-Lite-R33.10-ARM64-Final.apk` (SHA256 `ba9b657d…f0194`, versionCode 15) is the verified rollback. Obtain actual APK via private Builder/Owner delivery, not a tracked GitHub path. v14 `OpenPocket-Lite-R33.10-ARM64-OwnerCandidate.apk` remains the rollback. Android 8.0+ ARM64, same Owner test certificate, use `adb install -r` and preserve data. Allow 1–2GB free. UI readiness is not proof of a completed turn. Tests made zero external model requests; the on-device OpenCode runtime may use explicitly authorized external model services during real use. Do not enter sensitive prompts/credentials before privacy and live acceptance. Export and physical keyboard/cutout remain UAT gates. [Current review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md). Historical R33.7/v10, R33.8/v11, R33.9/v12 are not current release candidates.

<a id="quick-start"></a>
## Quick start / 開發
Git, Go 1.22+ ([go.mod](go.mod)), Node for syntax checks. Optional Python/Playwright for browser fixtures.

```sh
git clone --branch fix/openpocket-r33-runtime-uat https://github.com/juhjuhx/OpenPocket.git
cd OpenPocket
go run .
```

Select the intended reviewed branch/revision before building. Open http://127.0.0.1:8787 for the default preview. Live work requires an explicitly authorized, compatible OpenCode runtime, isolated workspace and cost/capability checks.

```sh
sh scripts/verify.sh
sh scripts/build.sh
```

Desktop builds are under `dist/`. Android build inputs, native platform details and restrictions are in [mobile/README.md](mobile/README.md). Runtime sources and license records: [runtime lock](docs/security/RUNTIME_LOCK.json), [SBOM](docs/security/SBOM.json), [third-party notices](docs/security/THIRD_PARTY_NOTICES.md). No fresh private runtime assets or keys are distributed via this documentation.

<a id="architecture"></a>
## Architecture / 技術架構
```mermaid
flowchart TD
  W[Shared HTML CSS JS workspace] --> H[Go HTTP bridge]
  H --> R[Thin router and policy]
  H --> J[Task and session journal]
  R --> O[OpenCode Runtime]
  O --> P[Authorized model services and tools]
  A[Android Java host] --> W
  A --> O
  I[iOS connected client] -. private HTTPS .-> W
```
| Layer | Technology | Responsibility |
| --- | --- | --- |
| Presentation | Vanilla HTML/CSS/JS, Java WebView, SwiftUI | UI and platform adaptation |
| Domain | Go router, policy and journal | Capability selection, task state and access policy |
| Communication | Go net/http, runtime adapter | Requests, authentication, event coordination |
| Runtime | OpenCode 2.4.2, PRoot/Alpine musl on Android | Agent execution and provider services |

This diagram describes the architecture at the source level. Exact binary-to-source identity is a separate gate. [Architecture history](docs/architecture/ARCHITECTURE.md) and [contract](docs/engineering/CONTRACT.md) retain earlier decisions; superseded claims are not current acceptance.

## Project navigation
| Entry | Purpose |
| --- | --- |
| [Repository guide](docs/REPOSITORY_GUIDE.md) | Source layout, reading order, historical records and About settings |
| [Product spec](docs/product/PRODUCT_LITE.md) | Lite direction and product boundary |
| [History index](docs/history/README.md) | Archived historical records, not active build inputs |
| [Contract](docs/engineering/CONTRACT.md) · [Decisions](docs/product/DECISIONS.md) | Source contracts and decision history |
| [Mobile](mobile/README.md) | Android and iOS build/test boundaries |
| [R33.7 independent review](docs/review/r33/R33_7_INDEPENDENT_ARTIFACT_REVIEW.md) · [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) | Delivered candidate and repair evidence |

## Security & licensing
Single-user, local-first. Default loopback; private remote use requires authenticated TLS and a restricted network. PRoot is not a complete sandbox. Do not put credentials in URLs, logs, source or artifacts; do not auto-retry uncertain requests or fall back to paid models. See [release blockers](docs/security/RELEASE_BLOCKERS.md), [third-party notices](docs/security/THIRD_PARTY_NOTICES.md) and [upstream license status](docs/history/legacy-root/UPSTREAM_LICENSE_STATUS.md). Core licensing does not automatically authorize separate upstream mobile code, branding or bundled runtime redistribution.

The repository remains private. Public distribution, physical-device acceptance, live provider acceptance and commercial signing are separate from source tests.

## PTC final closure
See [current v14 review](docs/review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) and [final delta](docs/engineering/R33_10_FINAL_DELTA.md). Historical [2026-12-08 reconciliation](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md) retained; no rebuild solely for documentation or sync. R34 remains separate.

## Branch and roadmap
R33.7 Android freeze: `78ebef5` (product build `dc8a6e7`); later documentation commits do not alter this binary. Separate `feat/openpocket-magpie-r34` exists and contains experimental source; it is not merged or released. iOS Connected Shell / Web App and optional Magpie Gateway remain post-Android acceptance work. See [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) for freeze status.
