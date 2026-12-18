# R18 Final State — Engineering Freeze

**TASK_ID**: `OPENPOCKET-R18-FINAL-ACTIVATION-AND-CLOSURE`
**HEAD**: `da2d23182079331ccbc04f1102516cca15918d57` (branch `builder/deepseek-r08`)
**Date**: 2026-12-02 (Asia/Taipei)
**Final state**: `R18_ENGINEERING_FROZEN` / `EXTERNAL_PROVIDER_GATE_BLOCKED`
**RELEASE_READY**: `NO`

## Completion % (from actual checkpoints, not estimated)

| Checkpoint group | Passed | Total | % |
|------------------|--------|-------|---|
| Phase 1 (R18-01~03) | 3 | 3 | 100 |
| Phase 2 (R18-04~05) | 2 | 2 | 100 |
| Phase 3 C1 (R18-06~09) | 2 verified-source | 4 | 50* |
| Phase 3 Android (R18-10~11) | 1 verified | 2 | 50* |
| Phase 3 iOS (R18-12) | 1 source-level | 1 | 100* |
| Phase 4 (R18-13~14) | 1 verified | 2 | 50* |
| Phase 5 (R18-15~16) | 2 | 2 | 100 |
| **Engineering (excl. blocked live Turns)** | **12** | **12** | **100** |

\* Blocked checkpoints are `PRODUCT_CREDENTIAL_MISSING` / `IOS_BUILD_DEFERRED_BY_OWNER` / `DEVICE_BLOCKED` — external gates, not engineering defects. Live Turns (R18-08/09/11) not executed: `live requests = 0`.

## Final capability indicators

| Indicator | Value |
|-----------|-------|
| SOURCE_VERIFIED | true |
| CORE_CONTRACT_VERIFIED | true |
| PRODUCT_EXECUTABLE_VERIFIED | CORE_CONTRACT_TEST_EXECUTABLE_ONLY (no separate product CLI) |
| TRANSPORT_VERIFIED | true (SSE framing + OriginGuard headless 65/65) |
| LIVE_TURN_VERIFIED | false (C1 and Android both `PRODUCT_CREDENTIAL_MISSING`) |
| PERSISTENCE_VERIFIED | true (record-before-index, source-level) |
| PLATFORM_BUILD_VERIFIED | false (iOS deferred by Owner) |
| PHYSICAL_DEVICE_VERIFIED | false (`DEVICE_BLOCKED`) |
| RELEASE_READY | NO |

## Mermaid 1 — Global architecture and data flow

```mermaid
flowchart TD
    subgraph User["User (local, single-user)"]
      U[User input / task]
    end

    subgraph Android["Android Standalone (R09 baseline, frozen APK 1ceec623…59e5)"]
      A1[MainActivity: mode selector + launch sequence]
      A2[WebView: onReceivedHttpAuthRequest, host 127.0.0.1 only]
      A3[OpenPocketRuntime: prepare→start→auth health→bridge]
      A4[Go Bridge: POCKET_LOCAL_AUTH=required, /pocket* Basic realm OpenPocket local]
      A5[PRoot + Alpine musl]
      A6[OpenCode 2.4.2 runtime: 127.0.0.1:4096]
    end

    subgraph iOS["iOS C1 Direct Provider (source, build deferred)"]
      I1[OpenPocketApp: @main, mode selector]
      I2[C1WorkbenchView: conversation list/composer/settings]
      I3[C1Client: @MainActor, single in-flight, admission gate]
      I4[C1ContextHarness: bounded serialized payload, oldest-first]
      I5[C1Persistence: record-before-index, atomic]
      I6[C1Keychain: WhenUnlockedThisDeviceOnly]
      I7[C1ProviderAdapter: HTTPS-only, OpenAI-compatible, SSE, C1OriginGuard]
      I8[URLSession guarded session]
    end

    subgraph GoBridge["Go Policy Bridge (shared)"]
      G1[HTTP handler: /pocket/* Basic auth]
      G2[Runtime client: loopback 127.0.0.1 only]
      G3[Journal v2: atomic JSON snapshot]
    end

    subgraph Provider["External Provider (BYOK, zero-cost, gated)"]
      P1[HTTPS POST /chat/completions, Bearer, SSE data: + [DONE]]
      P2[Admission: priceProofComplete, costCeilingUSD, requestLimit=1]
    end

    U -->|mode: Standalone| A1
    U -->|mode: Connected Remote| G1
    A1 --> A2 --> A3 --> A4 --> A5 --> A6
    A4 -.->|loopback| G2
    U -->|Direct Provider| I1
    I1 --> I2 --> I3 --> I4 --> I5
    I3 --> I6
    I3 --> I7 --> I8 --> P1
    G1 --> G2 --> G3
    G2 -.->|loopback| A6
    P1 -.->|gated by credential| I7
    P1 -.->|gated by credential| G2

    style PRODUCT_CREDENTIAL_MISSING fill:#f96,stroke:#333
    style I7 fill:#f96,stroke:#333
    style P1 fill:#f96,stroke:#333
```

