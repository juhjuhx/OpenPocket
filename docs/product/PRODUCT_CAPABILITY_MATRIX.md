# PRODUCT_CAPABILITY_MATRIX — 工作台五分頁實際能力盤點（R11）

> 依據：`web/app.js` / `web/index.html` 實際程式碼 + R10 UI 截圖與 checkpoint。分類看**實際功能**而非 UI 標題。空白頁或提示文案不算完成。Builder: DSH，2026-12-01。

## 分類定義

- `IMPLEMENTED_AND_VERIFIED`：程式存在且在 R10/R09 有實際證據（E2E/checkpoint/截圖）。
- `IMPLEMENTED_NOT_VERIFIED`：程式存在但無本輪動態證據。
- `PLACEHOLDER`：UI 標題/提示存在，但明確標「未接入/留待後續」，沒有功能。
- `NOT_IMPLEMENTED`：無對應程式與路徑。
- `BLOCKED`：需外部授權/設備才能驗證。

| 分頁 / 能力 | 分類 | 實際證據 / 缺口 |
|---|---|---|
| **工作（chat）** |||
| 聊天訊息呈現（user/assistant） | IMPLEMENTED_AND_VERIFIED | R10 UI checkpoint `UI_5_TABS`、工作台載入截圖；既有 `app.js` render/messages polling |
| 多行文字輸入 | IMPLEMENTED_AND_VERIFIED | R10 hierarchy 捕獲 142px 高的 `#prompt` textarea；IME 組合保護 `!e.isComposing` |
| Session 管理（list/create/metadata） | IMPLEMENTED_AND_VERIFIED | R10 `SESSION_CREATE 200 ses_…`、`SESSION_AFTER_RESTART` 同 id、`TASKS_AFTER_POST` journal |
| 實際模型 Turn / assistant streaming completion | BLOCKED | `LIVE_PROVIDER_TURN=NOT_RUN`；`PROVIDER_BLOCKED`，無 Owner 推論授權 |
| 翻譯 / 摘要 / 撰寫（做為模型能力） | NOT_IMPLEMENTED | 僅是快速開始提示文案（「寫作與整理」「閱讀文件」「完成一項工作」「研究與分析」），無自動路由證據；需 live turn 才能證明 |
| **任務紀錄（tasks）** |||
| 任務列表 / 開啟對話 | IMPLEMENTED_AND_VERIFIED | `show('tasks')` 列 convs + 「開啟」；R10 五分頁驗證 |
| Journal 狀態顯示（含 failed 與 reused） | IMPLEMENTED_AND_VERIFIED | R10 `WORKBENCH_POST_NOINFER 503` → `TASKS_AFTER_POST state=failed` → `WORKBENCH_POST_REAL reused=true` |
| 真實 Permission Gate（pending/approve/reject） | BLOCKED | A3 `[!]` BLOCKED；bridge 有 `/pocket/permissions` / `permission/reply`，但真實 pending 事件未觸發；R10 的 503 不是 permission |
| **檔案（files）** |||
| 檔案選擇 + 本機預覽（TXT/Markdown ≤8192B 引用） | IMPLEMENTED_NOT_VERIFIED | `app.js` 本機 `preview(f)` + 「引用文字」存在；R10 只驗證分頁渲染，未實際選檔 |
| 图片預覽 | IMPLEMENTED_NOT_VERIFIED | 本機 blob/URL.createObjectURL 路徑存在；無動態證據 |
| 分享 / 附件傳輸到 Runtime | NOT_IMPLEMENTED | UI 明確「PDF/Office 解析與 Runtime 附件傳輸留待後續整合」 |
| PDF / Office 解析 | NOT_IMPLEMENTED | 同上，無 PDF.js/MarkItDown/Excelize；TODO D2 未勾 |
| **工具（tools）** |||
| skills 候選列表 | PLACEHOLDER | Brief / Document / Research Mesh / RepoGuard 四項全標「未啟用／未移植」 |
| MCP / 插件市場 | NOT_IMPLEMENTED | 未啟用 MCP；AGENTS.md 禁止未授權 plugin/automation |
| **設定（settings）** |||
| 外觀切換（暖白/苔綠/深色、Material 1） | IMPLEMENTED_AND_VERIFIED | R10 `UI_THEME` PASS；system-ui 字體、prefers-reduced-motion、focus-visible |
| 資料儲存 / 清除本機預覽紀錄 | IMPLEMENTED_NOT_VERIFIED | `persist()` / localStorage `pocket-r1-conversations` 存在；無清除流程動態證據 |
| AI 路由顯示（零價格模型自動） | PLACEHOLDER | 僅說明文字；實際路由在 Go `router.go` eligibility，但沒有 provider 選擇 UI |
| Agnes 帳號 / BYOK | PLACEHOLDER | UI 明確「Agnes 帳號 待驗證／本版未接入」「不儲存 API Key」；TODO E1 未勾 |
| Connected Remote | IMPLEMENTED_NOT_VERIFIED | Android 有 HTTPS 連線入口（格式驗證 R10）；完整動態回歸 `CONNECTED_INFRA_BLOCKED`，無授權 HTTPS test bridge |

## 需新增架構（提交 ADR，不自行建設）

- 手機端 provider credential 保存與輪替（Keychain/Keystore + BYOK）— C1 ADR 已退役 per R31-07，原始碼移除；Lite provider 路徑待定義（非 C1）。
- 檔案分享/附件傳輸（SAF + Runtime 附件 API）— TODO D1/D2。
- 工具/skills 實際掛載（隔離 workspace，不裝私人 plugin）— TODO E2。
- 真實 Permission Gate 觸發環境（目前免费模型探測 0 pending，停止重跑）— A3 仍 BLOCKED。

## 本輪結論

既有工作台的**訊息呈現、Session/Journal、主題、分頁導航**已验证；**模型 Turn、翻譯/摘要/撰寫、PDF/Office、BYOK、工具**都不能標為已完成。這與 R10 的 `INTERNAL_ALPHA_REVIEW_PENDING` 一致。沒有為讓報告漂亮而修改產品程式碼。
