# Gate A2.1 驗證回執 — Targeted Closure

日期：2026-11-30 · 角色：單一 Builder · 狀態：**REVIEW_PENDING**（不進入 A3）

## 0. 基線

- EXPECTED_HEAD＝實際 HEAD：`8459445937542ae6500a5f874a422edaede59f5b`；起始工作樹乾淨；`git fsck --full` 0；`SHA256SUMS` 全 OK。
- Runtime 仍為 **opencode v2.4.2**（未因線上文件差異升級）；Go 1.23.2（repo-local toolchain）。
- PKG-01／PKG-02 已於 A2 結案；本輪沿用流程，不重做 A1、R2 或整套 A2。

## 1. 缺陷修補（Reviewer REQUEST_CHANGES）

| ID / severity | file:line | 重現 | 最小修補 | 測試結果 |
|---|---|---|---|---|
| A2-R05 P0 | `router.go:27,43,52` | catalog `cache:{"read":0}`（缺 write）時舊 bridge 仍會 prompt | `numericZero` 接受 float64/int/json.Number；`zeroCache` 要求 `read` 與 `write` 兩鍵都存在且為 0；`input`/`output` nil 或非零照舊拒絕 | `TestZeroPriceRequiresBothCacheFields`（7 子案例）＋ `TestBridgeRejectsIncompleteCachePriceOverHTTP`（503，prompt 0 次）GREEN；真實 catalog 11 台可用模型選擇順序不變 |
| A2-R06 P0 | `main.go:18` | 工作區可用 symlink 指向 repo 外部（舊碼只做 `filepath.Abs` + prefix） | `resolveWorkspace`：repo 與 workspace 皆 `EvalSymlinks`，再以 `Rel` 要求在 repo 內；不存在／非目錄／越界一律拒絕 | `TestWorkspaceCanonicalizationRejectsSymlinkEscape` GREEN；真實 synthetic 的 runtime `location.directory` 與 repo-local workspace 一致 |
| A2-R07 P0 | `runtime.go:117,124`；`server.go:147` | HTTP 200 + `{}` 仍被標 admitted | 定義 `Admission{ID,SessionID,Type,Delivery}`；缺 id 或 sessionID 不一致即 fail-closed；bridge 保存 admission ID／delivery 並回傳，`state=admitted` 不等於成功 | `TestPromptAdmissionRejectsInvalidResponses`（4 案例）＋ `TestPromptAdmissionKeepsRealIdentity` GREEN；真實 admission `msg_229aacbde001Ot9sXsTQOU5ErG` |
| A2-R08 P1 | `server.go:223` | interrupt 回 `{}` 或 `"true"` 時舊碼把缺欄位當 false | `Interrupted *bool`；nil → 502，別名/型別錯誤 → JSON error → 502；`true` 仍只代表 requested，最終狀態由 messages | `TestInterruptAckMustContainBoolean`（missing/string）GREEN |
| A2-R09 P1 | `docs/evidence/r2-a2-*-sanitized.json`, `r2-a2-contract/` | 證據包含無關 session 標題/位置、完整 catalog/provider 設定 | 只保留 synthetic session 的必要診斷欄位；model/provider 只留 id/activation/價格/capabilities；訊息只留 text/outcome/finish/error；移除 baseURL、apiKey 與無關 session | 最小化後 catalog 645 KB → 1.8 KB；secret/baseURL grep 0 命中 |

TDD 證據：`r2-a2.1-red.txt`（新合約所需 API 缺席的 compile-level RED）、`r2-a2.1-green.txt`（全部 RED 轉 GREEN）。
Reviewer 三項 P0 另以隔離 `httptest` HTTP fixture 重現：cache 缺 write、symlink 越界（路徑）、prompt `{}`；R08 亦用 HTTP fixture 注入缺欄位/錯誤型別。Fixture 明確標記，**不是真實 Provider 故障**。

## 2. 真實 synthetic（最小一次）

`docs/evidence/r2-a2.1-synthetic.txt`：
- `session=ses_dd655346affeW7mheK4HfBsv0j`、`admission=msg_229aacbde001Ot9sXsTQOU5ErG`、`delivery=steer`，bridge 回 `state=admitted`。
- Runtime 關聯：`providerID=opencode`、`model=seaglass-alpha-free`、`cost=0`、`outcome=succeeded`、text `OPENPOCKET_A2_1_OK`。
- `location.directory=/Users/huang/Desktop/OpenPocket/.gate-a1/workspace`，與預期 repo-local workspace 一致。
- 首次送出在 standalone server 剛起動時回 503（官方文件：catalog snapshot may precede initial plugin settlement），重試成功；未切付費、未耗用大量 benchmark。

## 3. Fresh verify

`docs/evidence/r2-a2.1-fresh-verify.txt`：`go test` / `-race` / `-cover`（**77.3%**）/ `go vet` / `node --check` / `go build` 全 exit 0。

## 4. 未改動／限制

- 未重寫 UI、未新增依賴、未導入 Rust、未新增常駐服務、未升級 Runtime。
- 路徑檢查是**邊界**，不宣稱等於 OS sandbox；agent 權限仍由受限 agent 與 Runtime 負責。
- 本輪未建立 durable journal；admission ID 僅在記憶體 session 做 A3 關聯種子。

## 5. A3 接續設計（已寫入 TODO 與 ARCHITECTURE，未實作）

Durable Task ID、Admission identity、Session mapping、Atomic persistence、Cursor pagination、Recovery reconciliation、Permission event/approval、Crash recovery without replay。
A3 驗收需覆蓋 >100 筆訊息分頁、頁面重新整理、Bridge restart、Runtime timeout、中斷後恢復，且無重複 side effect。

## 6. 封存

延用 A2 流程：Commit → 乾淨工作樹 → 編譯 → `go version -m` revision 核對 → manifest → ZIP／Git bundle／binary／外部 `RELEASE.txt`。
Hash 與產物清單只寫外部 `dist/RELEASE.txt`，避免 Commit 與 manifest 循環依賴。
