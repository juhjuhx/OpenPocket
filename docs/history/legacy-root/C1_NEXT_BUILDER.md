# C1 Next Builder — Direct Provider 接續工作單（iOS / iPad）

> 派發與開始都需 Owner 明確批准。本工作單由 R11 整理，狀態 **OWNER_APPROVAL_PENDING / NOT_STARTED**。

## 接管後第一步
1. 讀 `C1_DIRECT_PROVIDER_ADR.md`（本輪已更新）、`C1_MVP_ACCEPTANCE.md`、`PRODUCT_CAPABILITY_MATRIX.md`、`R11_ACTIVATION_STATE.json`（`ios_c1_approval` 欄）。
2. 確認 `ios_c1_approval.value == true` 且有 permitted provider/model + cost cap；若無，停在 OWNER_APPROVAL_PENDING，不做任何 build/網路/憑證操作。
3. 單一 Builder 接手；不重做 Android R05–R11、不改 Go Journal/Bridge、不開第二個 jailbreak/Bitness 路徑。

## 允許範圍（批准後）
- 新增 iOS native module（SwiftUI + URLSession + Keychain + 本機 transcript），與既有 Android/Go 模組並存。
- 逐 provider 釘選合法 API 契約（endpoint/model/price/usage/terms），只做文字 Turn 的最小 adapter。
- Simulator build/test；真機需獨立 device 授權。

## 禁止
- 不使用 DSH 工程 API Key、不硬編碼憑證、不進 UserDefaults/JS/URL/log。
- 不隱性付費 fallback、不突破限額、不換 provider 繞過阻斷。
- 不移植 Android PRoot/OpenCode、不降安全政策、不新增 RAG/向量DB/MCP/plugins/automations。
- 不 push/merge/force-push、不觸發 Actions、不擅自 distribution。

## 交付與 Gate
- 更新 ADR 為 Accepted（引用本輪草案）、TODO/RESUME、`C1_CHECKPOINTS.json`、`docs/evidence/C1_*`。
- 每關卡記 SHA、Xcode 版本、命令、exit、測試分母、app/ipa SHA256。
- 完成停在 `C1_REVIEW_PENDING`（simulator only 則附 `C1_DEVICE_BLOCKED`）；上架/distribution 另需 C2 Owner 授權。

## 交接提示
歷史：C1 ADR 自 R03 起即 DRAFT；R04/R09/R10/R11 均未批准。Owner continuity 三文件（PRODUCT_AND_DECISIONS.md / STATUS_AND_ROADMAP.md / NEXT_BUILDER.md）與 R03 canonical Reviewer 包本機未取得，不得據此杜撰產品決策；取得後標 provenance + SHA 再同步。
