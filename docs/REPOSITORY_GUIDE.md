# OpenPocket Lite — Repository guide

> Documentation refresh for the remote R29 baseline while R33 is being built. This guide is an index, not a new product contract or a claim that historical implementations remain active.

## Start here

| Reader | Read in order |
| --- | --- |
| Owner / product evaluator | [README](../README.md) → [R33 issue](https://github.com/juhjuhx/OpenPocket/issues/1) → matching APK and acceptance evidence |
| Builder | [AGENTS](../AGENTS.md), [CONTRACT](../CONTRACT.md), [STATE](../STATE.md), [TODO](../TODO.md), [DECISIONS](../DECISIONS.md); reconcile with latest authorized R33 work packet before executing historical instructions |
| Reviewer | [R33 issue](https://github.com/juhjuhx/OpenPocket/issues/1) → matching source SHA/tree, bundle, APK and raw tests → [historical R29 matrix](../R29_PRODUCT_REQUIREMENTS_MATRIX.md) |
| Runtime / licensing | [Runtime lock](../RUNTIME_LOCK.json), [third-party notices](../THIRD_PARTY_NOTICES.md), [upstream license status](../UPSTREAM_LICENSE_STATUS.md) |

## Source map (remote baseline)

```text
OpenPocket/
├── README.md                 Product entry point
├── main.go                   Startup and embedded UI
├── server.go                 HTTP handlers / session coordination
├── router.go                 Capability and cost routing
├── runtime.go                OpenCode adapter
├── journal.go                Persistent task journal
├── recovery.go               Recovery behavior
├── policy.go                 Access policy
├── policy_local.go           Local authentication
├── go.mod                    Go module
├── web/                      Shared HTML, CSS and JS
├── mobile/
│   ├── android/              Java host, runtime and Gradle
│   └── ios/                  Swift source; old C1 files on baseline
├── scripts/                  Build and verify
├── tests/                    Browser and journal tests
├── skills/                   Original candidate skill manifests
├── docs/                     Architecture and historical evidence
├── experiments/              Runtime probes; not production entry points
├── evidence/                 Historical test evidence
├── b0/                       Historical Android runtime investigation
└── .github/workflows/        Existing CI configuration
```

Root-level Go tests and historical reports are omitted from this abbreviated tree. Source code is not moved by this documentation refresh; the active Builder owns source layout and retirement decisions.

## Documentation map

| Subject | Entry | Interpretation |
| --- | --- | --- |
| Product direction | [PRODUCT_LITE](../PRODUCT_LITE.md) | R24 direction; older platform and artifact statements may be superseded |
| Contract / decisions | [CONTRACT](../CONTRACT.md), [DECISIONS](../DECISIONS.md) | Existing engineering records; reconcile with current R33 |
| Architecture history | [ARCHITECTURE](ARCHITECTURE.md), [DESIGN](DESIGN.md), [CHANGELOG](CHANGELOG.md) | Historical evolution; not a current binary manifest |
| Legacy retirement | [LEGACY_FREEZE](../LEGACY_FREEZE.md) | Transition record; C1 is not the current Lite product direction |
| Historical review | [R29 requirements](../R29_PRODUCT_REQUIREMENTS_MATRIX.md), [R29 risks](../R29_RISK_REGISTER.md), [R29 build report](../R29_BUILD_REPORT.md) | R29-only evidence |
| Runtime evidence | [docs/evidence/](evidence/), [evidence/](../evidence/), [b0/](../b0/) | Historical experiments and tests |
| Current work | [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) | Active R33 engineering closure |

## Repository organization policy

Keep the default entry point concise, group documentation by purpose, and retain provenance. Historical reports, experiments and superseded C1 documents must not appear as current product claims. Once the R33 Builder freezes the canonical source, reconcile paths and consolidate historical documents into the existing history index, where applicable. Do not move active modules, tests, locks or build inputs merely to improve the GitHub file list. Do not rewrite Git history or duplicate large binary deliveries.

## About metadata — proposed values

These are the recommended repository settings. Saving this guide does not update GitHub's About fields.

**Description**

> Mobile-first personal AI workspace powered by OpenCode: a lightweight Go bridge, Android on-device runtime, and a shared task-focused interface.

**Topics**

```text
opencode
ai-workspace
ai-assistant
mobile-first
android
golang
local-first
webview
task-management
```

**Website:** leave blank until a real product website exists. Do not fabricate a landing page or download URL.

**Visibility:** retain private. **License:** retain existing status; no new license selection until the owner approves licensing and redistribution obligations.

## Source synchronization

The remote baseline predates the local R32.1 engineering candidate. R33 is tracked in [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1). Integrate this documentation-only change into the active Builder branch by reviewing the diff against current paths and evidence, not by replacing newer contracts or code. Do not start an additional product writer or trigger unapproved CI.
