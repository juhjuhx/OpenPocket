# PROVIDER_ACTIVATION — OpenPocket Provider 啟用契約（R11）

> Builder: DSH · 日期 2026-12-01 · 狀態：**PROVIDER_BLOCKED / NOT_RUN**（本文件不發出任何模型推論）
>
> 線上 OpenCode 文件（opencode.ai/docs/providers、/docs/permissions）只作**線索**；所有契約以 repo 內釘選的 OpenCode **v2.4.2** 實際 catalog 與 source 為準。若兩者衝突，以固定版本的本機證據為準，不得宣稱線上描述已適用於 2.4.2。

## 1. 現有 Provider 如何配置

OpenPocket 自己**沒有**第二套模型引擎、沒有自訂 provider registry。Provider/model 完全由原版 OpenCode 2.4.2 server 管理：

- Go Bridge 以 `POCKET_RUNTIME_URL`（僅 loopback HTTP 或私人 HTTPS）連到 OpenCode server；`POCKET_RUNTIME_AUTH` 為完整 `Authorization` header 值，由 host 環境提供，不進 UI/JS/git/log。
- `POCKET_RUNTIME_AGENT`（例如 `plan`）指定 agent；`POCKET_ENABLE_LIVE=yes` 才進入 live 模式。
- OpenCode server 由 Android Host 在本機啟動，環境含 `OPENCODE_SERVER_USERNAME=opencode`、`OPENCODE_SERVER_PASSWORD=<host 產生的高熵值>`、`OPENCODE_DISABLE_AUTOUPDATE=1`，走 PRoot + Alpine musl 的官方 `opencode-linux-arm64-musl` 2.4.2（SHA256 `0e818d34…cf8`，見 `RUNTIME_LOCK.json`）。
- Bridge 路由只用 OpenCode 真實 catalog `GET /api/model`（`runtime.go:71-83`，v2.4.2 形狀 `{"location":...,"data":[Model...]}`），不接受其他 schema；`eligible()`（`router.go:52-62`）只允許 provider ∈ {`opencode`, `opencode-go`}、status ∈ {active,alpha,beta}、每筆 cost 的 input/output 為精確 0 且 `cache.read`/`cache.write` 皆存在且為 0（未知價格即停止路由，不以 metadata 預設 0 宣稱免費）。`chooseTask()` 只接受 intent `""`/chat/write/research/work/document，其餘回 nil → server 503（R10 的 `__r10_no_inference__` 就是走這條拒絕路徑，**不是**成功模型 Turn）。
- Session/message：`POST /api/session`（帶 location.directory + agent + model ref）、`POST /api/session/<id>/prompt`（admission 只證明已排入佇列，`runtime.go:184-228` 明註「does NOT prove the agent ran or completed」）、`GET /api/session/<id>/message?order=desc&limit=100`、`POST .../model`（切換）、interrupt/stop。橋接層不做自動重送；`promptWithID` 用呼叫端 message id 做冪等（跨 session 重用 409，已在 A2 真實驗證）。

### 2.4.2 catalog 的本機實證（非猜測）

`docs/evidence/r2-a2-model-list-sanitized.json` 與 GATE-A1/A2 記錄了固定 2.4.2 的實際模型條目：`opencode/hy4-flash-free`、`opencode/seaglass-alpha-free`，`providerID=opencode`、`status=active`、`enabled=true`、`cost` 各項皆 0、`cache.read/write=0`、`capabilities.tools=true`、`input=[text,image]`、`limit.context=1048576`。這些是**歷史合成／CLI bound 測試**形成的 catalog 證據，不等於本輪已有「產品 live Turn」授權。

## 2. 手機端 credential 如何保存

| 憑證 | 產生/保存 | 邊界 |
|---|---|---|
| OpenCode runtime password（server 端） | Android Host `SecureRandom` 高熵值，存 app-private `SharedPreferences`（`OpenPocketRuntime.password()`） | 經 `OPENCODE_SERVER_PASSWORD` 環境給本機 OpenCode；Bridge 用 `POCKET_RUNTIME_AUTH` .basic 攜帶；**不進 web/app.js、HTML、Intent、URL、logcat** |
| Bridge local-auth secret（Bridge 端） | Android Host `SecureRandom` 32 bytes base64url，存 app-private prefs key `bridge` | 只經 `POCKET_LOCAL_AUTH=required` + `POCKET_LOCAL_PASSWORD` 環境給 Bridge；WebView `onReceivedHttpAuthRequest` 在 host=`127.0.0.1` 且 realm=`OpenPocket local` 才交付；**與 OpenCode runtime secret 分開**，禁止傳入 OpenCode 子程序環境 |
| Provider API key / BYOK | **目前手機端沒有任何 provider credential 輸入或保存機制**；既有 UI 明確標「Agnes 帳號 待驗證／本版未接入」「不儲存 API Key」 | 不得把 DSH 工程 API Key 拿來產品測試；不得硬編碼；不得進 git/log/exported provider |

