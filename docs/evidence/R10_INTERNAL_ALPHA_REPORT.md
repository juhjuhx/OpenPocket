# R10 — Android Internal Alpha 驗收報告

> Builder: DSH（`builder/deepseek-r08`） · 時區 Asia/Taipei · 2026-12-01
> 狀態：**ANDROID_STANDALONE_PREVIEW_VERIFIED_ON_EMULATOR / INTERNAL_ALPHA_REVIEW_PENDING**

## 1. 基線與誠信邊界

- 起始 HEAD `8812c46`（R09 交付），branch `builder/deepseek-r08`；`git fsck --full` exit 0；R08 `b5c65eb` 為祖先；工作樹乾淨。
- R09 四個 artifact SHA256 與工作單逐字一致：
  - APK `1ceec6230647615d223d8f7f1c710d28360e83d093f0275d16f5ba06404a59e5`（193,200,071 B）
  - source.zip `a6365605211386856e636dc3d5c68d774fb24fb02d00e46736cd96b449f00093`
  - bundle `a2576a329791de75322acb9afcdc590f2688f94a0386bdea095cfc80211310f2`
  - review zip `8799073f86e4b6b9eaef0a8ee3ce363bc9c5ced921f5d4dc13491a67ed08ed01`
- 本輪唯一原始碼改動是 1 個 androidTest（`dbf15e4`）；**沒有**修改 Go/Java 產品碼、Runtime assets 或 Gradle 設定，因此沿用 R09 APK，不複製改名假冒 R10 新 APK。
- DSH 是 Builder，**不是**獨立 Reviewer；以下為 Builder 自行 fresh 驗證，不冒充 ChatGPT fresh independent verification。

## 2. 安全 smoke（P0-C）

- 13 個 local-auth 測試（`policy_local_test.go`）全 PASS：fail-closed、realm 專屬、host/origin 綁定、所有 `/pocket*` 受保護、polling contract 保留、桌面/remote 模式無回歸、bridge secret 不外流。
- 公開外殼 `web/index.html` / `web/app.js` / `web/style.css`：無 password/secret/token/credential/api_key 字串。
- 所有註冊路由（status/debug/tasks/send/messages/resume/permissions/permission/reply/stop）在 required 模式下要求 HTTP Basic（realm `OpenPocket local`）。

## 3. 有效 WebView POST（無推論）

R09 的 `WORKBENCH_POST_AUTH` 只得到 404（不存在 session），不足以證明「有效資料操作」。本輪用真實註冊端點完成一次不觸發模型推論的資料操作：

| 步驟 | 端點 | 結果 |
|---|---|---|
| 首次送出（`intent=__r10_no_inference__`） | POST `/pocket/send` | `HTTP 503`，`chooseTask` 在 admission 前拒絕；**無模型呼叫** |
| 讀回 journal | GET `/pocket/tasks` | `HTTP 200`，含 `requestID=r10noinf…`、`state=failed` |
| 同 requestID 重送 | POST `/pocket/send` | `HTTP 200 {"reused":true,"state":"failed"}` — durable journal idempotency，200 + request schema + persisted state |

RED 根因：第一次測試帶了已建立的 `session`，撞上 `session unavailable or busy; no duplicate send`（session 鎖）；這是測試情境選擇問題，不是產品缺陷。移除 session 欄位並走 idempotency 路徑後 GREEN。此設計同時滿足「真實 POST、200、schema、state change」與「P1-A 未授權時不推論」。

## 4. 產品路徑 E2E（P0-E）

在 ARM64 Android 15 emulator（`emulator-5554`，Android SDK 35，page size 4096）上以真實 OpenCode 2.4.2 + 同機 Go Bridge 完成 22 個 checkpoint 全 PASS：

`ROOTFS_READY` → `OPENCODE_VERSION exit=0 opencode v2.4.2` → `RUNTIME_START` → `AUTH_MATRIX 200/401/401` → `BRIDGE_START` → `BRIDGE_AUTH_MISSING 401` → `BRIDGE_AUTH_WRONG 401` → `WORKBENCH_SHELL 200` → `BRIDGE_AUTH_VERIFIED 200` → `WORKBENCH_ASSET 200` → `WORKBENCH_POST_UNAUTH 401` → `TASKS_BEFORE 200` → `SESSION_CREATE 200 ses_…` → `WORKBENCH_POST_NOINFER 503` → `TASKS_AFTER_POST 200 (failed)` → `WORKBENCH_POST_REAL 200 (reused)` → `PORTS_CLOSED` → `RUNTIME_RESTART` → `SESSION_AFTER_RESTART`（同一 id）→ `BRIDGE_RESTART 200 (requests:1,tasks:1)` → `FINAL_STOP`。

