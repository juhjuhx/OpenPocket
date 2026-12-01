# MOBILE_V2_CONTRACT_MATRIX.md — 官方 Android V2 vs OpenPocket Runtime（R12）

> 日期 2026-12-01；Builder DSH。左側為官方 Android @ pinned SHA `cc38316` 的可觀察 Source 事實；右側為 OpenPocket @ `8812c46` 產品基線 / `1622c4d` HEAD。**不是** endpoint 同名即相容；未做 live 互通（見 P0-E）。

## 1. 架構與信任邊界（根本差異）

| 面向 | 官方 OpenCode Android | OpenPocket V2 |
|---|---|---|
| Client | Native Kotlin/Compose，直接連 OpenCode V2 Server | WebView 工作台 → Go Bridge :8787 → OpenCode 2.4.2 :4096 |
| Policy enforcement | 無 Go Bridge 政策層 | `router.eligible()` 零價格限制、Journal request admission、任務狀態機、Permission 流程全在 Go Bridge |
| 直連風險 | — | 官方 App 若直連正式 Runtime，會**繞過**上述政策層 |
| 本機認證 | OpenCodeServer username/password → `Authorization: Basic base64(u:p)`；pairing token `<expiry>.<signature>` | WebView→Bridge：`POCKET_LOCAL_AUTH=required`，realm `OpenPocket local`；Bridge→OpenCode：`OPENCODE_SERVER_PASSWORD` |
| Origin/loopback | `matchesOrigin()` 比 scheme/host/effective port；`validatePairing()` 拒純 loopback（line ~79）；manual entry 可用 | server.go 設 loopback-only + Origin 檢查 + CSP；Bridge 只聽 127.0.0.1 |
| 經典相连 | pairing `opencode pair --remote` / `/pair` / `opencode://` deep link | 無 pairing；Connected Remote 為選配 HTTPS/VPN |

## 2. Endpoint 對照（方法 / path / 副作用 / 2.4.2 支援）

| Endpoint | 官方 Android 預期 | OpenPocket 現況 | 判定 |
|---|---|---|---|
| `GET /api/info` | 連線/版本探測（LiveConnection） | Go Bridge 無 `/api/info` route | 官方預期、**OpenPocket 未暴露** → GAP |
| `GET /api/session` | LiveSessions list，REST snapshot authoritative | Bridge 未直接暴露；`/pocket/tasks` 由 Journal 合成（非 raw session list） | 語意不同 → GAP |
| `POST /api/session` | 建立 session | `runtime.create()` 呼叫（bridge 后端），工作台經 `/pocket/send` | 后端相容、前端契約不同 → PARTIAL |
| `GET /api/session/{id}` | session metadata | `runtime.verifySessionLocation()` 呼叫；Bridge 無對外 route | PARTIAL |
| `GET /api/session/{id}/message` | LivePrompts / snapshot + SSE invalidate | `runtime.messages()` → `order=desc&limit=100` → `/pocket/messages` | PARTIAL（Bridge 重新封裝） |
| `GET /api/model` | LiveCatalog model list | `runtime.models()` → `/api/model` → `eligible()` 零價格過濾 | 后端相容；**OpenPocket 會擋未知價格** → DIVERGENT |
| `GET /api/event` | SSE events（LiveEvents） | Go 無 SSE proxy；用 polling `/pocket/messages` | 契約不同 → GAP |
| `POST /api/session/{id}/prompt` | 送出 prompt | `runtime.promptWithID()` 帶 client msg id（冪等） | 后端相容；idempotency 為 OpenPocket 額外欄位 → PARTIAL |
| `POST /api/session/{id}/interrupt` | 中斷 | Go `/pocket/stop` → 本地 process stop，**非** V2 interrupt endpoint | 不同 → GAP |
| Permission / Form | LiveEvents 的 permission request / form | Go 自己維護 Permission 卡（`/pocket/permissions`、`/pocket/permission/reply`），寫入 Journal taint | 不同狀態機 → DIVERGENT |
| Pairing | `opencode pair --remote` / pairing token / deep links | 無 | GAP |
| HTTP Basic auth | username/password 或 pairing token | Bridge 有兩段不同 Basic（realm 隔離；OpenCode 密碼不給官方 App） | 形式上皆 Basic、憑證隔離 → DIVERGENT |

官方 Android 另使用但 OpenPocket 未觸及：`/api/agent`、`/api/command`、`/api/skill`、`/api/mcp`、`/api/integration`、`/api/fs/read`、`/api/fs/find`、`/api/experimental/*`、`/api/session/{id}/compact|fork|revert|inbox|export|wait|agent|model|background|command|view`。完整列表見 `UPSTREAM_MOBILE_LOCK.json`（由 pinned SHA source grep 取得）。

## 3. 證據
- 官方 endpoint / auth：`server_src_main_kotlin_ai_opencode_server_*.kt`（本地 `.toolchain/r12-upstream/`）。
- OpenPocket：`runtime.go:24-28` path 驗證（`^ses[a-zA-Z0-9_-]{1,200}$`）、`:72` models、`:105` create、`:200` promptWithID、`:279` messages；`server.go:237-928` `/pocket/*` routes、`:972-995` loopback/Origin/CSP；`policy_local.go` realm `OpenPocket local`；`PROVIDER_ACTIVATION.md`（零價格 authoritative）；`R11_ACTIVATION_STATE.json`（外部 gate）。
- 功耗：**無 live 互通測試**；以上為 source-level contract analysis，不宣稱相容性已驗證。

## 4. 裁決
官方 Android 與 OpenPocket **只在底層 OpenCode 2.4.2 Session/Model API 部分重疊**；frontend contract、policy 層、認證、事件傳遞、Permission 狀態機皆不同。不可「同名即相容」直接替換。任何整合須走 ADR-MOBILE-INTEROP.md 的受限介面方案，且不得把正式 Runtime 密碼交給官方 App。
