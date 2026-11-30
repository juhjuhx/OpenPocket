# Gate A3 驗證回執 — Durable Task & Recovery

日期：2026-11-30 · 角色：單一 Builder · 狀態：**REVIEW_PENDING**（不進入 A4 / Android / iOS）

## 0. 基線與裁決

- EXPECTED_HEAD（A2.1）：`40c2f2338c5b4502fb55c4834b278838ecc8e840`；起始工作樹乾淨、`git fsck` 0。
- Reviewer 裁決：`CONDITIONAL_APPROVAL_TO_A3`；A1/A2/A2.1 不重做，Runtime 仍釘 pin **opencode v2.4.2**、Go 1.23.2。
- 使用者裁決（一次列明後執行）：原子 JSON 快照（不引入 SQLite）／必要 `POCKET_REPO_ROOT`／permission 先探測否則 BLOCKED／最少 synthetic + fixture／單一 Gate 多小 commit。
- A3 commits（依序）：`9df6924`（契約）→ `556fc8a`（journal store）→ `13f55f8`（cursor/reconcile）→ `72d4048`（bridge 整合）→ `162bb1a`（UI + caller id）→ `9d7ea81`（額外覆蓋）。

## 1. P0 剩餘 Runtime 契約

| ID | 位置 | Reviewer 重現 | 最小修補 | 驗證 |
|---|---|---|---|---|
| Admission 身分 | `runtime.go` `promptWithID` | 只有 `id`、缺 `sessionID`/`delivery` 仍回 200 admitted | 要求 `id`/`sessionID`/`delivery` 皆非空且 `sessionID == 請求 session`；缺一即 fail-closed | `TestPromptAdmissionRequiresCompleteIdentity`（5 案例）GREEN |
| Session location | `runtime.go` `create` / `verifySessionLocation` | create/session.get 回傳錯誤 workspace 仍被接受 | `EvalSymlinks` + `Rel` 語意比較；缺 location 或不符即拒絕；`resume` 端點重新核對 | `TestCreateRejectsMismatchedRuntimeLocation`、`TestSessionGetRejectsMismatchedRuntimeLocation`、`TestResumeVerifiesRuntimeLocation` GREEN |
| Canonical repo root | `main.go` `resolveRepoRoot` | 直接拿任意 cwd 當 repo root | live 模式必要 `POCKET_REPO_ROOT`，解析符號連結並要求既有目錄；缺失即拒絕啟動 | `TestRepoRootRequiresExplicitCanonicalEnv` GREEN |
| 路徑邊界宣稱 | `main.go` / `journal.go` | 可能誤稱 sandbox | 文件明確標為**路徑邊界**，不宣稱等於 OS sandbox | GATE-A3.md、ARCHITECTURE.md |
| 既有政策 | `router.go` | — | 零價契約、模型選擇、不自動重送完全未改動 | 既有 32 個 A1/A2/A2.1 測試全綠 |

TDD：`r3-a3-red.txt`（compile-level + 行為 RED）→ `r3-a3-green.txt`（全部 GREEN）；P0 三項另以隔離 `httptest` HTTP fixture 重現，明確標記為 fixture。

## 2. Durable Task Journal（Go stdlib，無 SQLite）

- `journal.go`：`schemaVersion=1`，單一 versioned JSON 快照；`os.CreateTemp` → `Sync` → `Chmod(0600)` → `os.Rename` → 目錄 `Sync`，原子替換且無殘留暫存檔。
- `JournalStore.update` 以 mutex 序列化；寫入失敗時**回滾記憶體狀態**，避免記憶體宣稱磁碟沒有的內容。
- 毀損 journal：`openJournal` 回傳 `loadErr`，`/pocket/status` 顯示 `journal=unavailable`，`/pocket/send` 回 503 且**不重設檔案**、不送出 prompt。
- 最少欄位：`taskID`、`clientRequestID`、`runtimeSessionID`、`admissionID`、`providerID/modelID`、`workspace`、`delivery`、`state`、`createdAt/updatedAt`、`checkpoint`、`outcome`、`error`、`payloadHash`。
- 原則落實：意圖在 create/prompt 前落盤（`TestTaskIntentPersistedBeforeCreate`）；session mapping 在 prompt 前落盤；相同 `clientRequestID` 冪等、不同 payload 回 409；持久化失敗不宣稱 admitted；重啟由 `/pocket/tasks` 與 `/pocket/messages` 還原。
- 未引入 SQLite，因此**不需要 ADR**；TODO 中 SQLite 仍標為候選。

## 3. Recovery & Reconciliation

- 狀態：`prepared / submitting / admitted / running / awaiting_permission / stop_requested / succeeded / failed / interrupted / unknown`。
- `recovery.go` `messagesThrough` 使用真實 v2.4.2 cursor：**只帶 `?cursor=<token>`**（同時帶 `order`/`limit` 會回 400，已 live 驗證）；沿 `cursor.next` 向舊頁走，最多 12 頁。
- `reconcileTimeline` 只接受**出現在 admission user message 之後**的 idle；上一輪 idle 的 `succeeded` 絕不借用。`TestReconcileIgnoresPriorIdleOutcome`、`TestPaginationBeyond100KeepsAdmissionIdentity`（103 筆）GREEN。
- `stop` 先把 `stop_requested` 落盤才送 interrupt；ack 只代表 requested，終態由 messages 的 idle 決定（`TestStopPersistsStopRequestedBeforeInterrupt`、`TestStopTerminalConfirmation`）。
- 未知結果（timeout／斷線／502）保留 `unknown` 並保存 session id，**不自動重送**（`TestPromptFailureAfterCreateStaysUnknownWithoutResend`）；真實 synthetic 亦驗證。
- 不宣稱分散式 exactly-once；只宣稱本機 journal + 真實 Runtime 契約下的可驗證行為。

