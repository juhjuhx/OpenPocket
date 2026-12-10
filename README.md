# OpenPocket Lite
**A lightweight, mobile-first personal AI workspace powered by OpenCode.**

個人優先、手機為主的 AI 工作台。統一個人助理、寫作翻譯、研究分析與工程任務的入口，利用 OpenCode 處理模型服務、Agent loop 與受權工具；OpenPocket 專注於輕量介面、平台適配及任務呈現。

[Product / 產品](#product) · [Platforms / 平台](#platforms) · [Quick start](#quick-start) · [Architecture](#architecture) · [Repository guide](docs/REPOSITORY_GUIDE.md) · [R33 progress](https://github.com/juhjuhx/OpenPocket/issues/1)

> **Low-context Builder recovery:** [Fresh-session resume](RESUME.md) · [Bounded execution contract](docs/engineering/R33_10_BOUNDED_BUILDER.md). DSH/Magpie is the development transport, not the Android product Runtime. Do not import old conversation/attachments into a new Builder session.

> **Engineering continuation:** [Canonical resume](RESUME.md) · [Active queue](TODO.md). R33.8 receipts are historical; continue R33.10 integration from the actual current hotfix ref. No R33.10 APK has been verified or announced by this controller.

> **Current Android: R33.9 private owner diagnostic candidate (v12), REQUEST_CHANGES.** Builder reports APK SHA256 `701b69d66c053689bcd754aa8e3c7162852da6e9fce1c5bfd35c8687ec772f50`, 183,900,034 bytes, same private signer. Remote source at `01964f6` independently reviewed; binary bytes, fresh tests, physical device, live provider, and complete fixture E2E not independently verified. [R33.9 source review](docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md) identifies UI readiness/settings blockers, unwired event/log helpers and incomplete SAF export. RELEASE_READY=NO. R33.8 and R33.7 below are historical candidates.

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
| Android ARM64 | Java WebView, embedded Go bridge, OpenCode 2.4.2 with PRoot/Alpine | R33.9 reported diagnostic candidate (v12); R33.8/v11 and R33.7/v10 rollback baselines; Builder emulator upgrade + burn-in evidence received; independent artifact verification complete, physical acceptance pending. |
| macOS / Linux / Windows | Go console-hosted browser UI, external authorized OpenCode runtime | Go source builds; cross-build outputs do not prove device execution. |
| iOS | SwiftUI connected remote client | Source only; C1 retired, native build deferred. No IPA/local iOS runtime claimed. |

### Android owner test
R33.9 v12 is Builder-reported only. Obtain APK from the Builder's file delivery, not from a tracked GitHub path. Same-signer upgrade is expected; do not uninstall. Current source review above supersedes earlier acceptance. Settings and submit are still blocked in reviewed source. No public distribution.

Historical R33.8 candidate: `OpenPocket-Lite-R33.8-ARM64-OwnerCandidate.apk`, 183,899,802 bytes, versionCode 11; same signer, upgrade without uninstall. Settings → Runtime 診斷 → 匯出 ZIP (device validation pending). See current review above. Historical R33.7 identity follows.

R33.7 (built at HEAD `dc8a6e7`): `OpenPocket-Lite-R33.7-ARM64-OwnerCandidate.apk`, 183,846,342 bytes, versionCode 10, versionName `r33.7-owner-candidate`, ARM64, Android 8.0+ (API 26), targetSdk 35, private test signer.
```text
SHA256 e13f2f8ab04d0cfbb85f9ad00885a8a23577990ee0ee6cc3dd8cb4c57cddd6ee
```
Arbitrary BYOK registration/revocation is disabled; OpenCode owns runtime provider configuration. Builder emulator upgrade and 30-minute burn-in evidence received; independent artifact verification and Go binary reproduction complete. Local delivery directory is `dist/lite-r33.7/` (not a tracked GitHub download). Private test only, same-signer upgrade, preserve data and allow 1–2 GB free. Resource/physical/live/license/signing limitations in [review](docs/review/r33/R33_7_INDEPENDENT_ARTIFACT_REVIEW.md). RELEASE_READY=NO.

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
See [2026-12-08 reconciliation](docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md) for the frozen APK, remaining evidence and owner-only gates. No new R33 build unless a material defect is reproduced. Latest terminal delta and local authentication blocker are recorded in the reconciliation and Issue #1.

## Branch and roadmap
R33.7 Android freeze: `78ebef5` (product build `dc8a6e7`); later documentation commits do not alter this binary. Separate `feat/openpocket-magpie-r34` exists and contains experimental source; it is not merged or released. iOS Connected Shell / Web App and optional Magpie Gateway remain post-Android acceptance work. See [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) for freeze status.
