# Repository guide / 專案導航
[README](../README.md) · [R33 Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1) · [Current v14 review](review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) · [Final delta](engineering/R33_10_FINAL_DELTA.md).
## Active entrypoint
Builder reports M00 migration complete, M00V partial (exFAT hard-link failure). [Current APFS and artifact gate](engineering/R33_10_APFS_FINAL_GATE.md) precedes Android acceptance; no physical format or Desktop fallback. Original M00 and M00V contracts are retained for history.
[RESUME](../RESUME.md) → [STATE](../STATE.md) → [TODO](../TODO.md) → current delta only. [Bounded execution contract](engineering/R33_10_BOUNDED_BUILDER.md) defines full lifecycle, skill routing and context budgets. No historical transcript replay.
## Current source layout
```text
OpenPocket/
├── README.md / AGENTS.md / STATE.md / TODO.md / RESUME.md
├── main.go / server.go / runtime.go / health.go
├── router.go / policy*.go / journal.go / recovery.go
├── event_chain.go / diagnostics.go / go.mod / *_test.go
├── web/                      Shared HTML/CSS/JS
├── mobile/android/           Java host, WebView, Gradle/runtime packaging
├── mobile/ios/               Connected-only SwiftUI source
├── scripts/                  Build and verification
├── tests/                    Browser and other test fixtures
├── docs/architecture/        Architecture/dependency records
├── docs/engineering/          Active contract and task packets
├── docs/product/              Product/decisions
├── docs/security/             Runtime lock, notices, SBOM and release blockers
├── docs/review/               Independent reviews
├── docs/evidence/             Test and measurement evidence
├── docs/history/              Indexed historical records
├── evidence/ / b0/            Historical evidence
└── .github/workflows/         Existing CI
```
Four layers: (1) Java/WebView and shared web presentation, (2) Go HTTP bridge, (3) thin Router/Policy/Journal/Health/Event/Diagnostics, (4) OpenCode 2.4.2/PRoot/Alpine runtime plus authorized model services. Native log capture remains Android host-owned; retired native_log.go is absent. No C1 or second agent loop. R34 isolated. Active Go package and test paths kept stable. 
## v14 baseline and current build
v14 APK/source/embedded web/Go test evidence independently verified, not full real runtime turn. Latest 844KB signed build is a smoke artifact; full runtime packaging must be restored. Current delivery dist/lite-r33.10/ is gitignored. [Review](review/r33/R33_10_V14_INDEPENDENT_REVIEW.md) defines remaining gaps. Root SHA256SUMS is historical, not current release manifest. Machine-local settings and generated outputs ignored.
## Cleanup and historical paths
Removed active root R29 binary archive (32684579 B), one-shot patch scripts, and machine-local GH state; old Git objects remain, no history rewrite. Moved two unreferenced historical root records, preserved byte-identical original blobs. Existing historical cross-references to root PURGE/R30/storage records are retained, do not load as current instructions. See [history index](history/README.md) for recovery locations. No Mac disk-space claim from Git tree changes.
## Reading order
Product [PRODUCT_LITE](product/PRODUCT_LITE.md), [capabilities](product/PRODUCT_CAPABILITY_MATRIX.md); engineering [contract](engineering/CONTRACT.md), [decisions](product/DECISIONS.md); [architecture](architecture/ARCHITECTURE.md), [dependency graph](architecture/DEPENDENCY_GRAPH.md); [mobile](../mobile/README.md); [runtime lock](security/RUNTIME_LOCK.json), [SBOM](security/SBOM.json), [notices](security/THIRD_PARTY_NOTICES.md), [release blockers](security/RELEASE_BLOCKERS.md); [history](history/README.md).
## GitHub About
Mobile-first personal AI workspace powered by OpenCode: a lightweight Go bridge, Android on-device runtime, and a shared task-focused interface.
Topics: ai-assistant, ai-workspace, android, golang, local-first, mobile-first, opencode, task-management, webview. Confirmed 2026-12-11; existing values retained. Private repo; main unchanged. 
