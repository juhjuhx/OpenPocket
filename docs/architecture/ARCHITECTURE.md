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

## Gate A2（2026-11-29）：真實 v2.4.2 契約閉環

```mermaid
flowchart TD
  subgraph V1[CLI 驗證 opencode api]
    C1[provider.list / model.list] --> C2[session.create location.directory]
    C2 --> C3[session.prompt text]
    C3 --> C4[experimental.session.wait]
    C4 --> C5[session.message.list / switchModel / interrupt]
  end
  subgraph V2[Go Bridge 驗證]
    B1[/pocket/send admitted/ --> B2[/pocket/messages outcome/]
    B2 --> B3[/pocket/stop interrupted bool/]
  end
  subgraph V3[真實 Provider 驗證]
    P1[opencode/seaglass-alpha-free · cost 0] --> P2[outcome=succeeded]
    P3[opencode/deepseek-v4.1-flash-free] --> P4[429 provider.free-limit]
  end
  subgraph V4[Fixture 驗證 非真實故障]
    F1[403/429/502] --> F2[disconnect/timeout/duplicate]
  end
  C5 --> B1
  B1 --> P1
  P2 --> B2
  P4 --> B2
  F2 --> B3
```

```mermaid
flowchart LR
  subgraph Before[A2 前]
    a[猜測 catalog: direct/models wrapper] --> b[create 無 location → 家目錄]
    b --> c[丟棄 finish/error/outcome]
    c --> d[interrupt 只回 requested]
  end
  subgraph After[A2 後]
    e[嚴格 data schema] --> f[location.directory + repo-local 檢查]
    f --> g[Message.Finish/ErrorText/Outcome]
    g --> h[interrupted 確認 + 最終狀態由 messages]
  end
  a --> e
  d --> h
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title 里程碑與建置狀態（A2 REVIEW_PENDING）
  section 已完成
  A1 runtime pin :done, 2026-11-29, 1d
  A2 contract + bridge E2E :done, 2026-11-29, 1d
  section 待人工審核
  Gate A2 review :milestone, 2026-11-30, 1d
  A3 durable journal :2026-12-01, 3d
  A4 human acceptance :milestone, 2026-12-05, 1d
```

A2 移除未符合 v2.4.2 的 catalog 相容分支；所有 session 必須綁 repo-local workspace。Provider 403/429 與 free-limit 屬真實服務狀態，不自動重送、不切付費。Permission 事件在本次 workspace 無待處理請求；未以 credential fixture 冒充實測。

## Gate A2.1（2026-11-30）：Targeted Closure

```mermaid
flowchart TD
  subgraph Boundary[工作區邊界]
    W1[POCKET_RUNTIME_WORKSPACE] --> W2[EvalSymlinks repo + workspace]
    W2 --> W3[Rel 必須在 repo 內]
    W3 --> W4[Runtime location 比對]
  end
  subgraph Price[零價契約]
    P1[catalog cost] --> P2[input/output 指標存在且為 0]
    P2 --> P3[cache.read + cache.write 皆存在且為 0]
    P3 --> P4[未知價格 → 停止路由]
  end
  subgraph Admission[受理語意]
    A1[prompt 200] --> A2[admission.id + sessionID + delivery]
    A2 --> A3[admitted ≠ succeeded]
    A3 --> A4[中斷 ack 必須有 boolean interrupted]
  end
  W4 --> A1
  P4 --> A1
```

```mermaid
flowchart LR
  subgraph Before[A2.1 前]
    x[cache 僅 read=0 也放行] --> y[Abs 接受 symlink 越界]
    y --> z[{} 也算 admitted]
    z --> w[interrupt 缺欄位當 false]
  end
  subgraph After[A2.1 後]
    a[read+write 皆需為 0] --> b[EvalSymlinks+Rel canonical]
    b --> c[admission 身分驗證]
    c --> d[interrupt *bool 必填]
  end
  x --> a
  w --> d
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title A2.1 / A3 里程碑與建置狀態
  section 完成
  A2 REVIEW_PENDING :done, 2026-11-29, 1d
  A2.1 targeted closure :done, 2026-11-30, 1d
  section 待審核與接續
  A2.1 REVIEW_PENDING :milestone, 2026-12-01, 1d
  A3 durable journal + recovery :2026-12-02, 4d
  A4 human acceptance :milestone, 2026-12-07, 1d
```

