# OpenPocket Lite
**A lightweight, mobile-first personal AI workspace powered by OpenCode.**

個人優先、手機為主的 AI 工作台。統一個人助理、寫作翻譯、研究分析與工程任務的入口，利用 OpenCode 處理模型服務、Agent loop 與受權工具；OpenPocket 專注於輕量介面、平台適配及任務呈現。

[Product / 產品](#product) · [Platforms / 平台](#platforms) · [Quick start](#quick-start) · [Architecture](#architecture) · [Repository guide](docs/REPOSITORY_GUIDE.md) · [R33 progress](https://github.com/juhjuhx/OpenPocket/issues/1)

> **Private development · Owner test candidate · RELEASE_READY=NO**
>
> R33.7 is Builder-reported; remote source has improved, but migration failure handling, truthful runtime status and artifact provenance remain open. [Current freeze review](docs/review/r33/R33_7_FREEZE_REVIEW.md).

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
| Android ARM64 | Java WebView, embedded Go bridge, OpenCode 2.4.2 with PRoot/Alpine | R33.7 reported (versionCode 9); source closure, independent APK and physical acceptance pending. |
| macOS / Linux / Windows | Go console-hosted browser UI, external authorized OpenCode runtime | Go source builds; cross-build outputs do not prove device execution. |
| iOS | SwiftUI connected remote client | Source only; C1 retired, native build deferred. No IPA/local iOS runtime claimed. |

### Android owner test
R33.7 (Builder report, bytes not received): `OpenPocket-Lite-R33.7-ARM64-OwnerCandidate.apk`, 186,398,846 bytes, versionCode 9, ARM64, Android 8.0+ (API 26), targetSdk 35, private test signer.
```text
SHA256 0cad7ee0c33d333b5bbe6a58743aba58d481bc4bf9860518f80a59edc470aa04
```
R33.7 is not independently artifact-verified. Do not enter real credentials until migration and artifact gates close. Private test only; same-signer update preferred, preserve data and allow 1–2 GB free. [Builder report](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7437173906).

<a id="quick-start"></a>
## Quick start / 開發
Git, Go 1.22+ ([go.mod](go.mod)), Node for syntax checks. Optional Python/Playwright for browser fixtures.

```sh
git clone --branch feat/openpocket-lite-r30 https://github.com/juhjuhx/OpenPocket.git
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

## Next roadmap (proposed)

Android legacy freeze first; R34 Magpie gateway via OpenCode, R35 lightweight native core, R36 iOS native/Connected. iOS Connected source may advance in parallel after freeze. No new capability claimed shipped. [Architecture](docs/architecture/OPENPOCKET_NEXT.md).

## Project navigation
| Entry | Purpose |
| --- | --- |
| [Repository guide](docs/REPOSITORY_GUIDE.md) | Source layout, reading order, historical records and About settings |
| [Product spec](docs/product/PRODUCT_LITE.md) | Lite direction and product boundary |
| [History index](docs/history/README.md) | Archived historical records, not active build inputs |
| [Contract](docs/engineering/CONTRACT.md) · [Decisions](docs/product/DECISIONS.md) | Source contracts and decision history |
| [Mobile](mobile/README.md) | Android and iOS build/test boundaries |
| [Latest R33 review](docs/review/r33/R33_7_FREEZE_REVIEW.md) · [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) | Latest inspected candidate and repair gates |

## Security & licensing
Single-user, local-first. Default loopback; private remote use requires authenticated TLS and a restricted network. PRoot is not a complete sandbox. Do not put credentials in URLs, logs, source or artifacts; do not auto-retry uncertain requests or fall back to paid models. See [release blockers](docs/security/RELEASE_BLOCKERS.md), [third-party notices](docs/security/THIRD_PARTY_NOTICES.md) and [upstream license status](docs/history/legacy-root/UPSTREAM_LICENSE_STATUS.md). Core licensing does not automatically authorize separate upstream mobile code, branding or bundled runtime redistribution.

The repository remains private. Public distribution, physical-device acceptance, live provider acceptance and commercial signing are separate from source tests.

## Current engineering handoff (2026-12-05)
The repeated R33.7 final delivery report names the same APK digest as before. No new product revision or independent APK was received. [R33 freeze](https://github.com/juhjuhx/OpenPocket/issues/1) remains a bounded evidence and repair gate; [R34 Magpie implementation](https://github.com/juhjuhx/OpenPocket/issues/2) is now tracked independently. External acceptance gates do not block isolated development. No Magpie implementation is claimed shipped.

## R34 active development branch
[`feat/openpocket-magpie-r34`](https://github.com/juhjuhx/OpenPocket/tree/feat/openpocket-magpie-r34) is a documentation-only work-order bootstrap, not a shipped Magpie integration. [Start here](docs/engineering/R34_ACTIVE_WORK_ORDER.md). See [Issue #2](https://github.com/juhjuhx/OpenPocket/issues/2) for actual implementation evidence.
