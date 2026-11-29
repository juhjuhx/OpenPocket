# R2 架構與狀態｜Canonical

本輪是工程交接閉環，不是產品 RC。以既有 R1 原始碼增量重整。零第三方 Go 依賴；不將 OpenCode 或模型權重直接封包。本地交接驗收 C01–C07；完整產品 A–F 仍待實環境。

```mermaid
flowchart TD
  W[Desktop / Web / Android WebView / iOS Safari client] --> UI[Native HTML CSS JS]
  UI --> H[Go server.go: bounded HTTP, session coordination]
  H --> P[policy.go: local host / private HTTPS]
  H --> R[router.go: explicit price and capability filter]
  H --> A[runtime.go: pinned OpenCode contract candidate]
  A --> O[Original OpenCode Runtime - external]
  O --> M[User authorized model providers]
  O -. verified tool boundary pending .-> F[Scoped workspace + artifacts]
  UI -. planned .-> N[Optional PDF ASR local SLM tools]
```

| Layer | Source | Mechanism / reality |
|---|---|---|
| Native host | `mobile/android/`, `mobile/ios/` | Java WebView/JDK17 SDK35 Gradle; SwiftUI/SFSafariViewController/XcodeGen. Connected candidates, uncompiled. iOS external Runtime. |
| Kernel/Runtime | external OpenCode | Actual server/workspace/tool isolation depends on deployment; no internal model engine. |
| Network/API | `main.go`, `policy.go`, `server.go`, `runtime.go` | Go net/http, TLS basic auth single user, loopback origin checks, timeouts, bounded JSON, per-session lock, fixed upstream endpoints. No public API, no CORS bypass. |
| Domain | `router.go`, `server.go` | catalog + zero-price/capability filter, sticky selection, in-memory sessions up to 128, admission/unknown/poll/interrupt. No multi-provider orchestration, no automatic retry, no durable journal. |
| Presentation | `web/` | embed.FS, no framework, Material 1 CSS, DOM/textContent, local browser history, local attachment preview, object URL lifecycle. Native Go test and DOM fixture separate. |
| Tool contracts | `skills/` | Two original candidate manifests, not active plugins. Future: verified OpenCode skills/MCP, optional file/ASR/SLM tools. |
| Toolchain | `scripts/`, `.github/` | Go 1.22+ manifest; this host Go 1.23.2, Node syntax, Python browser tests, CGO=0 cross compilation. CI config only, not run remotely. |

```mermaid
flowchart LR
  subgraph R1[Before: R1]
    a[main.go: startup + router + adapter + HTTP] --> b[Global session mutex across network calls]
    c[UI: unbounded failed poll notices / init race]
  end
  subgraph R2[After: R2]
    d[main.go startup] --> e[server.go session + HTTP]
    e --> f[router.go pure selection]
    e --> g[runtime.go adapter]
    e --> h[policy.go access rules]
    e --> i[Registry lock only for lookup + per-session TryLock]
    j[UI: bounded attachments and history / status ready / manual re-query]
  end
  a --> d
  b --> i
  c --> j
```

No new module dependency/cycle; all Go files remain same package; no FFI. Network calls are outside registry mutex, only same-session operations serialized. Status read may return 409 while same-session operation busy; stop can be retried manually. Poll failure after 5 consecutive failed requests pauses and exposes manual re-query; unknown admission cannot auto replay. Runtime responses limited 8 MiB; requests 64 KiB/stop 4 KiB. Limit of 100 recent messages and non-durable registry are known correctness boundaries, Gate A. Local file selection is not an OS sandbox. Bridge does not authorize individual runtime tool actions; use restricted test agent and separate workspace before live operation. Runtime catalogue pricing is not a spending guarantee; BYOK disabled by default.

```mermaid
flowchart LR
  C[Local R2: source audit + tests + desktop build + Git ZIP] --> A[A: real Runtime + durable task]
  A --> B[B: Android build/device]
  A --> D[D: files + artifacts + UX]
  A --> C1[C: iOS simulator/device]
  A --> E[E: authorized provider/skills]
  B --> F[F: target profile + independent review + RC]
  C1 --> F
  D --> F
  E --> F
```

Gate definitions and exact work in TODO.md; manual approval between staged release packs. Do not infer actual product completion percentage from local test success. Architecture decisions: KEEP Go + vanilla DOM; keep private runtime; no forced Rust, no React/Vue framework; optional future tool adapters are process/local API boundaries rather than parallel Agent engines. Any change to these needs explicit approval.

## Gate A1 更新（2026-11-29）：Runtime 釘選與真實免費模型通道

```mermaid
flowchart TD
  U[使用者/工作區] --> B[Go bridge: 127.0.0.1:8787]
  B --> A[runtime.go: pinned OpenCode v2.4.2 contract]
  A --> S[opencode --standalone 隔離 workspace]
  S --> M[opencode/hy4-flash-free · cost=0 實測]
  S --> E[stats: providerID/model/tokens/cost 可追溯]
  M --> R[OPENPOCKET_A1_OK synthetic 回應]
```

```mermaid
flowchart LR
  subgraph Before[A1 前]
    x[猜測性 JSON shape] --> y[未釘選版本]
    y --> z[無真實模型/成本讀數]
  end
  subgraph After[A1 後]
    d[opencode v2.4.2 + bin SHA256] --> e[明確 provider/model]
    e --> f[standalone + plan agent 隔離]
    f --> g[synthetic prompt + cost=0 診斷]
  end
  x --> d
  z --> g
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title R2 里程碑（A1 已完成，其餘待人工審核）
  section 交接
  C01-C07 local closure :done, 2026-11-29, 1d
  section Gate A
  A1 runtime pin + free synthetic :done, 2026-11-29, 1d
  A2 contract tests :active, 2026-11-30, 2d
  A3 durable journal :2026-12-02, 3d
  A4 human acceptance :milestone, 2026-12-05, 1d
  section 其後
  Gate B/C/D/E/F :2026-12-06, 14d
```

A1 邊界：只釘選外部 Runtime 與驗證免費模型通道；Go 橋接仍不持有金鑰、不重造 Agent loop、不自動切換 Provider。阻斷與精確命令見 `docs/evidence/GATE-A1.md` §5。