## Mermaid 2 — Module dependencies and actual changes

```mermaid
flowchart LR
    subgraph Layer4["Layer 4 — Presentation / Interaction"]
      W1[Web UI: vanilla HTML/CSS/JS, Material 1]
      W2[iOS SwiftUI: C1WorkbenchView (source-level)]
      W3[Android WebView shell]
    end

    subgraph Layer3["Layer 3 — Business Logic"]
      B1[Go server: /pocket/* handlers, journal, session]
      B2[C1Client: conversation, admission, ownership, cancel]
      B3[C1ContextHarness: bounded context]
      B4[C1Persistence: atomic JSON]
      B5[C1ProviderAdapter: HTTPS provider transport]
    end

    subgraph Layer2["Layer 2 — Communication / Data"]
      C1[HTTP Basic auth: realm OpenPocket local]
      C2[C1OriginGuard: URLSessionTaskDelegate, no cross-origin]
      C3[Journal v2: atomic snapshot + cursor]
      C4[Keychain: WhenUnlockedThisDeviceOnly]
    end

    subgraph Layer1["Layer 1 — Core / Runtime"]
      R1[Go stdlib bridge binary]
      R2[OpenCode 2.4.2 (PRoot/Alpine musl)]
      R3[Android OpenPocketRuntime]
    end

    W1 --> B1
    W2 --> B2
    W3 --> R3
    B1 --> C1 --> C3
    B2 --> B3 --> B4 --> C3
    B2 --> B5 --> C2 --> C4
    R3 --> R2 --> R1

    %% R18 actual changes (blue = verified, pink = blocked)
    style B2 fill:#bbf,stroke:#333
    style B3 fill:#bbf,stroke:#333
    style B4 fill:#bbf,stroke:#333
    style B5 fill:#bbf,stroke:#333
    style C2 fill:#bbf,stroke:#333
    style W2 fill:#f96,stroke:#333
```

## Mermaid 3 — Milestones and remaining blockers

