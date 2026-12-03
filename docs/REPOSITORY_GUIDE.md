# Repository guide / 專案導航

[README](../README.md) · [R33 Issue](https://github.com/juhjuhx/OpenPocket/issues/1) · [Latest review](review/r33/FOLLOWUP_R3.md)

## Current layout
```text
OpenPocket/
├── README.md
├── AGENTS.md / STATE.md / TODO.md / RESUME.md
├── main.go / server.go / runtime.go / router.go
├── journal.go / recovery.go / policy*.go
├── go.mod / *_test.go
├── web/                    Shared interface
├── mobile/
│   ├── android/            Java host + Gradle runtime packaging
│   └── ios/                SwiftUI connected client
├── scripts/                Desktop build and verification
├── tests/                  Browser and journal tests
├── docs/
│   ├── architecture/       Architecture and dependency history
│   ├── engineering/        Contracts and activation
│   ├── product/            Product spec, decisions, acceptance
│   ├── security/           Runtime lock, SBOM, notices, blockers
│   ├── review/             Versioned review evidence
│   ├── history/            Archived historical records
│   └── evidence/           Historical test records
├── evidence/                Historical test records
├── experiments/            Historical runtime probes
├── b0/                     Historical runtime investigation
└── .github/workflows/       Existing CI configuration
```
Abbreviated from the R33 feature tree. Three unreferenced historical records were moved unchanged to [history](history/README.md) after checking the prior complete source ZIP and all changed text files through ce97ce6. Remaining historical reports and receipts require a full reference/migration and build check by DSH.

## Reading order
| Subject | Entry |
| --- | --- |
| Product | [PRODUCT_LITE](product/PRODUCT_LITE.md), [capability matrix](product/PRODUCT_CAPABILITY_MATRIX.md) |
| Engineering | [AGENTS](../AGENTS.md), [STATE](../STATE.md), [TODO](../TODO.md), [RESUME](../RESUME.md), [CONTRACT](engineering/CONTRACT.md), [DECISIONS](product/DECISIONS.md) |
| Architecture | [ARCHITECTURE](architecture/ARCHITECTURE.md), [DEPENDENCY_GRAPH](architecture/DEPENDENCY_GRAPH.md) |
| Platform | [mobile README](../mobile/README.md) |
| Review | [R33 follow-up](review/r33/FOLLOWUP_R3.md), [prior R33](review/r33/INDEPENDENT_REVIEW.md), [R29 historical matrix](review/r29/R29_PRODUCT_REQUIREMENTS_MATRIX.md) |
| Security | [RUNTIME_LOCK](security/RUNTIME_LOCK.json), [SBOM](security/SBOM.json), [THIRD_PARTY_NOTICES](security/THIRD_PARTY_NOTICES.md), [RELEASE_BLOCKERS](security/RELEASE_BLOCKERS.md) |
| Legacy | [History index](history/README.md), [LEGACY_FREEZE](product/LEGACY_FREEZE.md), [CHANGELOG](CHANGELOG.md), [evidence](evidence/), [b0](../b0/) |

## Layout closure for the Builder
Keep working source and test paths stable. The root should expose product README, canonical engineering entry points, source, tooling and platform folders. Move only proven-retired reports or duplicate historical entry points into an indexed `docs/history/` or existing evidence/review directory after checking callers, script paths, Markdown links, manifests, and archive provenance. Retain historical Git objects and a verified recovery copy, not redundant active copies. Do not move or remove active build inputs to reduce the visible file count. Generate a true tree and link check after each move. DSH must reconcile this documentation commit with the local feature branch before further edits.

## GitHub About (authorized desired values)
Description:
> Mobile-first personal AI workspace powered by OpenCode: a lightweight Go bridge, Android on-device runtime, and a shared task-focused interface.

Topics: `opencode`, `ai-workspace`, `ai-assistant`, `mobile-first`, `android`, `golang`, `local-first`, `webview`, `task-management`.

The connector cannot write these settings. Use the authorized local GitHub CLI (see [gh repo edit](https://cli.github.com/manual/gh_repo_edit)) and read them back. Keep visibility private, default branch unchanged, no fictitious website, no license change and no public release.
