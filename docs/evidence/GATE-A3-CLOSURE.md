# Gate A3 Closure 驗證回執 — R01–R06

日期：2026-11-30 · 角色：單一 Builder · 狀態：**REVIEW_PENDING**（不進入 A4 / Android / iOS）

## 0. 基線

- EXPECTED_HEAD：`796c0d1153821337698a24e246fa06eb09062bd7`；起始乾淨、`fsck` 0。
- Reviewer：`REQUEST_CHANGES`（Linux Bridge + 獨立 HTTP fixture 重現 R01–R06）。
- 保留 Go stdlib、OpenCode v2.4.2、Material Design 1.0、Git 歷史；未重做 A1/A2/A3 初版。

## 1. R01/R02 統一身分模型（schemaVersion 2）

```mermaid
flowchart TD
  T[Task 長週期工作] --> R1[Request turn 1]
  T --> R2[Request turn 2]
  T --> R3[Request turn 3]
  R1 --> A1[Admission msg_a3_hash1]
  R2 --> A2[Admission msg_a3_hash2]
  R3 --> A3[Admission msg_a3_hash3]
  S[Runtime Session] --> ACT[Active session -> requestID 明確映射]
  ACT --> R3
```

- `Journal.Tasks` 以 taskID 為鍵；`Journal.Requests` 以 requestID 為鍵；`Journal.Active` 是 session → active requestID 的**唯一**來源。`activeRequestForSession` 不再走 map 迭代（`TestActiveTurnIsExplicitNotMapOrder`）。
- payload identity = `requestID + taskID + targetSession + turn + text + intent + workspace`；第二輪新 requestID 不與第一輪衝突；相同 requestID 重試沿用；不同 payload 回 409（`TestMultiTurnTaskUsesDistinctRequestIDs`）。
- v1 → v2 明確迁移：保留所有舊 task/request 欄位，turn=1，Active 以 `UpdatedAt` 最新、同值時 requestID 升序決定；迁移結果寫回磁碟（`TestV1JournalMigratesWithoutLoss`）。
- 三輪連續對話、重複按鍵、payload conflict、重啟恢復皆在 Go 與真實瀏覽器 E2E 驗證。

## 2. R03 Admission Recovery

- prompt 前先持久化 `ExpectedAdmissionID`（`msg_a3_<payloadHash 前 32>`），狀態 `submitting` 才發出有副作用的 prompt。
- 回傳 id 必須等於預期，否則 502 + `unknown`，不宣稱 admitted。
- 502 後重啟：`/pocket/resume` 以 `message.get/list` 找尋真實已存在的 admission；找到則補回 AdmissionID 並以 **admission 之後的 idle** 恢復終態；找不到維持 `unknown`，**絕不自動重送**（`TestAdmissionRecoveryAfterPrompt502`）。

## 3. R04 Cursor 與穩定終態

- `messagesThrough` 停止條件**只**看 admission，不再因 checkpoint 提前中止；checkpoint 僅供歷史展示。
- `reconcileAndPersist` 對已確認 terminal 的 request 永不倒退；短頁面／暫時連線失敗／歷史缺頁不會把 succeeded 改成 unknown（`TestTerminalStateDoesNotRegressOnShortPage`）。
- 新 Turn 只接受自己 admission 之後的 idle；>100 筆分頁、連續三次 poll、重啟與後續 Turn 皆在 fixture 與真實瀏覽器驗證。

## 4. R05/R06 狀態一致性

- `setTaskState` 回傳 error；所有呼叫點明確處理，寫入失敗時回 502 並標明「state not persisted」，不宣稱已保存。
- `saveJournal` 回傳 `renamed`；rename 已成功但 directory sync 失敗時保留記憶體新狀態（與磁碟一致）並回錯；rename 前失敗才回滾（`TestSaveJournalRenameSyncFailureKeepsMemoryConsistent`）。
- `validTransition` 禁止 terminal 倒退；stop_requested/unknown 可解析到真實終態。
- Active request 為 unknown/非終態時，同 Session 新提交回 409 並要求先 resume/stop（`TestUnknownActiveRequestBlocksNewSubmission`）；相同 requestID 重試仍可取回原狀態。

## 5. Permission / Form — **BLOCKED（有可重現證據）**

`docs/evidence/r3-a3-closure-permission.txt`：
- 釘 pin v2.4.2 內嵌 OpenAPI：`Permission.Source={type:"tool",messageID,id}`、`Rule.effect=allow|deny|ask`、`reply.decision=once|always|reject`。Bridge 映射 `approve→once`、`deny→reject`，且拒絕任何隱含核准（`a3_permission_test.go` GREEN）。
- 直接 `permission.create` 回 200、`effect=deny`、無 pending request — API 契約可用但未產生待核准事件。
- 免費模型 bounded 探測：deepseek 回 `provider.free-limit` 429；seaglass **確實執行工具**（message parts 含 `tool`、`outcome=succeeded`、檔案建立），但即使 session 設 ask 規則仍 **0 pending permission requests**。
- 依停止條件不再輪詢或重跑模型；真實 approve/deny 雙向驗收 **BLOCKED**，未以 fixture 冒充。Form 亦無可觸發事件，保留版本／能力限制。

## 6. 驗證

- `docs/evidence/r3-a3-closure-fresh-verify.txt`：go test **70 top-level + 22 subtest，0 FAIL**；race / cover（**74.9%**）/ vet / node --check / build 全 exit 0。
- `docs/evidence/r3-a3-closure-red.txt` → `r3-a3-closure-green.txt`：Reviewer 反例 RED→GREEN。
- `tests/browser_a3.py`：真實瀏覽器＋真實 Bridge＋fixture Runtime，三輪送出→完成→刷新→第三輪→unknown 502 後 resume 恢復，PASS。
- `tests/browser_smoke.py`：DOM fixture PASS。
- `docs/evidence/r3-a3-closure-synthetic.txt`：真實 seaglass-alpha-free、`cost=0`、`outcome=succeeded`、`OPENPOCKET_A3_OK`、Bridge 重啟還原同一 admission。
- `docs/evidence/r3-a3-closure-metrics.txt`：12 輪長週期，task=1 / turns=12 / requests=12、journal 8,704 bytes、update mean 43.6 ms、goroutines 3→3、FD 8→8；僅建立基線，未做效能優化。
- NOT RUN：Fast-Anything、Alibaba OpenCodeReview／獨立 Reviewer（PATH 無工具），留 Gate F。

## 7. 里程碑與建置管線

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title A3 Closure 里程碑
  section 完成
  R01/R02 identity v2 :done, 2026-11-30, 1d
  R03 admission recovery :done, 2026-11-30, 1d
  R04 cursor terminal :done, 2026-11-30, 1d
  R05/R06 journal consistency :done, 2026-11-30, 1d
  UI + browser E2E :done, 2026-11-30, 1d
  fresh verify + ZIP :done, 2026-11-30, 1d
  section 待審核
  A3 closure REVIEW_PENDING :milestone, 2026-12-01, 1d
  A4 human acceptance :2026-12-02, 3d
```

## 8. 限制與停止條件

Permission/Form 真雙向 BLOCKED；不宣稱 exactly-once 或 OS sandbox；SQLite 未引入。R01–R06 已收官；其餘外部審查留 Gate F。完成後停於 **REVIEW_PENDING**，人工驗收前不進入 A4。