A3 設計要項已於 Gate A3 實作；以下為落實後的全域資料流、依賴前後對比與里程碑／建置管線三圖。

## Gate A3（2026-11-30）：Durable Task & Recovery

```mermaid
flowchart TD
  UI[web/app.js] -->|clientRequestID| BRIDGE[Go Bridge /pocket/send]
  BRIDGE -->|intent prepared| JOURNAL[(atomic JSON journal)]
  BRIDGE -->|create + promptWithID| RT[(pinned OpenCode v2.4.2)]
  RT -->|admission id / delivery| BRIDGE
  BRIDGE -->|admitted| JOURNAL
  RT -->|messages + cursor| REC[reconcileTimeline]
  REC -->|admission 之後的 idle| JOURNAL
  JOURNAL -->|/pocket/tasks| UI
  REC -->|/pocket/messages| UI
  UI -->|refresh / resume| BRIDGE
```

```mermaid
flowchart LR
  subgraph Before[A3 前]
    x1[in-memory sessions map] --> y1[重啟即丟失]
    x2[limit=100 固定窗口] --> y2[完成事件落在窗口外]
    x3[prompt 200 即 admitted] --> y3[身分未保存]
  end
  subgraph After[A3 後]
    a1[versioned atomic journal] --> b1[重啟還原 session/task]
    a2[真實 cursor 向舊頁對帳] --> b2[103 筆仍關聯 admission]
    a3[promptWithID + 完整身分] --> b3[admitted ≠ succeeded]
  end
  x1 --> a1
  x2 --> a2
  x3 --> a3
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title A3 / A4 里程碑與建置管線
  section 完成
  A3 P0 contracts :done, 2026-11-30, 1d
  A3 journal store :done, 2026-11-30, 1d
  A3 cursor + reconcile :done, 2026-11-30, 1d
  A3 bridge + UI :done, 2026-11-30, 1d
  A3 fresh verify + ZIP :done, 2026-11-30, 1d
  section 待審核
  A3 REVIEW_PENDING :milestone, 2026-12-01, 1d
  A4 human acceptance :2026-12-02, 3d
```

限制：permission/form 真雙向測試 BLOCKED（真實環境 0 pending 事件）；不宣稱 exactly-once 或 OS sandbox；SQLite 未引入，無 ADR。完整產物功能留 Gate D。

## Gate A3 Closure：統一身分與穩定終態

```mermaid
flowchart TD
  UI[web/app.js] -->|taskID + requestID + turn| BRIDGE[Go Bridge]
  BRIDGE -->|intent before side effect| J[(v2 journal: Tasks / Requests / Active)]
  BRIDGE -->|promptWithID expected| RT[(OpenCode v2.4.2)]
  RT -->|admission id| BRIDGE
  BRIDGE -->|admitted ≠ succeeded| J
  RT -->|messages + cursor| REC[reconcileAndPersist]
  REC -->|only idle after admission| J
  J -->|/pocket/tasks + /pocket/messages| UI
  UI -->|refresh / resume| BRIDGE
```

```mermaid
flowchart LR
  subgraph Before[A3 Closure 前]
    x1[Task ID = Request ID] --> y1[第二輪不同內容回 409]
    x2[map 迭代選 Session 第一筆] --> y2[六次查詢 one/two 漂移]
    x3[checkpoint 提前中止分頁] --> y3[succeeded 倒退 unknown]
  end
  subgraph After[A3 Closure 後]
    a1[Task + Request + Turn + Admission] --> b1[每輪新 requestID；重試沿用]
    a2[Active session -> requestID] --> b2[明確活動 Turn]
    a3[只認 admission 後 idle] --> b3[terminal 不倒退]
  end
  x1 --> a1
  x2 --> a2
  x3 --> a3
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title A3 Closure 建置管線
  section 完成
  RED 反例重現 :done, 2026-11-30, 1d
  v2 journal + migration :done, 2026-11-30, 1d
  admission recovery :done, 2026-11-30, 1d
  UI + browser E2E :done, 2026-11-30, 1d
  fresh verify + ZIP :done, 2026-11-30, 1d
  section 待審核
  REVIEW_PENDING :milestone, 2026-12-01, 1d
```

