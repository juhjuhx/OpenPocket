# Repository guide / 專案導航

[README](../README.md) · [R33 Issue](https://github.com/juhjuhx/OpenPocket/issues/1) · [Latest review](review/r33/R33_7_FREEZE_REVIEW.md)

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
├── b0/                     Historical runtime investigation
└── .github/workflows/       Existing CI configuration
```
R33-R5 archived another 46 records in [legacy-root](history/legacy-root/); R33.5 delivery commit has 39 root files and 317 total blobs. See [move map](history/legacy-root/DOC_MOVE_MAP.json). Preserve existing archive and active source paths; R06 asset references were removed in R6; 16 android-runtime-host probe files removed from remote source in R33.7; actual disk reclamation not verified.

## Reading order
| Subject | Entry |
| --- | --- |
| Product | [PRODUCT_LITE](product/PRODUCT_LITE.md), [capability matrix](product/PRODUCT_CAPABILITY_MATRIX.md) |
| Engineering | [AGENTS](../AGENTS.md), [STATE](../STATE.md), [TODO](../TODO.md), [RESUME](../RESUME.md), [CONTRACT](engineering/CONTRACT.md), [DECISIONS](product/DECISIONS.md) |
| Architecture | [ARCHITECTURE](architecture/ARCHITECTURE.md), [DEPENDENCY_GRAPH](architecture/DEPENDENCY_GRAPH.md) |
| Platform | [mobile README](../mobile/README.md) |
| Review | [R33.7 freeze review](review/r33/R33_7_FREEZE_REVIEW.md), [prior R33](review/r33/INDEPENDENT_REVIEW.md), [R29 historical matrix](review/r29/R29_PRODUCT_REQUIREMENTS_MATRIX.md) |
| Security | [RUNTIME_LOCK](security/RUNTIME_LOCK.json), [SBOM](security/SBOM.json), [THIRD_PARTY_NOTICES](security/THIRD_PARTY_NOTICES.md), [RELEASE_BLOCKERS](security/RELEASE_BLOCKERS.md) |
| Legacy | [History index](history/README.md), [LEGACY_FREEZE](product/LEGACY_FREEZE.md), [CHANGELOG](CHANGELOG.md), [evidence](evidence/), [b0](../b0/) |

## Layout closure for the Builder
Keep working source and test paths stable. The root should expose product README, canonical engineering entry points, source, tooling and platform folders. Move only proven-retired reports or duplicate historical entry points into an indexed `docs/history/` or existing evidence/review directory after checking callers, script paths, Markdown links, manifests, and archive provenance. Retain historical Git objects and a verified recovery copy, not redundant active copies. Do not move or remove active build inputs to reduce the visible file count. Generate a true tree and link check after each move. DSH must reconcile the current controller documentation commit with the local feature branch before further edits.

## GitHub About (authorized desired values)
Description:
> Mobile-first personal AI workspace powered by OpenCode: a lightweight Go bridge, Android on-device runtime, and a shared task-focused interface.

Topics: `opencode`, `ai-workspace`, `ai-assistant`, `mobile-first`, `android`, `golang`, `local-first`, `webview`, `task-management`.

Confirmed via GitHub readback on 2026-12-04: description and all nine topics are set; private visibility and main default unchanged. Do not reapply unnecessarily.

## Current source and next layout
R33.7 remote source: 0c6cd3abdf5283189fd081b029dd124a69a98302, 302 blobs. [Review](review/r33/R33_7_FREEZE_REVIEW.md) and [next roadmap](architecture/OPENPOCKET_NEXT.md). Keep active paths stable; consolidate historical AGENTS/STATE/RESUME only with reference and build checks. About and nine topics read back unchanged on 2026-12-05; future metadata only after features are implemented.

## Active work orders
- [R33 Android freeze #1](https://github.com/juhjuhx/OpenPocket/issues/1): bounded defects, provenance and owner artifact.
- [R34 Magpie-first #2](https://github.com/juhjuhx/OpenPocket/issues/2): gateway integration, Android candidate, iOS Connected path and native core spike. Do not create duplicate tracking issues or repeat completed legacy work.

R34 execution entry: [R34_ACTIVE_WORK_ORDER.md](engineering/R34_ACTIVE_WORK_ORDER.md). Current branch AGENTS header distinguishes active scope from historical R2/R03/C1 material; source layout remains unchanged pending validated implementation.