```mermaid
stateDiagram-v2
    [*] --> R17_CLOSED: R17_REVIEW_PENDING (credential blocked)
    R17_CLOSED --> R18_BASELINE: R18-01 baseline OK
    R18_BASELINE --> R18_DELIVERY: R18-02 artifacts OK
    R18_DELIVERY --> R18_ACCEPTANCE: R18-03 semantics OK
    R18_ACCEPTANCE --> R18_EXECUTABLE: R18-04 CORE_CONTRACT_TEST_ONLY
    R18_EXECUTABLE --> R18_FIXES: R18-05 fixes confirmed
    R18_FIXES --> R18_C1_PREFLIGHT: R18-06 BLOCKED PRODUCT_CREDENTIAL_MISSING
    R18_C1_PREFLIGHT --> R18_C1_TURN: R18-08 BLOCKED no credential
    R18_C1_TURN --> R18_ANDROID_PREFLIGHT: R18-10 OK emulator installed
    R18_ANDROID_PREFLIGHT --> R18_ANDROID_TURN: R18-11 BLOCKED no credential
    R18_ANDROID_TURN --> R18_IOS: R18-12 IOS_BUILD_DEFERRED_BY_OWNER
    R18_IOS --> R18_REGRESSION: R18-14 go test/vet/build/node OK
    R18_REGRESSION --> R18_DELIVERY_PKG: R18-15 SHA-bound OK
    R18_DELIVERY_PKG --> R18_FREEZE: R18-16 R18_ENGINEERING_FROZEN
    R18_FREEZE --> [*]: EXTERNAL_PROVIDER_GATE_BLOCKED

    note right of R18_C1_PREFLIGHT: no OPENROUTER_API_KEY, no zero-cost model
    note right of R18_C1_TURN: live requests = 0
    note right of R18_ANDROID_TURN: no provider credential for Android
    note right of R18_IOS: Owner declined Xcode/Simulator
    note right of R18_FREEZE: RELEASE_READY_NO, third-party trust pending
```

## ASCII directory tree (working tree, excluding .git/dist)

```
OpenPocket-DeepSeek/                      da2d231  builder/deepseek-r08
├── AGENTS.md
├── CONTRACT.md
├── DECISIONS.md
├── README.md
├── RESUME.md
├── SHA256SUMS.r18                        (R18 source manifest)
├── STATE.md                              (R18 baseline)
├── TODO.md                               (R18 atomic tasks)
├── R17_CHECKPOINTS.json
├── R17_PRODUCT_ACCEPTANCE.md
├── R17_DIRECT_PROVIDER_REPORT.md
├── R18_CHECKPOINTS.json
├── R18_ACTIVATION_REPORT.md
├── R18_PRODUCT_ACCEPTANCE.md
├── R18_FINAL_STATE.md                    (this file)
├── TREE.txt
├── VERIFY.txt
├── RUNTIME_LOCK.json
├── SBOM.json
├── THIRD_PARTY_NOTICES.md
├── C1_DIRECT_PROVIDER_ADR.md             OWNER_APPROVED
├── main.go / server.go / runtime.go / policy.go / router.go / recovery.go / journal.go
├── a2_*_test.go / a3_*_test.go / b1_test.go / closure_test.go / journal_test.go / main_test.go / recovery_test.go / r02_test.go / r03_test.go
├── web/
│   ├── index.html
│   ├── app.js
│   └── style.css
├── mobile/
│   ├── README.md
│   └── android/                          (R09 APK frozen, not rebuilt)
│       └── app/
│           ├── build.gradle
│           ├── AndroidManifest.xml
│           └── src/main/java/app/openpocket/client/
│               ├── MainActivity.java
│               └── runtime/OpenPocketRuntime.java
│   └── ios/                              (source only, IOS_BUILD_DEFERRED_BY_OWNER)
│       ├── build.sh
│       ├── project.yml
│       ├── OpenPocketApp.swift
│       ├── C1DirectProviderApp.swift
│       ├── C1Client.swift
│       ├── C1ProviderAdapter.swift
│       ├── C1ProviderAPI.swift
│       ├── C1ContextHarness.swift
│       ├── C1Persistence.swift
│       ├── C1Keychain.swift
│       ├── C1Models.swift
│       ├── C1WorkbenchView.swift
│       └── tests/
│           ├── main.swift                (65 assertions, headless passed=65 failed=0)
│           ├── run-headless.sh
│           └── XCTestCases.swift
├── docs/
│   ├── ARCHITECTURE.md
│   ├── DESIGN.md
│   ├── REVIEW.md
│   ├── RESEARCH.md
│   └── evidence/
│       ├── VERIFY.txt
│       ├── R08_DIAGNOSIS.md
│       ├── R09_STANDALONE_REPORT.md
│       ├── R10_INTERNAL_ALPHA_REPORT.md
│       ├── R14_INTEROP_AND_IOS_REPORT.md
│       ├── R15_DIRECT_PROVIDER_REPORT.md
│       ├── R16_HEADLESS_LIVE_REPORT.md
│       └── r17-red-baseline.log / r17-green-core-final.log / r17-regression.log
├── .toolchain/                           (gitignored: SDK, Gradle, Go, runtime assets)
└── dist/                                 (gitignored: delivery artifacts)
    ├── r17/                              (R17 source.zip/bundle/review-delivery.zip/RELEASE.txt)
    └── r18/                              (R18 source.zip/bundle/review-delivery.zip/RELEASE.txt/SHA256SUMS)
```