R01–R06 已收官；permission/form 真雙向仍 BLOCKED（有 bounded 證據），不宣稱 exactly-once 或 OS sandbox。

## A3 Final Closure：Journal 為唯一狀態來源

```mermaid
flowchart TD
  SEND[/pocket/send] --> IDEM[既有 requestID 直接回 reused]
  SEND --> LOOK[lookupOrRestore + refreshSession]
  LOOK -->|pending| REJ[409 不寫 Journal]
  LOOK -->|terminal| RES[reserve new request 後才送 prompt]
  RES --> RT[(Runtime)]
  RT -->|502| UNK[unknown + expected admission]
  UNK --> RESUME[/pocket/resume]
  RESUME --> SYNC[refreshSession: 終態同步]
  SYNC --> NEXT[下一輪立即可送]
  PERM[GET /permission] --> AWAIT[awaiting_permission]
  AWAIT --> REPLY[approve->once / deny->reject]
  REPLY --> RT
```

Send 順序調整為「冪等 → 解析／鎖定既有 Session → 檢查 pending → reserve → 副作用」；reservation 後任何失敗皆明確轉 `failed`/`unknown`。`repairDanglingPrepared` 標記舊 prepared 為 failed，不重送。Permission pending 納入 messages/resume 對帳，reply 綁定 Session 與指定 request。Journal v2 schema 未改變。

## Gate A4：Release Baseline

```mermaid
flowchart TD
  P[permission list/reply] --> OWN[Journal Session + workspace ownership gate]
  OWN -->|foreign| R404[404]
  OWN -->|owned| API[v2.4.2 once/reject]
  API --> REC[reconcile -> 真實終態]
  S[send] --> L[lock session]
  L --> TX[journal transaction: reqID + payload]
  TX -->|existing| IDEM[reused=true]
  TX -->|new| EXEC[promptWithID]
```

Permission ownership 與 Request ID 唯一性都在 Journal 交易／所有權檢查內完成；UI 不再硬寫 running，改走既有 resume/messages。五平台 cross-build 成功，實際執行僅 darwin/arm64；其餘標 NOT RUN。Journal v2 未變、無新增依賴。

## Gate B1：Android Connected Client

```mermaid
flowchart LR
  A[MainActivity Java] --> W[WebView same-origin HTTPS]
  W -->|Basic Auth prompt| B[Go Bridge private TLS]
  B --> R[(OpenCode v2.4.2)]
  A --> S[SAF chooser callback]
  S -->|explicit text quote| W
  W -->|messages/tasks| B
```

B1 保留 Java 原生 Activity + WebView，無新 UI 框架、無 unrestricted JS bridge、無廣域儲存權限。Permission 狀態在 Bridge 以 Journal ownership + Runtime location 雙檢查；`/pocket/messages` 以真實 pending list 決定 awaiting/running/terminal，`refreshSessionLocked` 確保單一狀態來源。Emulator 實際執行限於 APK 安裝、Activity 冷啟動、連線頁、TLS 信任路徑（無 bypass）、invalid URL、背景前景與橫屏；私人 HTTPS handshake、SAF 完整操作與實機皆 BLOCKED。

## R02：共用核心狀態契約

```mermaid
flowchart TD
  UI[web/app.js 單一 polling] --> B[Go Bridge /pocket/messages + /pocket/resume + /pocket/permission/reply]
  B --> P[Runtime permission list]
  B --> M[Runtime messages + cursor]
  B --> J[(Journal v2 Request state)]
  J --> B
  B --> UI
  P -->|pending > 0| AW[awaiting_permission]
  AW -->|all cleared + terminal event| T[succeeded / failed / interrupted]
```

