# Repository guide / 專案導航

[README](../README.md) · [R33 Issue](https://github.com/juhjuhx/OpenPocket/issues/1) · [Latest review](review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md)

## Low-context Builder entrypoint
[Bounded execution contract](engineering/R33_10_BOUNDED_BUILDER.md) contains the active task cards, context budget, skill routing, build and acceptance rules. Root AGENTS/STATE/TODO are compact; previous versions are byte-identical snapshots under [history/r33](history/r33/). Do not load historical files unless a specific question requires them.

## Active entrypoint
[RESUME](../RESUME.md) → [STATE](../STATE.md) → [TODO](../TODO.md) → latest independent review. [R33.8 frozen resume](history/r33/R33_8_RESUME.md) is historical. Do not use it to launch an old goal. No new R33.10 source observed at reconciliation.

## Current R33.9 review
[Independent source review](review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md). Active hotfix branch `fix/openpocket-r33-runtime-uat`, reviewed Builder HEAD `01964f6`, 347 tracked blobs before cleanup. Reported delivery directory `dist/lite-r33.9/` remains gitignored. Health/event/native log helpers exist but integration is incomplete. Root local.properties is machine-local and must be generated from the actual SDK, not tracked. Preserve active Go files and tests, rollback artifacts and isolated R34 refs.

## Historical R33.8 review
[Independent review](review/r33/R33_8_INDEPENDENT_REVIEW.md). Active hotfix branch `fix/openpocket-r33-runtime-uat`; frozen product build `ef4e88b`, 339 tracked source files. Root Go files remain intentionally colocated. Current delivery directory `dist/lite-r33.8/` is local/gitignored. Preserve R33.7 rollback and R34 branches. Historical root SHA256SUMS is not current delivery manifest.

## Current layout
```text
OpenPocket/
├── README.md
├── AGENTS.md / STATE.md / TODO.md / RESUME.md
├── main.go / server.go / runtime.go / router.go / diagnostics.go
├── health.go / event_chain.go / native_log.go (integration pending)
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
├── b0/                     Historical runtime investigation
└── .github/workflows/       Existing CI configuration
```
R33-R5 archived 46 historical records in [legacy-root](history/legacy-root/). R33.7 delivery `78ebef5` has 39 root files and 311 tracked blobs; retired `experiments/` no longer exists. See [move map](history/legacy-root/DOC_MOVE_MAP.json). Keep active Go source and test paths stable. Separate Magpie R34 branch is experimental and diverged; never merge into this freeze without review.

The current delivery checksum lives in `dist/lite-r33.7/`; the root `SHA256SUMS` is historical source evidence, not the current APK manifest. [PTC reconciliation](review/r33/R33_PTC_FINAL_RECONCILIATION.md) records current verified coverage and remaining gaps. No tracked experiments/ remain; preserve existing source layout.

Terminal closure: Builder reports no safe duplicates remain; no new layout migration required. Controller remote receipt and restored Builder authentication are tracked separately in [reconciliation](review/r33/R33_PTC_FINAL_RECONCILIATION.md) and Issue #1.

## Reading order
| Subject | Entry |
| --- | --- |
| Product | [PRODUCT_LITE](product/PRODUCT_LITE.md), [capability matrix](product/PRODUCT_CAPABILITY_MATRIX.md) |
| Engineering | [AGENTS](../AGENTS.md), [STATE](../STATE.md), [TODO](../TODO.md), [RESUME](../RESUME.md), [CONTRACT](engineering/CONTRACT.md), [DECISIONS](product/DECISIONS.md) |
| Architecture | [ARCHITECTURE](architecture/ARCHITECTURE.md), [DEPENDENCY_GRAPH](architecture/DEPENDENCY_GRAPH.md) |
| Platform | [mobile README](../mobile/README.md) |
| Review | [R33 follow-up](review/r33/R33_7_INDEPENDENT_ARTIFACT_REVIEW.md), [prior R33](review/r33/INDEPENDENT_REVIEW.md), [R29 historical matrix](review/r29/R29_PRODUCT_REQUIREMENTS_MATRIX.md) |
| Security | [RUNTIME_LOCK](security/RUNTIME_LOCK.json), [SBOM](security/SBOM.json), [THIRD_PARTY_NOTICES](security/THIRD_PARTY_NOTICES.md), [RELEASE_BLOCKERS](security/RELEASE_BLOCKERS.md) |
| Legacy | [History index](history/README.md), [LEGACY_FREEZE](product/LEGACY_FREEZE.md), [CHANGELOG](CHANGELOG.md), [evidence](evidence/), [b0](../b0/) |

## Layout closure for the Builder
Keep working source and test paths stable. The root should expose product README, canonical engineering entry points, source, tooling and platform folders. Move only proven-retired reports or duplicate historical entry points into an indexed `docs/history/` or existing evidence/review directory after checking callers, script paths, Markdown links, manifests, and archive provenance. Retain historical Git objects and a verified recovery copy, not redundant active copies. Do not move or remove active build inputs to reduce the visible file count. Generate a true tree and link check after each move. DSH must reconcile the current controller documentation commit with the local feature branch before further edits.

## GitHub About (authorized desired values)
Description:
> Mobile-first personal AI workspace powered by OpenCode: a lightweight Go bridge, Android on-device runtime, and a shared task-focused interface.

Topics: `opencode`, `ai-workspace`, `ai-assistant`, `mobile-first`, `android`, `golang`, `local-first`, `webview`, `task-management`.

Confirmed via GitHub readback on 2026-12-08: description and all nine topics are set; private visibility and main default unchanged. Do not reapply unnecessarily.
