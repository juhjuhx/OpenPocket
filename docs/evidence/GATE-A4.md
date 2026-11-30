# Gate A4 — Runtime Release Gate 驗證回執

日期：2026-11-30 · 狀態：**REVIEW_PENDING**（等待 Owner 決策，不進入 Android／iOS）

## 0. 基線與環境

- EXPECTED_HEAD `5e9f37baecb52db1655969ba817e161c0be447a5`；起始乾淨、`fsck` 0；Reviewer `CONDITIONAL_APPROVAL_TO_A4`。
- 環境：macOS 15.8.1 arm64、Go 1.23.2（repo-local `.toolchain`）、Node 26.13.1、OpenCode v2.4.2（釘 pin）、Chromium 1248（Playwright）。
- 保留 Go stdlib、Journal v2、Material Design 1.0、Git 歷史；未重做 A1/A2/A3，未加 SQLite／Rust／第三方依賴。

## 1. A4 前置定向修補（RED→GREEN）

| Reviewer 反例 | 收官 | 證據 |
|---|---|---|
| `ses_foreign` 可讀／回 permission | `permissionSessionRegistered` 在 list/reply 入口核對 Journal 所屬 Session 與 Task workspace；未登記或 workspace 不符回 404 | `TestPermissionEndpointsRequireRegisteredSession` |
| Request ID check-before-reserve 競態 | 在 `store.update` 交易內同時做 ID 唯一性與 payload conflict 檢查；保留先解析／鎖定 Session 再 reserve 的順序；以 value copy 避免 intrajournal pointer race | `TestRequestIDAtomicityUnderConcurrency`（24 並行、prompt=1、request=1） |
| 拒絕後殘留 prepared | 任何 reservation 後失敗明確轉 failed/unknown；相同 ID 重播只回 reused | `TestRejectedSendLeavesNoPreparedRequest` |
| UI 核准後硬寫 running | 改為採用 reply 回傳的真實 state，再走既有 resume/messages 對帳；不硬寫、不誤標完成 | `web/app.js` `replyPermission` |

`docs/evidence/r4-a4-red.txt` → `r4-a4-green.txt`。

```mermaid
flowchart TD
  UI[web/app.js] -->|permission reply| BRIDGE[Go Bridge]
  BRIDGE --> OWN{Journal 所屬 Session + workspace?}
  OWN -->|否| DENY[404 不讀不寫]
  OWN -->|是| RT[(OpenCode v2.4.2 permission API)]
  RT -->|once / reject| BRIDGE
  BRIDGE --> REC[既有 reconciliation]
  REC --> UI
  SEND[/pocket/send] --> LOCK[先解析並鎖定 Session]
  LOCK --> TX[journal transaction 內檢查 reqID + payload]
  TX -->|existing| REUSED[reused=true 不重送]
  TX -->|new| PROMPT[promptWithID]
```

## 2. 真實 Runtime 驗收（有界、免費模型）

`docs/evidence/r4-a4-live.txt`：
- multi-turn：turn1 `OPENPOCKET_A4_OK`、turn2 `A4_TURN2` 皆 succeeded；turn1 由 Runtime 回傳 `providerID=opencode`、`model=seaglass-alpha-free`、`cost=0`、`tokens={input 255, output 10, reasoning 44, cache.read 157184, write 0}`。
- Bridge 行程重啟後直接第三輪，HTTP 200、`outcome=succeeded`、`turns=3`。
- interrupt：`/pocket/stop` 回 `{"interrupted":true,"state":"stop requested"}`，隨後 messages terminal `interrupted`。
- 無害工作區產物：以 `agent=build` + 已驗證免費模型建立 `a4-probe.txt` 成功；`agent=plan` 為唯讀，未建立檔案，不宣稱完成。產物已清理，無重複 side effect。
- 502→resume→下一輪由 A3 final regression 以隔離 fixture 驗證，不在真實 Runtime 重造故障。
- 429 不自動切付費：由 router 零價政策與 fixture tests 保證；本次有界 live 未觸發 429，如實標註。
- Permission 真雙向仍 **BLOCKED**：沿用 `r3-a3-closure-permission.txt`；未降低全域權限、未無限重跑模型。真實人工核准仍待 Owner 裁決受限預覽或維持發行阻斷。

## 3. Desktop Release Baseline

跨編譯全部成功（靜態 linking、stripped）：

| Target | 結果 | 實際執行 |
|---|---|---|
| darwin/arm64 | OK，native | 本機實際執行（live E2E、browser E2E） |
| darwin/amd64 | OK，cross-compile | NOT RUN（無 x86_64 macOS 設備） |
| linux/amd64 | OK，cross-compile | NOT RUN（Linux Reviewer fixture 另行驗證） |
| linux/arm64 | OK，cross-compile | NOT RUN |
| windows/amd64 | OK，cross-compile | NOT RUN |

啟停：Bridge `127.0.0.1`／私人 HTTPS 入口由既有 handler 與 policy tests 覆蓋；設定入口、資料保存（Journal v2）、錯誤診斷（502/503/409 明確訊息）、零價模型路由皆由既有測試與 live 回執覆蓋。冷啟動與資源基線：`.toolchain` 本機 bridge 起始 RSS ≈ 9.5 MB、goroutines 3、FD 8；12 輪後 RSS ≈ 15 MB、goroutines 3、FD 8（`r3-a3-closure-metrics.txt`）。未擴大 benchmark。

```mermaid
flowchart LR
  subgraph Native[實際執行]
    N1[darwin/arm64] --> N2[live + browser E2E]
  end
  subgraph Cross[僅編譯成功]
    C1[darwin/amd64] --> C4[NOT RUN]
    C2[linux/amd64] --> C4
    C3[linux/arm64] --> C4
    C5[windows/amd64] --> C4
  end
```

## 4. Fresh verify

`docs/evidence/r4-a4-fresh-verify.txt`：`go test -count=1 -v ./...` → **76 top-level + 22 subtest，0 FAIL**；`-race` 0；`-cover` **73.8%**；`go vet` 0；`node --check web/app.js` 0；`go build -trimpath` 0。`tests/browser_a3.py` PASS；`tests/browser_smoke.py`（Chromium DOM smoke）PASS。

## 5. 已知限制

Permission 真雙向 BLOCKED；darwin/amd64、linux、windows 僅 cross-compile 成功，未真機驗收；Fast-Anything 與 OpenCodeReview NOT RUN（PATH 無工具，留 Gate F）；live 429 未觸發。不宣稱 exactly-once 或 OS sandbox。R01–R06 未重做，Journal v2 schema 未變。

## 6. 里程碑與建置管線

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title Gate A 建置管線
  section 完成
  A4 ownership + atomicity :done, 2026-11-30, 1d
  A4 real runtime acceptance :done, 2026-11-30, 1d
  cross-build 5 targets :done, 2026-11-30, 1d
  fresh verify + browser :done, 2026-11-30, 1d
  Gate A ZIP :done, 2026-11-30, 1d
  section 待裁決
  A4 REVIEW_PENDING :milestone, 2026-12-01, 1d
  Android / iOS :2026-12-02, 5d
```

停止於 **REVIEW_PENDING**，等待 Owner 決策；不自行進入 Android／iOS。
