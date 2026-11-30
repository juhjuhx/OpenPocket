# OpenPocket A3 Final Closure 驗證回執

日期：2026-11-30 · 狀態：**REVIEW_PENDING**（等待 Owner 決策，不進入 A4／手機端）

## 0. 基線

- Reviewer 基線 HEAD `1fb5539ae51cbfad21f62bab1c64fa2629ef1851`；起始工作樹乾淨、`fsck` 0。
- Reviewer 已驗證 108/108 source、107/107 SHA256、70+22 tests、74.9% coverage、race/vet/build、Chromium DOM smoke。
- 保留 Go stdlib、Journal v2 schema、OpenCode v2.4.2、Material Design 1.0 與 Git 歷史；未重做 R01–R06，未加 SQLite／Rust／第三方依賴。

## 1. Journal 與 Session 狀態統一

| Reviewer 反例 | 根因 | 收官 |
|---|---|---|
| A：第一輪 succeeded → restart → 第二輪 409 session pending、留下 prepared、新 Request 持續 409 | `server.go` 先 reservation 新 Active Request 才做 `lookupOrRestore`，新 prepared 被當成既有 pending | Send 改為：冪等檢查 → 解析並 lock 既有 Session → `refreshSession`（以 Journal Request 為唯一狀態來源）→ 才 reserve 新 Request。 |
| B：prompt 502 → resume succeeded → 下一輪仍 409 | 恢復 Journal 終態後未同步 in-memory Session | `refreshSession` 在 send/messages/resume/reply 後同步 pending/model/task/admission；resume 成功後立即容許下一輪。 |

- `repairDanglingPrepared` 在 Bridge 啟動時處理舊 Bug 留下的 `prepared`（無 Session、無 Admission）：明確標為 `failed` 並註記「never submitted, no automatic resend」，**不靜默重送**。
- 任何 reservation 後的失敗都走 `setTaskState` 明確轉成 `failed`/`unknown`；`_ = setTaskState(...)` 已全數移除，寫入失敗回 502「state not persisted」。
- 兩項獨立 regression：`TestFinalRestartAfterSucceededAllowsNextTurn`、`TestFinalResumeAfter502ThenNextTurn`，皆實際重建 handler（Bridge restart），並以 counter 確認 Runtime prompt 次數恰為 2、無重送、無 prepared 死鎖。皆 GREEN。

## 2. Permission 最小閉環

- `pendingPerms` 納入 `/pocket/messages` 與 `/pocket/resume` 對帳：有效 pending request → 設為 `awaiting_permission`（Journal 與 UI tasks 的 `awaitingPermission` 同步為 true）；Runtime 回 404 時視為「無 pending」，不讓舊 fixture 誤判為任務失敗。
- `/pocket/permission/reply` 綁定 Session 與指定 permission request（先 list 再比對 id，找不到回 404）；決策只接受 `approve→once`、`deny→reject`，移除 `always`，不默認永久核准。
- 回覆後以真實 `messages` 重新對帳並持久化終態，同時刷新 Session 狀態；待核准期間重複提交仍被拒絕。
- `TestFinalPendingPermissionEntersAwaitingAndResolves` GREEN：pending → awaiting_permission → approve(once) → succeeded。
- 真實 v2.4.2 permission 仍 **BLOCKED**：沿用 `r3-a3-closure-permission.txt`（direct create 契約已驗證；agent 確實執行工具但仍 0 pending requests）。未降低全域權限、未再跑大量免費模型、未宣稱通過。

## 3. 驗證

- `docs/evidence/r3-a3-final-fresh-verify.txt`：go test **73 top-level + 22 subtest，0 FAIL**；`-race`、`-cover`（**73.4%**）、`go vet`、`node --check`、`go build` 全 exit 0。未提高 Coverage 目標。
- `docs/evidence/r3-a3-final-red.txt` → `r3-a3-final-green.txt`：Reviewer 反例 RED→GREEN。
- `tests/browser_a3.py` PASS（三輪＋刷新＋unknown resume）；`tests/browser_smoke.py` PASS（Chromium DOM smoke）。
- `docs/evidence/r3-a3-closure-metrics.txt`（本輪重跑）：12 輪、task=1／turns=12／requests=12、journal 8,704 bytes、update mean 36.3 ms、goroutines 3→3、FD 8→8；未擴大效能測試。

## 4. 限制與停止

Permission/form 真雙向仍 BLOCKED；Fast-Anything／OpenCodeReview 仍 NOT RUN（PATH 無工具，留 Gate F）。R01–R06 未重做；Journal v2 schema 未變；未新增抽象層。完成後停於 **REVIEW_PENDING**，等待 Owner 決策。