```mermaid
stateDiagram-v2
  [*] --> Running
  Running --> AwaitingPermission: pending request
  AwaitingPermission --> Running: 錯（R02 前：resume 仍做 timeline reconciliation）
  AwaitingPermission --> AwaitingPermission: R02 後：仍有 pending
  AwaitingPermission --> Running: R02 後：pending 全清且無 terminal event
  AwaitingPermission --> Terminal: pending 全清且有 terminal event
  Terminal --> AwaitingPermission: 禁止（terminal 不被覆蓋）
```

B0 現況：Android standalone 靜態可行性完成，11 個 API 資產、9 筆 SHA256SUMS、GPG 簽章可驗證但 publisher identity 未信任；iroh glibc 模組需真機確認；真機／Termux BLOCKED。

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title R02 里程碑依賴
  section 完成
  B1 connected client :done, 2026-11-30, 1d
  B0 static feasibility :done, 2026-11-30, 1d
  R02 permission fix :done, 2026-11-30, 1d
  R02 evidence correction :done, 2026-11-30, 1d
  section 阻塞
  B0 real device + Termux :milestone, 2026-12-01, 1d
  B2 standalone decision :2026-12-02, 3d
```

## R03：Permission Reply 順序與 Mobile First 邊界

```mermaid
flowchart LR
  UI[WebView 單一 polling] --> B[Go Bridge reply/messages/resume]
  B --> OWN[Journal Session + workspace ownership]
  B --> L[Runtime permission list]
  B --> T[Runtime messages + cursor]
  L --> S{剩餘 pending?}
  S -->|有| AW[awaiting_permission 不查 timeline]
  S -->|無| REC[reconcileAndPersist -> terminal]
  REC --> J[(Journal v2)]
  AW --> J
  J --> UI
```

```mermaid
stateDiagram-v2
  [*] --> Running
  Running --> AwaitingPermission: pending request
  AwaitingPermission --> AwaitingPermission: reply 其一但仍有 pending
  AwaitingPermission --> Terminal: pending 全清且有 terminal event
  AwaitingPermission --> Running: pending 全清且仍執行
  Terminal --> AwaitingPermission: 禁止
  AwaitingPermission --> Uncertain: pending 查詢失敗 (502)
  Uncertain --> AwaitingPermission: 人工重查
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title R03 里程碑依賴
  section 完成
  R03 RED distinct permissions :done, 2026-11-30, 1d
  R03 reply order fix :done, 2026-11-30, 1d
  C1 ADR draft :done, 2026-11-30, 1d
  section 待補／阻塞
  Reviewer canonical package :2026-12-01, 1d
  B0 authorized device + Termux :milestone, 2026-12-01, 1d
  B2 standalone decision :2026-12-02, 3d
```

## R04：三種執行模式與交付 manifest

```mermaid
flowchart TD
  subgraph Modes[產品模式]
    AS[Android Standalone: 原版 OpenCode v2.4.2 本機 Runtime]
    DP[Direct Provider: iOS/Android 原生聊天 + 合法 BYOK]
    CR[Connected Remote: 選配私人 HTTPS 工作台]
  end
  AS -->|B0 真機前置| J[(Journal v2 + Go Bridge)]
  DP -->|ADR + Owner 裁決| C[概念契約 Task/Request/Turn]
  CR --> J
  J --> UI[Material 1 / 暖白苔綠 / 輕量 Context Harness]
```

```mermaid
flowchart LR
  subgraph Before[R03 manifest]
    A[155 entries] --> B[漏 6 tracked files]
  end
  subgraph After[R04 manifest]
    C[git ls-files full set] --> D[排除 SHA256SUMS / cache / dist / 私鑰]
    D --> E[161 entries; 路徑集合比對一致]
  end
  B --> E
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title R04 Gate 依賴
  section 完成
  Manifest correction :done, 2026-11-30, 1d
  Mode unification :done, 2026-11-30, 1d
  section 阻塞／待裁決
  R04 canonical ZIP :2026-12-01, 1d
  Android authorized device :milestone, 2026-12-01, 1d
  C1 Direct Provider approval :2026-12-02, 1d
  B2 / iOS implementation :2026-12-03, 5d
