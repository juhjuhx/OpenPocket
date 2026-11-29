# Gate A2 驗證回執 — Live Runtime Contract Closure

日期：2026-11-29 · 角色：單一 Builder · 狀態：**REVIEW_PENDING**（等待 Owner 驗收，不進入 A3）

## 0. 基線（A2.01）

| 項目 | 實測 |
|---|---|
| HEAD（預期＝實際） | `96aa3f4bac061f42d6943f2239d0bca9960ec433` |
| 工作樹（起始） | 乾淨；`git fsck --full --no-dangling` exit 0；`shasum -a 256 -c SHA256SUMS` 全 OK；無 remote |
| Runtime | `opencode v2.4.2`，`/Users/huang/.opencode/bin/opencode`，SHA256 `9b6f58a81c3f151496f7001fd355020e9e92e9b89681fade4c6f100e09bc8e2e` |
| 工具鏈 | repo-local `go1.23.2 darwin/arm64`（官方 tar SHA256 已核對）；Node v26.13.1 |
| 邊界 | 未 re-init、未改寫歷史、未推遠端、未觸發 Actions、未合併、未改其他專案或全域環境 |

## 1. 真實契約（A2.02–A2.05）

取證方式：釘選 Runtime 的 `opencode api` operation 與本機 standalone HTTP API（Basic auth，憑證未寫入任何檔案）。原始回執在 `docs/evidence/r2-a2-contract/`，provider/model 回覆中的 API key 已全部遮罩。

| 項目 | v2.4.2 實際結構 |
|---|---|
| catalog | `{"location":{...},"data":[Model...]}`；Model keys = `id, modelID, providerID, type, name, compatibility, package, settings, capabilities, variants, time, cost, status, enabled, limit, family, headers`；**無 `tier` 欄位**（不可臆測）|
| model 欄位 | `status=active`、`enabled=true`（431/431）；`cost=[{input,output,cache:{read,write}}]`；`capabilities={tools,input,output,temperature}`；`limit={context,input,output}`；`variants=[{id,settings}]` |
| session.create | body `{"location":{"directory":...},"agent":...,"model":{"id":...,"providerID":...}}`；回應 `{"data":{"id":"ses_..."}}`（无直接 `id`）|
| session.prompt | body `{"text":...}`；回應 message `{id,type:"user",payload:{text},delivery:"steer"}`；**僅代表已入隊** |
| 完成判定 | `POST /api/experimental/session/{id}/wait` → `GET .../message`：`user` → `assistant(content=[{type:"text",text}],finish:"stop")` → `idle(outcome:"succeeded")` |
| switchModel | body `{"model":{"id":...,"providerID":...}}`；session.get 顯示新 model 與 `variant:"default"` |
| interrupt | 回應 `{"interrupted":true|false}`；idle session → false；busy session → true，之後 `idle.outcome="interrupted"`、`assistant.finish="error"` |
| permission | `GET /api/permission/request`、`/api/form` 皆為空；本次無待核准事件（不偽造 permission 事件）|

## 2. 零費用政策與真實模型（A2.04、A2.07）

- Bridge 只接受 `providerID ∈ {opencode, opencode-go}`、`status active/alpha/beta`、`enabled=true`、每筆 cost 的 input/output/cache.read/cache.write 全為 0；未知價格停止。
- 真實可用：`opencode/hy4-flash-free`（synthetic `OPENPOCKET_A1_OK`、`OPENPOCKET_A2_OK`）與 `opencode/seaglass-alpha-free`（`OPENPOCKET_A2_SEAGLASS_OK`、`OPENPOCKET_A2_BRIDGE_OK`、`OPENPOCKET_A2_PERF_OK`），兩者 cost=0。
- 真實阻斷：`opencode/deepseek-v4.1-flash-free` catalog 標 zero-price 且 active，但執行回 `error.type=provider.free-limit`、`status=429`、`message="Free usage limit reached…"` → 記錄阻斷，**未改為付費模型**。
- 未因名稱含 free 就放行；未共享／規避配額。

## 3. 狀態語意與錯誤回歸（A2.08–A2.10、A2.12）

- `/pocket/send` 回 `state=admitted`（不是成功）；`/pocket/messages` 回 `pending`、`messages`、`outcome`；`/pocket/stop` 回 `interrupted` 布林（不是「已停止」）。
- 真實 interrupt 實測：idle → `{"interrupted":false}`；busy → `{"interrupted":true}` 且 idle outcome=interrupted。
- 真實 free-limit 429 被 bridge 以 outcome/error 呈現，未自動重送。
- Fixture（明確標記、非真實 Provider 故障）覆蓋 403/429/502、連線中斷、timeout、重複送出：`TestNoAutomaticReplayAfterRateLimit`、`TestRuntimeTimeoutIsExplicitAndNotRetried`、`TestBridgeDisconnectDoesNotCreateSession`。