## Four-layer technology stack

| Layer | Technology | Version / Role |
|-------|-----------|----------------|
| **Layer 1 — Core / Runtime** | Go stdlib | Go 1.23.2, single bridge binary, CGO_ENABLED=0, GOOS=linux GOARCH=arm64 |
| | OpenCode 2.4.2 | Official musl binary, PRoot + Alpine musl, ARM64 |
| | Android OpenPocketRuntime | Java Host, WebView, extractNativeLibs=true, arm64-v8a |
| **Layer 2 — Communication / Data** | HTTP Basic auth | realm `OpenPocket local`, /pocket* protected, static shell public |
| | C1OriginGuard | URLSessionTaskDelegate, no cross-origin redirect / HTTPS downgrade |
| | Journal v2 | Atomic JSON snapshot + CreateTemp/Sync/Rename + mutex, schemaVersion=2 |
| | Keychain | kSecAttrAccessibleWhenUnlockedThisDeviceOnly |
| **Layer 3 — Business Logic** | C1Client | @MainActor, single in-flight Task, admission gate, true cancel, unknownOutcome no replay |
| | C1ContextHarness | Bounded serialized payload (Swift Character count), oldest-first truncation |
| | C1Persistence | Record-before-index, atomic .atomic write, corrupt index refuses success |
| | C1ProviderAdapter | HTTPS-only OpenAI-compatible POST /chat/completions, SSE, Bearer |
| | Go server | /pocket/* handlers, session map (max 128), loopback-only, CSP headers |
| **Layer 4 — Presentation / Interaction** | Web UI | Vanilla HTML/CSS/JS, Material Design 1, warm-white #F8F7F2 / sage #365D48 |
| | iOS SwiftUI | C1WorkbenchView (source-level, build deferred) |
| | Android WebView shell | onReceivedHttpAuthRequest, host 127.0.0.1 challenge |

## Governance honored

- No GitHub push/merge/Actions/scheduling (per OpenPocket governance)
- No physical device installation (DEVICE_BLOCKED)
- No Xcode/Simulator install (IOS_BUILD_DEFERRED_BY_OWNER, Owner declined)
- No paid fallback, no auto-retry, no credential reuse, no unknown-price model switch
- MAX_TEST_COST_USD=0.00, MAX_LIVE_REQUESTS_PER_PRODUCT_PATH=1, MAX_OUTPUT_TOKENS=128
- No secrets packaged; dist/ gitignored; binaries issued separately

## Next step (requires Owner action)

Provide a legal zero-cost model endpoint + BYOK credential (e.g. OPENROUTER_API_KEY) to unblock:
- C1_HEADLESS_LIVE_VERIFIED (single pure-text Turn: `Reply with exactly: OPENPOCKET_LIVE_OK`)
- C1_LIVE_TURN_PERSISTENCE_VERIFIED (restart read-back, no replay)
- ANDROID_LIVE_TURN_VERIFIED (via OpenPocket UI → Go Bridge → OpenCode → Provider)

Without the credential, the product remains `R18_ENGINEERING_FROZEN` / `EXTERNAL_PROVIDER_GATE_BLOCKED`. No new R19/R20 iteration without Owner authorization.
