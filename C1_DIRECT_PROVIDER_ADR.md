# ADR 草案 — C1 Native Direct Provider（非正式批准）

狀態：**DRAFT / 未經 Owner 裁決** · 日期：2026-11-30 · 來源：R03 指令授權的研究範圍，非 Reviewer canonical 文件

## Context

現有 OpenPocket 以 Go Bridge + 原版 OpenCode v2.4.2 Runtime 為核心；iOS 目前只有 connected client 候選。Owner 的 Mobile First 方向要求 iOS 具備獨立聊天與日常工作能力、無 home server 也能使用。Direct Provider 是**獨立執行模式**，不是替代 OpenCode Runtime 的預設路徑。

## 研究範圍（只研究，不實作）

- iOS：SwiftUI、URLSession、Keychain；本機 transcript、context budget、selected files、export/import。
- Android/iOS 共用概念資料契約：Task / Request / Turn / Admission / Outcome / Workspace / Permission。
- 合法 Provider API、授權、價格與隱私；禁止隱性付費 fallback。
- Native Direct Provider 與原版 OpenCode Runtime 的執行邊界。
- Material 1 與既有 vanilla 前端的相容性。

## 候選設計（未驗證）

1. Native client 直接呼叫合法 Provider API（BYOK 或官方授權），Go Bridge 不參與；iOS 以 Keychain 存憑證，URLSession 負責網路。
2. 共用概念契約可沿用 Journal v2 的 Task/Request/Turn/Admission 形狀，但**不共用 Go journal 檔案格式**；native 端另定本地持久化格式。
3. Context budget、selected files、transcript 是 native 層職責；需明確檔案選擇與 export/import 邊界，不引入廣域儲存權限。
4. Offline/no-home-server 是 Direct Provider 的價值主張，但需先證明授權、成本上限與隱私邊界。

## 風險與限制

- 未驗證 Provider 條款、價格、API 穩定性與 iOS 背景執行限制；不得視為已選型。
- 不可隱性切付費；必須有明確 cost cap、帳單可見性與使用者授權。
- Direct Provider 不應侵蝕原版 OpenCode Runtime 的 zero-price 政策與 admission identity 契約。
- 未 implementing、未新增依賴、未建立 second Builder。

## Decision（待裁決）

本 ADR 僅記錄研究邊界。正式 Decision 需 Owner 明確批准，且不得與 B0 真機前置條件混為一談。B2/B3 仍以 B0 真機證據為前提。

## Re-evaluation trigger

Reviewer 返回 R03、canonical 文件取得、B0 真機證據或 Owner 明確 Direct Provider 授權後，才升級為正式 ADR 並另立實作 Gate。
