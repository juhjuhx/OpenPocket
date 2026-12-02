# R29_ARCHITECTURE_DRIFT_REPORT.md — OpenPocket Lite Architecture Audit

Status: R29 draft. Phase 3 audit of the active production call graph per goal OPENPOCKET-R29-CANONICAL-GITHUB-STORAGE-AND-REVIEW-CLOSURE. Each finding independently verifiable; no blocking finding → large-scale rewrite prohibited (core architecture changes go to Reviewer mode B).

## Active production call graph (AS_BUILT)

```
UI input (web/app.js fetch /pocket/*)
  → Go Bridge (server.go newHandler, loopback 127.0.0.1:8787)
    → OpenCode Core / Runtime (main.go Runtime struct, POCKET_RUNTIME_URL loopback)
      → OpenCode official Mobile public contract (inference, Agent loop, tool execution)
        → Result/Event → UI output
```

- iOS (SwiftUI) candidate → upstream via URLSession + Keychain (source-only, not built, IOS_BUILD_DEFERRED_BY_OWNER).
- Android (OpenPocketRuntime + Go Bridge, frozen APK `1ceec623…59e5`) → same loopback path on device.

## Findings

| ID | Severity | Source path / symbol / line | Trigger | Expected behavior | Actual behavior | Impact | Proposed minimal fix | Regression test |
|----|----------|-----------------------------|---------|-------------------|-----------------|--------|----------------------|-----------------|
| AD-01 | INFO | main.go Runtime / server.go newHandler | Lite thin routing | OpenCode Core on main product path | Confirmed: Go bridge forwards to OpenCode Core loopback; no Agent loop rebuilt | None | None (by design) | go test ./... |
| AD-02 | INFO | mobile/ios/C1*.swift | C1 Direct Provider | C1 exited Lite main path | Confirmed: C1 retained as iOS source-only candidate (IOS_TOOLCHAIN_BLOCKED, PROVIDER_BLOCKED), not Lite runtime | None | None | headless swiftc 103/103 (stale R23 count) |
| AD-03 | INFO | docs/engineering/CONTRACT.md Lite section | No second Agent engine | No custom Agent loop | Confirmed: no Agent loop symbols; Go is thin adapter | None | None | code audit |
| AD-04 | INFO | mobile/android/OpenPocketRuntime.java | No forced Provider credential | Standalone works without provider credential | Confirmed: Standalone mode uses local runtime + bridge auth; provider settings optional | None | None | R09/R10 emulator verified |
| AD-05 | INFO | C1Client / C1Persistence session handling | Single Session truth source | Lite delegates session to upstream OpenCode | Partially: C1 retains its own session model (source-only candidate); Lite Go bridge uses OpenCode session registry | Low (source-only) | Document C1 session as candidate-only, not Lite truth source | R29-28 traceability |
| AD-06 | INFO | docs/product/PRODUCT_LITE.md | Free model routing to upstream | Lite defers model/provider to upstream | Confirmed: no hardcoded provider/model in Lite; no Provider Harness rebuild | None | None | code audit |
| AD-07 | INFO | web/app.js fetch /pocket/* | Auth/Permission not broken | Loopback host + origin check; Basic realm OpenPocket local | Confirmed: CSP hardening, no credentials in URL/log/git | None | None | R09/R10 local-auth verified |
| AD-08 | INFO | dist/r23/source.zip legacy CLI config | CLI profile has OpenRouter liquid model | Lite: no hardcoded provider/model | CLI .openpocket-cli-data/profile.json retains R23 OpenRouter liquid/lfm-3-1.7b:free profile (untracked, local-only) | Low (untracked local data) | Leave untracked; do not publish; R29-24 inventory excludes secrets | shasum -c SHA256SUMS |

## Module dependency summary

- Go stdlib (main.go, server.go, router.go, runtime.go, journal.go, recovery.go, policy.go/policy_local.go): main bridge + API. Verified: go test ok / vet clean / build exit 0.
- Vanilla HTML/CSS/JS (web/*): UI shell. Material Design 1.0.
- Java Android (mobile/android/MainActivity.java, OpenPocketRuntime.java): standalone + connected entry. Frozen APK path.
- Swift iOS (mobile/ios/*): source-only candidate, not built (no Xcode per Owner).
- No SQLite, no second third-party packages, no new lockfile upgrades, no Rust.

## Verdict

No blocking drift. Lite thin-router architecture is consistent with approved direction. Core architecture unchanged; no large-scale rewrite. C1 admission-ledger retirement (docs/product/LEGACY_FREEZE.md) is a permitted local refactoring within Lite scope. OpenCode remains the main product path; upstream owns inference/Agent loop.

Next: R29-22 resource leak (static, NOT_MEASURED where unobservable), R29-23 UI/UX (source review), R29-28 requirements traceability, then Phase 5 GitHub import.
