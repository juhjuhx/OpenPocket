# Gate A1 驗證回執 — 釘選並授權 OpenCode Runtime

日期：2026-11-29 23:0x CST（Asia/Taipei）· 角色：單一 Builder · 僅本機工作區

## 1. 環境與工具鏈（實際量測，非推測）

| 項目 | 實測 |
|---|---|
| OS | macOS 15.8.1 (24H32) / Darwin 24.6.0 / arm64 (`MacBook-Air.local`) |
| Go | 本機 PATH 原本 **無 Go**；已在工作區 `.toolchain/go` 安裝官方 `go1.23.2 darwin-arm64`，tar SHA256 `d87031194fe3e01abdcaf3c7302148ade97a7add6eac3fec26765bcb3207b80f`（比對 go.dev JSON 成功），`go version go1.23.2 darwin/arm64`。**未改全域環境**。 |
| Node | v26.13.1；Python 3.14.5；Swift 6.1.2（Apple clang 1700.0.13）；Git 2.39.5；curl 8.7.1 |
| 缺少 | Java/JDK、Gradle、Xcode（`xcode-select` 只指向 Command Line Tools）、Android SDK（`ANDROID_HOME` 未設）→ B/C Gate 阻斷，見 §5 |
| 磁碟 | 18 GiB 可用（足夠工具鏈與 APK 建置，設備仍缺） |
| 網路 | `https://opencode.ai/` HTTP 200；`dl.google.com` Go tar HTTP 200；`opencode.ai/docs/*` 可由 curl 取得（Python urllib 在本機 SSL 驗證失敗，故用 curl 取證） |

## 2. Runtime 釘選

| 欄位 | 值 |
|---|---|
| 產品 | OpenCode CLI（官方發行，本機既有安裝，未升級、未改動） |
| 版本 | `opencode v2.4.2` |
| 執行檔 | `/Users/huang/.opencode/bin/opencode` |
| SHA256 | `9b6f58a81c3f151496f7001fd355020e9e92e9b89681fade4c6f100e09bc8e2e` |
| 大小 | 240164128 bytes |
| 背景服務 | `opencode service status` → `http://127.0.0.1:49374`（loopback） |
| 帳號整合 | `opencode auth list` → `No authenticated integrations`（**未讀取、未輸出任何憑證**）；免費模型仍由既有本機設定提供 |
| 官方來源 | `docs/evidence/r2-a1-official-docs.md`（Docs/Models/Providers/Inference/v2 API/LICENSE 的 curl 原文摘錄與擷取時間）|

官方 Models 文件對免費的定義（原文摘錄）：「Free means an opencode or opencode-go model with no input price. These models disappear from the catalog and defaults; explicitly selecting one fails with Model unavailable.」→ 本專案**明確指定**模型，不靠預設、不規避限制、不自動切付費。

## 3. 免費模型與 synthetic prompt 實測

- 目錄：`docs/evidence/r2-a1-models.txt`（431 行），含 `opencode/*-free` 與其他 provider；未假裝全部可用。
- 隔離工作區：`.gate-a1/workspace`（repo-local，gitignored）；`opencode run --standalone --agent plan --model opencode/hy4-flash-free`。
- Synthetic prompt 輸出（`docs/evidence/r2-a1-synthetic.txt`）：
  ```
  > plan · hy4-flash-free
  OPENPOCKET_A1_OK
  ```
- 真實模型/帳單診斷（`docs/evidence/r2-a1-stats.json`）：
  `providerID=opencode`、`model=hy4-flash-free`、`variant=default`、**cost=0**、input 102649 / output 8 / reasoning 58 / cache read 512 tokens、session `ses_dd82687d8ffedMyojX8JlYWGL3`。
- 判斷：免費模型在**明確指定**時可用；診斷可追溯到真實 provider/model/成本；無付費切換、無憑證外洩。

## 4. Fresh 基線驗證（本機 Go 1.23.2）

| 命令 | 結果 | 回執 |
|---|---|---|
| `sh scripts/verify.sh` | exit 0；21 個 `--- PASS:`（18 top-level + 3 subtests）、0 FAIL；`go vet`、`node --check`、本機 build 皆過 | `docs/evidence/r2-local-verify-20261129.txt` |
| `go test -count=1 -race ./...` | exit 0，`ok openpocket 1.344s` | `docs/evidence/r2-local-race-20261129.txt` |
| `go test -count=1 -cover ./...` | exit 0，`coverage: 75.3% of statements` | `docs/evidence/r2-local-cover-20261129.txt` |
| `dist/openpocket` SHA256 | `945628201c4e1ee412407385d0dccea240392ac088d8a2b113d0b8d7fbe0302c` | 本機 darwin/arm64 二進位 |

Git 交接核對：HEAD `6ac8757cf97b5f940206a59c804e8f8314a3b06f`（`R2: close local audit, streamline bridge, freeze agent handoff`）；前一筆 `7824b87`（R1 import）；`git status` 原為乾淨；`git fsck --full --no-dangling` exit 0；無 remote。`SHA256SUMS` 原核验全數 OK（本 Gate 更新後重新生成）。

## 5. 精確阻斷項（不偽造驗收）

| ID | 阻斷 | 需要 |
|---|---|---|
| G1 | A2：`opencode` v2 真實 session/create/prompt/messages/interrupt schema 尚未逐項契約測試；本機 API 文件頁抽取失敗部分端點，需以 `opencode api` 操作 ID 或官方 OpenAPI 逐項測 | 授權的本機 Runtime 契約工作（可接續 A2）|
| G2 | A3：persistent journal / event cursor / 重啟 resume 尚未實作 | 程式工作 |
| G3 | B1/B2：JDK17、Gradle 8.9、Android SDK 35、實機皆缺 | 使用者提供 SDK/實機或授權安裝 |
| G4 | C1/C2：Xcode 與 Apple 簽署/团队/真機缺 | 使用者提供 Xcode + 簽署授權 + 真機 |
| G5 | E1：`opencode auth list` 無整合；DeepSeek/Agnes/BYOK 的帳號授權、費率、上限未確認 | 使用者帳號授權；未知價格一律停止 |
| G6 | F1/F2：Fast-Anything / Alibaba OpenCodeReview 上游 CLI 未裝；獨立 Reviewer 未執行 | 固定版本與授權端點（或本地 independent reviewer）|

## 6. 範圍與 next

本 Gate **只做 A1**：未修改 Go/Web/Mobile 原始碼、未初始化 Git、未推遠端、未觸發 Actions、未合併、未改其他專案或全域設定、未使用付費模型、未有假 APK/IPA。
下一步：A2 契約測試與 A3 durable task——**須人工驗收本 Gate 包後才繼續**（AGENTS §5）。