## 4. Caller-supplied prompt identity（已 live 驗證後採用）

`strings` 讀取釘 pin v2.4.2 內嵌 OpenAPI：`session.prompt` 支援呼叫端提供 `id`，同一 session 重送同 id 回傳原項目；跨 session 重用回 409。Live 探測：
- 新 id `msg_a3idem_<ts>`：兩次皆 200、回傳同一 id。
- 重用既有 id 於新 session：409 `ConflictError`。
- 採用：`promptWithID` 傳入 `msg_a3_<payloadHash 前 32 hex>`；橋接層仍以 `clientRequestID` 做 409 防護，形成雙層冪等。

## 5. Permission / Form — **BLOCKED**

`GET /api/agent` 顯示 Build/General/Explore/Plan 等 agent；以 **Build** agent 在隔離 workspace 對無害檔案 `a3-permission-probe.txt` 發出明確寫入要求，輪詢 `GET /api/session/{id}/permission` 25 次，**pending permission requests = 0**。因此無法進行真實 approve/deny 雙向驗收；依使用者裁決標 **BLOCKED**，**未用 fixture 冒充真實核准**。真實 API 路徑已由釘 pin版本內嵌 OpenAPI 確認存在（`permission.request.list`、`session.permission.list/get/reply`、`form.list/reply/cancel`），但本機環境未觸發事件，故不實作未驗證的核准流程。`awaiting_permission` 僅做為 journal/UI 可見狀態（`TestTasksEndpointExposesAwaitingPermission`），不代表已通過真實權限驗收。

## 6. 驗收矩陣

| # | 項目 | 結果 | 證據層級 |
|---|---|---|---|
| 1 | 相同 Task ID 重複提交不產生第二次 prompt | PASS | fixture |
| 2 | admission 前後 crash window | PASS（502→unknown，不重送） | fixture |
| 3 | Runtime 已受理但 Bridge 未取得回應 | PASS（unknown + session 保存） | fixture |
| 4 | Bridge 重啟後恢復既有 Session | PASS | fixture + 真實 synthetic |
| 5 | 101+ 筆分頁與正確結果關聯 | PASS（103 筆） | fixture + live cursor 契約 |
| 6 | 真實停止及終態確認 | PASS | fixture |
| 7 | 權限核准與拒絕 | **BLOCKED** | 真實探測 0 事件 |
| 8 | 持久化失敗及資料損壞 | PASS | fixture |
| 9 | 並行任務／goroutine／FD 回收 | PASS（4 並行、race 0） | fixture；FD 另見 live E2E 行程 cleanup |
| 10 | 真實瀏覽器重新整理後恢復 | PASS | 真實瀏覽器 + 真實 Bridge + fixture Runtime |

## 7. 真實 synthetic（最小一次）

`docs/evidence/r3-a3-synthetic.txt`：
- `clientRequestID=req-a3-live-001`、`session=ses_dd6194427ffeyNvmHR6rqSpcC3`、`admission=msg_a3_2f8c605e2a4ba2f97bb85aa2d6424de0`、`delivery=steer`。
- `providerID=opencode`、`model=seaglass-alpha-free`、`cost=0`、`outcome=succeeded`、assistant text `OPENPOCKET_A3_OK`。
- `location=/Users/huang/Desktop/OpenPocket/.gate-a1/workspace`，與 `POCKET_REPO_ROOT` 限定一致。
- Bridge 重啟後 `tasks=1`、`restored_state=succeeded`、`restored_outcome=succeeded`、`restored_admission` 相同。
- 首次送出因 catalog snapshot 未穩定回 503，重試成功；未切付費、未大量 benchmark、無自動重送。

## 8. Fresh verify

`docs/evidence/r3-a3-fresh-verify.txt`：`go test`（**62 top-level + 22 subtest**，0 fail）、`-race`、`-cover`（**78.7%**）、`go vet`、`node --check web/app.js`、`go build` 全 exit 0。瀏覽器：`tests/browser_a3.py` PASS；`tests/browser_smoke.py` PASS（DOM fixture）。

## 9. 未改動／限制

- 未重寫 UI 風格、未加第三方依賴、未引入 SQLite、未升級 Runtime、未新增常駐服務。
- 未推遠端、未觸發 Actions、未改寫歷史、未清全域快取、未改其他專案、未用付費模型。
- Permission/form 真實雙向測試 BLOCKED；完整 artifact 管理與高階檔案功能仍留 Gate D。
- Fast-Anything 與 Alibaba OpenCodeReview／獨立 Reviewer 在本機 PATH 不存在，標 **NOT RUN**，不假稱執行；完整外部審查仍依 Gate F。

## 10. 封存

Commit → 乾淨工作樹 → 編譯 → `go version -m` revision 核對 → manifest → source ZIP／Git bundle／binary／外部 `RELEASE.txt` → 單一 `openpocket-a3-delivery.zip`。Hash 只寫外部 `dist/RELEASE.txt`，避免 Commit 與 manifest 循環依賴。狀態維持 **REVIEW_PENDING**。