```

## R05：Android Standalone Runtime（研究）

全域架構：

```mermaid
flowchart TD
  UI[OpenPocket WebView UI] --> BRIDGE[Go Bridge / Journal v2]
  BRIDGE --> API[OpenCode HTTP API 127.0.0.1]
  API --> HOST[Android Runtime Host: install/start/stop/health/logs/workspace]
  HOST --> PROOT[PRoot + musl rootfs]
  PROOT --> OC[Official OpenCode 2.4.2 musl binary]
  OC --> PROV[Legal Provider / BYOK]
```

APK Runtime Host 與 Go Bridge 連線：

```mermaid
flowchart LR
  APK[Androc OC APK reference] --> NATIVE[lib/arm64-v8a: libproot, libld_musl, libopencode2_bin]
  APK --> ASSET[assets/runtime/rootfs.tar.zst]
  NATIVE --> SVC[Foreground service: LocalServerService]
  SVC --> PROOTCMD[prootCmd: bind $HOME + minimal mounts]
  PROOTCMD --> SERVER[opencode serve 127.0.0.1:4096]
  SERVER --> GO[Go Bridge on-device (future)]
  GO --> UI[OpenPocket UI]
```

Runtime 啟停狀態：

```mermaid
stateDiagram-v2
  [*] --> Stopped
  Stopped --> Installing: ensure rootfs
  Installing --> Starting: proot + opencode serve
  Starting --> Healthy: health check
  Healthy --> Stopping: user stop
  Stopping --> Stopped
  Starting --> Unknown: timeout / no evidence
  Unknown --> Stopped: manual stop, no auto-retry
```

App-private storage 與模式：

```mermaid
flowchart TD
  APP[app-private files/] --> HOME[files/home = $HOME]
  APP --> CORE[files/runtime-core/rootfs]
  APP --> LOGS[files/logs]
  HOME --> WS[workspace]
  HOME --> CFG[.config/opencode]
  MODES[Standalone / Direct / Connected] --> APP
```

新舊差異與風險對照：

```mermaid
flowchart LR
  A[Spectra010s Bionic + Termux] -->|iroh glibc 風險 / 需 Termux| B[Androc PRoot + Alpine musl]
  B -->|無 Termux / 官方 musl v2.4.2| C{研究候選}
  C -->|emulator 無啟動證據| D[DEVICE_BLOCKED / INCONCLUSIVE]
  C -->|GPL LGPL 義務 + publisher 信任| E[Owner 裁決]
```

所有圖均反映**研究狀態**；未建立 OpenPocket Standalone Preview APK，也未把 Androc UI 帶入產品。

## R06：Runtime 啟動定位與 Host Probe

全域與執行鏈：

```mermaid
flowchart TD
  UI[OpenPocket UI / Probe UI] --> BRIDGE[Go Bridge / Journal v2]
  BRIDGE --> API[OpenCode HTTP API 127.0.0.1:4096]
  API --> HOST[Android Runtime Host Probe]
  HOST --> PREP[Rootfs preparation + native libs]
  PREP --> PROOT[PRoot process, App UID]
  PROOT --> OC[Official OpenCode 2.4.2 musl]
  OC --> PROV[Legal Provider / BYOK]
```

Runtime 啟動狀態（R06 checkpoint 實際路徑）：

```mermaid
stateDiagram-v2
  [*] --> BootCompleted
  BootCompleted --> ApkInstalled
  ApkInstalled --> ActivityLaunched
  ActivityLaunched --> ConnectUiReady
  ConnectUiReady --> LocalServerService: 本機按鈕 (not captured in R06)
  LocalServerService --> ProotStarted: observed u0_a208 libproot.so
  ProotStarted --> OpenCodeStarted: observed libopencode2_bin.so
  OpenCodeStarted --> HttpHealth: NOT VERIFIED
  HttpHealth --> Stopped: NOT VERIFIED
  ProotStarted --> Unknown: harness timeout / no checkpoint
