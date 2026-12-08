# R34 architecture — proposed integration, not yet shipped
Current product baseline: R33.7, Go bridge + shared Vanilla Web, Android Java/PRoot/Alpine/OpenCode 2.4.2, iOS Connected source. See [R33 independent reconciliation](../review/r33/R33_PTC_FINAL_RECONCILIATION.md).
```mermaid
flowchart TD
  A[Android Standalone / Connected] --> U[Shared UI]
  I[iOS Connected / Web App] --> U
  U --> B[Go bridge: task/session/policy/journal]
  B --> O[OpenCode 2.4.2: sole agent loop]
  O --> G[Magpie external authorized gateway]
  G --> P[Authorized model services or local LLM]
```
Four layers: presentation (Web/Java/SwiftUI), domain (Go policy/journal), transport (Go bridge and pinned OpenCode contract), runtime/providers (OpenCode and optional Magpie). Existing R33 provider path remains supported. No direct model chat bypass. BYO host runs OpenCode/bridge; iOS connects via authenticated private HTTPS. Android same-device Magpie is a separate feasibility gate; R35 native core deferred. See [active order](../engineering/R34_ACTIVE_WORK_ORDER.md).
