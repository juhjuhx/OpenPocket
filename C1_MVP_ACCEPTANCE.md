# C1 MVP Acceptance — Direct Provider（iOS / iPad）

> 狀態：**OWNER_APPROVAL_PENDING / NOT_STARTED**。本文件是條件式驗收清單，不代表任何 iOS build/測試已執行。

## 前置（缺一即 BLOCKED）
1. Owner 明確批准 C1 開發與acceptable provider/model、cost cap、credential 來源。
2. Xcode / signing team / test device （simulator 可先做）可用且有授權。
3. Provider 條款、價格、 usage/cost 回執來源已逐項釘選。

## MVP 範圍（只做 These）
1. **獨立對話**：iPhone/iPad 不依賴家中電腦，Starting from app launch → conversation list → chat → 純文字 Turn → streaming/polling completion → assistant 全文呈現。
2. **合法 Cloud Provider**：至少一個 provider/model 完成 credential 輸入（Keychain）、要求、回應正規化、request id 對應、usage/cost（若可得）。unknown price → 停止。
3. **Context Harness（輕量）**：transcript budget、selected files（明確上限）、不自動注入敏感目錄。
4. **本機 history**：atomically persisted transcript + session lifecycle；Stop → Restart → 原 session 與 assistant 回應讀回；無自動重送、無重複計費。
5. **Export/Import**：可讀格式（不含憑證），import schema 驗證與 path boundary。
6. **SwiftUI navigation + Material 1**：暖白/苔綠、深色、system-ui、可達性（touch target、focus/voice-over 基本檢查）。
7. **未來相容**：Concept contract 保留 Task/Request/Turn/Admission/Outcome 語意；不假裝共用 Go journal 檔。

## 明確 Non-Goals（不算 MVP）
- on-device / offline inference（Cloud Provider 仍需網路）。
- Android PRoot/OpenCode 移植；iOS jailbreak/root/企業簽名規避。
- MCP/plugins/automations、檔案索引/RAG/向量DB、第二 Agent engine。
- 分享/附件大量檔案傳輸（另立 D gate）。
- 正式 App Store 上架 / distribution（C2 separately gated）。

## 驗收關卡（每項需 SHA / 環境 / 命令 / exit / 分母）
- C1-BUILD：Xcode 版本、iOS deployment target、simulator build 成功、app SHA256。
- C1-AUTH：正確/缺少/錯誤 credential 的三態；Keychain 只在解鎖後可取；無憑證進 JS/URL/log。
- C1-TURN：至少一次合法純文字 Turn；HTTP admission → request id → assistant 全文 → completion → journal/transcript terminal state → usage/cost 或 COST_UNVERIFIED。
- C1-LIFECYCLE：背景/前景、App restart、Stop/Restart、原 session 讀回、無重複送/計費。
- C1-UI：SwiftUI navigation、Material 1、深色、可達性基本檢查。
- C1-HISTORY：export → clear → import 還原；schema 與 path boundary 驗證。
- C1-SAFETY：automations=false、無 MCP/plugins、無隱性付費 fallback、無遠端憑證外流。
- C1-REVIEW：independent reviewer 對帳上述 SHA 與回執；status → `C1_REVIEW_PENDING`。

## 停止條件
未取得 Owner 明確授權 → 停在 `OWNER_APPROVAL_PENDING / NOT_STARTED`，不 build、不發 IPA。
付費/配額不可驗證 → `COST_UNVERIFIED`，停止 Turn。
無 iOS 真機 → `C1_DEVICE_BLOCKED`，只交 simulator receipt。
