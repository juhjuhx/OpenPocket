# OpenPocket Lite

**A lightweight, mobile-first personal AI workspace powered by OpenCode.**

輕量、個人優先的 AI 工作台。以手機為主要使用場景，將個人助理、寫作與翻譯、研究與分析、工程任務收斂至同一個操作介面，沿用 OpenCode 的模型服務與 Agent Runtime。

[產品定位](#product) · [平台與狀態](#platforms) · [快速開始](#quick-start) · [架構](#architecture) · [文件索引](docs/REPOSITORY_GUIDE.md) · [R33 工程進度](https://github.com/juhjuhx/OpenPocket/issues/1)

> **Private development · Owner test candidate · Not a public release**
>
> Repository source and local delivery artifacts are not yet fully synchronized. The R33 issue is the live progress record. The prior R32.1 APK was independently inspected, but physical-device acceptance, real provider turns and production signing remain separate gates. Do not infer release readiness from this README.

<a id="product"></a>
## Product / 產品

| Workspace | Intended workflow |
| --- | --- |
| Personal assistant | Daily questions, summaries and personal tasks |
| Writing & translation | Draft, revise, translate and organize text |
| Research & analysis | Research and synthesis when the configured service actually supports search |
| Engineering & tasks | Work with sessions, task events and permitted tools |

OpenPocket owns the interface, platform adaptation, thin routing, task presentation and necessary local state. OpenCode owns inference, provider integration, context management and tool execution. There is no second Agent engine. A service or capability that is unavailable must be presented honestly; unknown cost does not imply free usage. These four workspaces describe the intended product scope, not a claim that every live workflow has passed acceptance.

<a id="platforms"></a>
## Platforms / 平台

| Platform | Deployment | Current evidence |
| --- | --- | --- |
| Android ARM64 | Java WebView + on-device Go bridge + pinned OpenCode 2.4.2 under PRoot | R32.1 local APK contains the runtime; emulator startup reported; physical phone acceptance pending. R33 production candidate in progress. |
| macOS / Linux / Windows | Go console-hosted browser workspace; external authorized runtime for live requests | Source build path exists. Cross-compilation is not device execution verification. |
| iOS | Thin SwiftUI connected client target | Native build deferred; no signed IPA or local iOS runtime claimed. Historical C1 source in the remote baseline is superseded as the product direction. |

### Android owner testing

The previous R32.1 owner test artifact is `OpenPocket-Lite-R32.1-ARM64-OwnerTest.apk` (195,728,308 bytes, ARM64, test-signed; independently identified as debuggable). It is a private engineering test candidate, not a release. Its SHA-256 is:

```text
b2e971c1294fad9000b729e38311bce7e2ddb3f6f9972aa443c29bf85d0588d1
```

No APK is hosted by this documentation branch. See [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) for the current delivery location, signature and acceptance evidence. Use only the verified owner delivery. Back up existing app data before considering any incompatible-signature uninstall. The R33 gate includes a working provider setup, corrected runtime hashes, a signed non-debuggable APK, clean installation, upgrade testing and resource measurements.

<a id="quick-start"></a>
## Quick start / 開發者快速開始

Requirements: Git, Go 1.22+ (see [go.mod](go.mod)), Node.js for JavaScript syntax checks; optional Python/Playwright for existing browser fixtures. Android also requires the pinned runtime inputs, JDK 17, Android SDK 35 and the checked-in Gradle wrapper.

```sh
git clone https://github.com/juhjuhx/OpenPocket.git
cd OpenPocket
go run .
```

Open `http://127.0.0.1:8787`. The default preview is not a live model service; configure an authorized OpenCode runtime only after checking the exact version, workspace restrictions, provider credentials and costs. Keep secrets out of Git.

```sh
sh scripts/verify.sh
sh scripts/build.sh
```

The build script creates desktop executables under `dist/`. Android packaging requires the runtime assets documented in [RUNTIME_LOCK.json](RUNTIME_LOCK.json) and [mobile/android/](mobile/android/). Running Gradle alone does not prove a complete installable APK. For current Android build inputs and owner-test instructions, use the matching R33 delivery evidence rather than historical build commands.

<a id="architecture"></a>
## Architecture / 技術架構

```mermaid
flowchart TD
  U[Mobile-first workspace] --> P[Vanilla HTML CSS JS]
  P --> B[Go HTTP bridge]
  B --> R[Thin capability and cost router]
  B --> J[Session and task journal]
  R --> O[OpenCode Runtime]
  O --> M[Authorized model services and tools]
  A[Android Java host] --> P
  A --> O
  I[iOS connected target] -. private HTTPS .-> P
```

| Layer | Technology | Responsibility |
| --- | --- | --- |
| Presentation | HTML / CSS / JavaScript, Android Java WebView, iOS SwiftUI | Workspaces, conversations, tasks and platform interaction |
| Domain | Go | Capability-aware routing, session coordination, journal and policy |
| Transport | Go standard library HTTP, pinned runtime API | Requests, events, authentication and runtime adapter |
| Runtime | OpenCode 2.4.2, Android PRoot / Alpine musl | Agent loop, model access and authorized tools |

This is the intended Lite architecture. Platform acceptance and older source divergence are tracked separately. See [repository guide](docs/REPOSITORY_GUIDE.md) for exact source paths and historical material.

<a id="status"></a>
## Development & release status / 開發狀態

- **R29 remote baseline:** existing implementation and historical evidence on the default branch.
- **R30–R32.1:** local engineering and standalone Android delivery, awaiting complete source synchronization.
- **R33:** active production-candidate closure. Follow [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) rather than outdated milestone prose.

Release gates: verifiable runtime provenance and manifest, functional provider onboarding, signed production configuration, core regression, clean installation and upgrade, resource tests, licensing, physical-device acceptance and independent review. `RELEASE_READY=NO`.

## Repository / 專案導航

| Entry | Purpose |
| --- | --- |
| [Repository guide](docs/REPOSITORY_GUIDE.md) | Source map, reading order, historical records and About metadata |
| [PRODUCT_LITE.md](PRODUCT_LITE.md) | Historical R24 Lite direction/spec; consult R33 for superseding decisions |
| [CONTRACT.md](CONTRACT.md) · [DECISIONS.md](DECISIONS.md) | Existing contracts and decision history |
| [web/](web/) · [mobile/](mobile/) | Shared UI and platform hosts |
| [scripts/](scripts/) · [tests/](tests/) | Build and test entry points |
| [R33 Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) | Current engineering progress and unresolved gates |

## Security, privacy & licensing

The intended deployment is single-user and local-first. Keep the default bridge on loopback; any connected mode requires a restricted private network, verified TLS and explicit authorization. Never expose a credential or private workspace in a repository, log or delivery archive. PRoot does not provide a complete security sandbox. Unknown prices and capabilities must fail honestly; do not silently retry uncertain requests or fall back to paid models.

See [third-party notices](THIRD_PARTY_NOTICES.md), [runtime lock](RUNTIME_LOCK.json) and [upstream license status](UPSTREAM_LICENSE_STATUS.md). OpenCode Core licensing does not automatically authorize reuse of separate mobile application code, assets or branding. No new project-wide license or public distribution rights are asserted by this README.

---

OpenPocket Lite · Independent personal workspace · Under active private development.
