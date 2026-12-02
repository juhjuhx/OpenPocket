# DEPENDENCY_GRAPH.md — OpenPocket Lite Module Dependencies

Status: R24 draft. Mermaid module dependency graph for Lite service-router architecture.

```mermaid
graph TD
    %% UI layer
    UI[Web UI: index.html + app.js + style.css]
    subgraph Android
        MA[MainActivity.java: Standalone + Connected entry]
        RT[OpenPocketRuntime: PRoot + Alpine musl + OpenCode 2.4.2]
        GB[Go Bridge: 127.0.0.1:8787, POCKET_LOCAL_AUTH=required]
    end
    subgraph Desktop
        GBd[Go Bridge: 127.0.0.1:8787, embedded Web UI]
    end
    subgraph iOS source-only
        SV[SwiftUI + URLSession + Keychain]
    end
    subgraph Upstream (not owned by Lite)
        OC[OpenCode Core: inference, Agent loop, tool execution]
        MC[Official Mobile public contract]
        AG[Agnes 3.0 Flash + legal free services: candidate inference]
    end

    UI --> GBd
    MA --> RT
    RT --> GB
    GB --> UI
    GB --> OC
    GB --> MC
    SV -.-> OC
    SV -.-> MC
    AG -.-> OC

    classDef upstream fill:#f9f,stroke:#333,stroke-dasharray: 5 5;
    class OC,MC,AG upstream;
```

**Dependency rules:**
- UI → Go Bridge (desktop/Android): thin routing only; UI does not hold model keys.
- Go Bridge → Upstream OpenCode Core / Mobile contract: forward requests/responses; no Agent loop rebuilt.
- iOS source (SwiftUI) → upstream: candidate only, no build.
- No second Agent engine / Runtime / SQLite / new third-party packages.
- Dependencies flow downward only; no upward edges to UI from upstream.

**Cross-language boundary:**
- Java (Android MainActivity + OpenPocketRuntime) ↔ Go Bridge via loopback HTTP 127.0.0.1:8787 + Basic auth "OpenPocket local".
- Go Bridge ↔ Web UI via embedded file server + loopback API.
- Swift (iOS) ↔ upstream via URLSession + Keychain (source-only, not built).