JUnit：`tests="1" failures="0" errors="0" skipped="0"`，`BUILD SUCCESSFUL in 1m 45s`。

## 5. UI/UX 與 a11y（P1-B）

- Launcher 啟動 → 模式選擇頁（「在本機執行」/「連接私人工作台」）→ 點開始 → 準備 Runtime → 工作台實際載入（`今天要完成什麼？`、快速開始卡片、暖白 `#f6f5ef` / 苔綠 Material 1）。
- 五個導覽分頁逐一驗證：工作、任務紀錄、檔案、工具、設定；標題與內容正確切換。
- 誠實標記：檔案頁「PDF/Office 解析與 Runtime 附件傳輸留待後續整合」；設定頁「Agnes 帳號 · 待驗證」、「本版未接入」；沒有假按鈕冒充功能。
- 主題切換、WebView/EditText hierarchy、142px 高的輸入框、touch target、focus-visible、prefers-reduced-motion、system-ui 字體（跟隨系統字樣縮放）、IME 組合保護（`!e.isComposing`）均存在於既有 HTML/CSS/JS，本輪只做實際操作驗證未改動。
- accessibility-engineering skill 不在 catalog（unavailable），以 frontend-ui-engineering 的 WCAG 2.1 AA checklist 覆蓋。

## 6. 生命週期（P1-D）

Launch → Start → 橫屏旋轉（工作台完整、owned 進程 2）→ HOME 背景（2）→ 前景恢復（工作台還原、2）→ BACK 停止（5 秒後 1、12 秒後 0）；無全域 killall、無開機服務、無 watchdog。證據：`.toolchain/r10/r10-lifecycle.txt`。

## 7. 效能（P2）

| 指標 | 實測（emulator） |
|---|---|
| App PSS / RSS | 45,313 KB / 143,204 KB |
| App threads | 24 |
| libopencode2_bin RSS | 159,140 KB |
| libproot.so RSS | 3,584 KB |
| Idle CPU | 0.0% |
| Page size | 4096（16KB runtime NOT_RUN；靜態 LOAD alignment ≥16KB） |
| Stop 後殘留 owned process | 0 |

## 8. 未通過 / 未執行 gate（如實）

| Gate | 狀態 | 原因 |
|---|---|---|
| LIVE provider Turn / Journal turn-level | `PROVIDER_BLOCKED` / `NOT_RUN` | 無 Owner 明確推論授權；未用 DSH 工程 API Key、未換 Provider |
| 實體裝置 | `DEVICE_BLOCKED` | adb 只有 emulator-5554 |
| Connected 遠端動態回歸 | `CONNECTED_INFRA_BLOCKED` | 無授權 HTTPS test bridge；僅 URL 格式驗證（http:// 與 userinfo 被拒） |
| 16 KB page runtime | `16KB_RUNTIME_NOT_RUN` | 無 16 KB page 裝置 |
| 第三方 publisher 信任與再散布授權 | `RELEASE_READY: NO` | Androc / PRoot / OpenCode 需 Owner 裁決 |
| iOS C1 Direct Provider | 未啟動 | ADR 未批准 |

## 9. 技能 receipts

實際載入：using-superpowers、systematic-debugging、test-driven-development、verification-before-completion、addyosmani-security-and-hardening、addyosmani-code-review-and-quality、addyosmani-frontend-ui-engineering、addyosmani-performance-optimization、addyosmani-documentation-and-adrs、multi-agent-handoff。unavailable：accessibility-engineering（以 frontend-ui 的 WCAG checklist 覆蓋）。

## 10. 下一步最小工作

1. Reviewer 對帳 `R10_CHECKPOINTS.json` 與 `evidence/`。
2. 若要解 `PROVIDER_BLOCKED`：取得 Owner 一次簡短推論的明確授權，核對合法 provider/零價格/deny policy 後才跑單一 turn。
3. 真機到位補 `DEVICE_VERIFIED`；16 KB 裝置到位補 `16KB_RUNTIME_VERIFIED`；第三方授權裁決後才評估 `RELEASE_READY`。