```

Host Probe 與正式產品邊界：

```mermaid
flowchart LR
  EXP[experiments/android-runtime-host] -->|PROBE_BUILD_VERIFIED| APK[Probe APK]
  APK --> NATIVE[real native libs + rootfs]
  APK --> SAFE[loopback only / no root / no exported provider]
  EXP -->|NOT PROMOTED| PROD[OpenPocket product source unchanged]
```

R06 只新增隔離實驗與文件；Go Bridge、Journal v2、共用前端、targetSdk 35 與 OpenCode 2.4.2 均未改變。

## R07：Runtime / Bridge / UI 全域資料流

```mermaid
flowchart TD
  UI[Probe UI] --> OC[OpenCode 2.4.2 loopback 4096]
  UI --> BR[Go Bridge ARM64 loopback 8787]
  BR --> OC
  BR --> J[(Journal v2 in app-private repo)]
  OC --> HOST[PRoot + Alpine musl rootfs]
  HOST --> NAT[ARM64 native libs in nativeLibraryDir]
  J --> UI
```

新舊宿主模組與依賴差異：

```mermaid
flowchart LR
  R06[R06 probe: OpenCode host] --> R07[R07 probe: + Go Bridge ELF]
  R06 --> FIX[Correct zstd repack: xz -dc then zstd]
  R07 --> AUTH[Two auth boundaries: UI/BR and BR/OC]
  R07 --> NOT[Not promoted to product: no EMULATOR_*_VERIFIED]
```

Runtime Start/Health/Stop/Restart 與建置里程碑：

```mermaid
stateDiagram-v2
  [*] --> BuildVerified
  BuildVerified --> ApkInstalled
  ApkInstalled --> ActivityReady
  ActivityReady --> PrepareTapped
  PrepareTapped --> RootfsFailed: R06CorruptedTAR corrected in R07
  PrepareTapped --> RootfsReady: NOT VERIFIED on device
  RootfsReady --> StartTapped
  StartTapped --> AuthHealth: NOT VERIFIED
  AuthHealth --> BridgeStarted: PACKAGED_NOT_EXECUTED
  BridgeStarted --> Restarted: NOT VERIFIED
  Restarted --> Stopped: NOT VERIFIED
```

R07 動態結果停在 `PrepareTapped` 之後的 timeout；所有圖反映實際狀態，不把 build 當成 runtime 通過。




## R09｜Android Standalone Preview

R09 把 R08 已驗證的 Runtime 能力收斂成正式產品路徑，並補上 R08 遺留的本機存取控制缺口。

```mermaid
flowchart TD
  subgraph Device["Android 裝置（arm64）"]
    MA["MainActivity<br/>模式選擇 / 啟動序列"] --> RT["OpenPocketRuntime<br/>prepare / start / bridge"]
    RT --> PR["libproot.so<br/>PRoot + Alpine musl"]
    PR --> OC["libopencode2_bin.so<br/>OpenCode 2.4.2<br/>127.0.0.1:4096"]
    RT --> BR["libopenpocket_bridge.so<br/>Go stdlib<br/>127.0.0.1:8787"]
    BR -->|"Basic: pocket:<secret><br/>realm OpenPocket local"| OC
    MA --> WV["WebView<br/>onReceivedHttpAuthRequest"]
    WV -->|"GET / (公開外殼)"| BR
    WV -->|"GET/POST /pocket* (Basic)"| BR
    BR --> JN["Journal v2<br/>.gate-a1/journal.json"]
  end
  OWNER["Owner / Reviewer"] -.->|"REVIEW_PENDING"| MA