## 4. 真實 Bridge E2E（A2.11）

`docs/evidence/r2-a2-bridge-e2e.txt`：Bridge 127.0.0.1:8899 → OpenCode standalone 127.0.0.1:49375，workspace 為 repo-local `.gate-a1/workspace`，agent=plan。
關聯：`session=ses_dd80f7cc2ffeCq4dxCQMxeXxim`、`providerID=opencode`、`model=seaglass-alpha-free`、`cost=0`、`outcome=succeeded`、assistant text=`OPENPOCKET_A2_BRIDGE_OK`。
Bridge 正確區分 admitted → running → succeeded。未使用 mock 冒充 live。

## 5. Fast-Anything 少量對照（P1）

`docs/evidence/r2-a2-perf.txt`：同 Runtime／模型／workspace，2 秒輪詢得 TTFT 約 11 秒、總延遲 9.9 秒（Runtime 時間戳）、Bridge RSS 約 7–11 MB、CPU 近 0。
口徑：首次 input 101582～155600；同 workspace 後續 input=274、cache.read=157184（prompt caching，**不是模型變快**）。Bridge 公開 API 無法拆分 instructions／plugins／skills／tool descriptions／session context 的 token 組成 → 列為 blocker。無實測熱點，不引入 Rust、不新增常駐服務。

## 6. 缺陷與最小修復（Alibaba OpenCodeReview 方法：deterministic inventory → 分組 → 語義 → 定位/回歸）

| ID / severity | file:line | 根因 | 最小修復 | 回歸證據 |
|---|---|---|---|---|
| A2-F1 high | `runtime.go` models() | 猜測 direct/models/nested catalog 分支不符合 v2.4.2 | 只接受 `data[]`，其餘.fail-closed | `TestModelsRejectBareArrayAndModelsWrapper` RED→GREEN |
| A2-F2 high | `runtime.go` create() + `main.go` | create 未帶 location，session 落到家目錄（實測發現並已刪除誤建 session）| `Location` 欄位、`location.directory`、live 模式限制 workspace 必在目前 repo | `TestCreateSendsRepoLocalLocationAndUsesDataID`；E2E location 實證 |
| A2-F3 high | `runtime.go` create() | 接受非 v2 的直接 `id` 回執 | 只認 `data.id` | `TestCreateRejectsDirectIDWithoutData` |
| A2-F4 medium | `runtime.go` Message/messages() | 丟棄 `finish`／`error`，失敗被當普通完成 | 保留欄位、解析 error.message | `TestMessagesSurfaceFailureOutcomeAndAssistantError` |
| A2-F5 medium | `server.go` stop | 把 interrupt requested 當成功停止 | 回傳 `interrupted` 確認，最終狀態交 messages | `TestBridgeReportsInterruptConfirmedNotStopped` |
| A2-F6 low | `web/app.js` poll | assistant error 無 text 被濾掉 | 補 notice 顯示 `x.error` | `node --check` + fixture 語意 |
| A2-F7 medium | 既有 `*_test.go` fixture | session create 回執非真實形狀 | 改為 `{"data":{"id":...}}` | 全套 tests/race 綠 |

## 7. Fresh verify

`docs/evidence/r2-a2-fresh-verify.txt`：`go test` / `-race` / `-cover`（76.5%）/ `go vet` / `node --check` / `go build` 全 exit 0。

## 8. 阻斷與 A3 建議

| ID | 阻斷 |
|---|---|
| B-A2-1 | Permission／form 事件本次無待處理請求，未做 approved/denied 雙向事件契約；需受限 agent 主動觸發工具核准後補測。 |
| B-A2-2 | Runtime 內部 token 拆分（instructions/plugins/skills/tool descriptions/context）需 Runtime 統計或 trace，公開 API 不足。 |
| B-A2-3 | A3 durable journal／event cursor／重啟 resume 未做（本輪明確不提前大規模實作）。 |
| B-A2-4 | 外部 Alibaba OpenCodeReview CLI／獨立 Reviewer 未裝或未授權；本輪為本地方法論與 independent self-review，不宣稱執行過上游工具。 |

A3 建議：以真實 `session.message.list` cursor（`data[].id` + `cursor.next/previous`）建立 journal；把 `outcome`／`finish`／`error` 寫入事件記錄；重啟後用 session.get + messages 復原而非重送；保留 `admitted ≠ succeeded` 語意。

## 9. 封存（PKG-01／PKG-02）

PKG-01：`git bundle create dist/openpocket-gate-a2.bundle --all` + `git bundle verify` + 獨立目錄還原測試。
PKG-02：先完成 source/governance commit、確認乾淨工作樹，再編譯正式二進位，並以 `go version -m` 核對 `vcs.revision` 等於最終 HEAD、`vcs.modified=false`。
ZIP、bundle、二進位及其 SHA256 記錄在**外部** `dist/RELEASE.txt`，避免 Commit 與 manifest 循環依賴。