`policy.go` 的 private-HTTPS 模式要求 `POCKET_PRIVATE_PASSWORD` ≥24 字元 + TLS cert/key + private/VPN/loopback bind，Basic user `pocket`；`policy_local.go` 的 local 模式要求 `/pocket*` 全部 Basic（realm `OpenPocket local`），兩模式互斥，桌面未設定 local auth 時行為不變。13 個 local-auth 測試（R09/R10）全 PASS。

## 3. 哪些 Provider 真正受 OpenCode 2.4.2 支援

本機固定版本的 Bridge  eligibility 只接受 `opencode` 與 `opencode-go` 兩個 provider ID，且只路由 catalog 中成本 fully-known-zero 的模型（見上）。因此：

- **可用（受 2.4.2 + 本 bridge 支援）**：`opencode/hy4-flash-free`、`opencode/seaglass-alpha-free`（catalog 實證，cost=0）。是否仍可實際服務、是否有額度，需 live 授權後才能確認；**catalog 存在 ≠ 目前可用**。
- **未實作／未接入 products UI**：Agnes、DeepSeek BYOK（AGENTS.md §2 指出兩者為自有帳號 opt-in；TODO E1 未勾）；OpenCode Go 訂閱（`opencode-go` provider，bridge router 接受其 ID，但產品沒有訂閱/登入流程）；ChatGPT/Claude/Copilot/Azure/Bedrock/Vertex/Ollama 等（線上文件列出，但本機 2.4.2 catalog 是否已包含、以及是否需要帳號，本輪未逐項 Pin 驗證，不宣稱可用）。
- **禁止**：共享免費額度、偽造客戶端、突破限額、隱性付費 fallback、未知價格路由、自動切換付費模型。

> 線上文件（2026 版）提到 `/connect`、`/models`、models.dev catalog、V2 permission rules 有序合併（最後一筆符合者勝）等；**這些是新版文件線索，不可直接套用到釘選的 2.4.2**。有效 deny policy 必須在 2.4.2 實際設定上核對後才算數。

## 4. 哪些功能仍需實作

1. 手機端合法 Provider credential 輸入/保存/輪替（BYOK 或官方授權登入），目前完全沒有。
2. 價格/額度的即時可驗證來源（catalog cost=0 不是帳單保證）。
3. 有效 deny policy 的端對端核對：agent 設定 (V2 `permissions` 有序 rules) + global + policies 的最終合併結果；本機 source 內沒有 permission deny 設定，Bridge 也不檢查 provider policy，OpenCode agent 需獨立強制。
4. 真實 Permission Gate 的 pending/approve/reject 雙向流程（A3 仍 BLOCKED；R10 的 503→failed→reused 是**失敗路径與冪等**證據，不是 permission 核准）。
5. 從正式 Android 工作台送出真實純文字 Turn，並核對 streaming/polling completion、assistant text、token usage/cost、journal terminal state。
6. Connected Remote 的授權 HTTPS test bridge 與動態回歸。

## 5. 如何合法進行一次純文字測試（需 Owner 明確授權後才可執行）

前置檢查（任一不成立即停止，標精確 blocker）：

1. Owner 明確批准「一次簡短純文字 Turn」並指定 permitted provider/model、max_model_requests、authorized_cost_limit。
2. 合法 provider access（使用者自有帳號或明確授權的 BYOK），不使用 DSH 工程 API Key。
3. 實際使用資格與可用額度可查；價格可驗證（catalog 成本 + 回執 usage/cost），若無法驗證標 `COST_UNVERIFIED`，不得以 metadata cost=0 宣稱免費。
4. 有效 deny policy 已核對最終合併規則（V2 有序 permission rules），確保 shell/edit/任意檔案讀取皆 deny。
5. `automations=false`、不啟用 MCP/plugins、無隱藏付費 fallback。
6. 從正式 Android 工作台正常送出（不是直接呼叫替代 Provider 冒充 OpenPocket 成功）。

執行時核對：HTTP admission（202 + admission.id/sessionID/delivery）→ session ID → request ID → 實際 provider/model → user message → assistant message → 完整 response → stream 或 polling completion → journal task/request terminal state → 可得 usage/cost 證據。再 Stop → Restart，確認原對話與 assistant response 仍存在、journal terminal state 正確、沒有自動重送與重複計費。純文字 Turn 成功**也不得**宣稱真實 Permission Gate 已通過。

## 6. 價格或配額無法驗證時的停止條件

- catalog 沒有明確 input/output/cache 成本，或 cache.read/write 任缺 → `router.eligible()` 回 false → 停止路由，不猜價格。
- 回執沒有 usage/cost 或無法對應到實際 provider/model → 標 `COST_UNVERIFIED`，不得宣稱 cost=0 或免費。
- 配額/額度不可查 → 停止，不反覆重試、不換帳號、不下載工具解鎖。
- 任何訊號指向付費模型或隱性 fallback → 立即停止並保留 blocker。

**本輪狀態**：`live_provider_authorization=BLOCKED`（見 `R11_ACTIVATION_STATE.json`），故第 5 節測試**未執行**（`NOT_RUN`）。