```

資料流要點：
- 憑證只在 App process 與 Bridge process 之間流動；WebView 透過平台 HTTP auth callback 取得，不經 JS、URL 或 log。
- OpenCode 與 Bridge 都只聽 `127.0.0.1`；`network_security_config` 僅對該位址開放 cleartext。
- Journal v2 由 Bridge 寫入 app-private 目錄，schema 未變更。

```mermaid
flowchart LR
  subgraph R08["R08 Probe（experiments/）"]
    PRT["ProbeRuntime.java"]
    PRA["ProbeActivity.java"]
    PRT --> PRA
  end
  subgraph R09["R09 產品（mobile/android）"]
    RT9["runtime/OpenPocketRuntime.java"]
    MA9["MainActivity.java"]
    RT9 --> MA9
  end
  PRT -->|"能力轉移（package 改名、新增 bridgeSecret/bridgeReady）"| RT9
  PRA -->|"改寫為工作台 host"| MA9
  PRT -.->|"保留作為底層診斷與回歸"| PRT
```

R08 的 Probe 保留，作為底層診斷與回歸入口；正式產品不再顯示 Prepare / Start / Health / Stop 四個按鈕。

```mermaid
stateDiagram-v2
  [*] --> ModeSelect
  ModeSelect --> Preparing: 開始本機工作台
  Preparing --> PrepareFailed: rootfs 失敗
  Preparing --> Starting: ROOTFS_READY
  Starting --> StartFailed: 無 pid
  Starting --> WaitingAuth: OpenCode 已啟動
  WaitingAuth --> AuthFailed: /api/model 非 200
  WaitingAuth --> StartingBridge: 200
  StartingBridge --> BridgeAuthFailed: /pocket/status 非 200
  StartingBridge --> Workbench: 200
  Workbench --> Workbench: 旋轉 / 背景（不重建）
  Workbench --> Stopped: BACK / 結束 App
  Stopped --> ModeSelect
  PrepareFailed --> ModeSelect: 重試
  StartFailed --> ModeSelect: 重試
  AuthFailed --> ModeSelect: 重試
  BridgeAuthFailed --> ModeSelect: 重試
```

狀態機反映實測行為：旋轉與背景切換不離開 `Workbench`（R09 修正前會退回 `ModeSelect` 並拆掉 Runtime）。

驗收狀態：`BUILT` / `INSTALLED` / `RUNTIME_VERIFIED` / `BRIDGE_AUTH_VERIFIED` / `WORKBENCH_VERIFIED` / `SESSION_PERSISTENCE_VERIFIED` 皆成立；`DEVICE_VERIFIED` 與 `LIVE_PROVIDER_VERIFIED` 不成立；`RELEASE_READY` 不成立（第三方 publisher 信任待裁決）。

## R10 產品路徑資料流（實測）
Launcher → `MainActivity`（模式選擇）→ `OpenPocketRuntime.prepare/start` → PRoot + Alpine musl + OpenCode 2.4.2（loopback 4096）→ 同機 Go Bridge（`POCKET_LOCAL_AUTH=required`，loopback 8787）→ WebView（原生 `onReceivedHttpAuthRequest`，realm `OpenPocket local`）→ `web/app.js` 的 `/pocket/*` fetch → Journal v2（durable）→ `POST /pocket/send` 的 idempotency replay 通過真實 WebView channel 驗證 state change（無推論）。

R10 模組依賴：僅 androidTest 增補（`StandalonePreviewE2ETest`，commit `dbf15e4`）；Go Bridge、Java Runtime Host、Web UI、Runtime assets 無變化 → 沿用 R09 APK，不出現 R10 新 APK。
R10 驗收里程碑：ANDROID_EMULATOR_PREVIEW_VERIFIED ✓ · ANDROID_DEVICE_VERIFIED ✗(BLOCKED) · LIVE_PROVIDER_VERIFIED ✗(NOT_RUN) · TURN_PERSISTENCE_VERIFIED ✗(NOT_RUN) · CONNECTED_VERIFIED ✗(INFRA_BLOCKED) · 16KB_RUNTIME_VERIFIED ✗(NOT_RUN) · INTERNAL_ALPHA_REVIEW_PENDING ✓ · RELEASE_READY ✗。
