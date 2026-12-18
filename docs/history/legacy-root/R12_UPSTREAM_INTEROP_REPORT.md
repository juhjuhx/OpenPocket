# R12_UPSTREAM_INTEROP_REPORT.md — 官方 Mobile 與 OpenPocket 上游互通研究

> 日期 2026-12-01；Builder DSH；PMO/Independent Reviewer ChatGPT。
> 本輪**無產品碼修改、無 APK 重建、無模型推論、無官方 APK 安裝**。
> 狀態：`UPSTREAM_CONTRACT_REVIEW_READY / INTEROP_BLOCKED_WITH_EVIDENCE (APK_INSTALL_APPROVAL_PENDING) / R12_REVIEW_PENDING`

## 1. 執行摘要
- 基線：`1622c4d`（R11），產品基線 `8812c46` 為祖先，工作樹乾淨、fsck exit 0；R09 APK / R11 source+bundle SHA 與工作單逐字一致。
- 上游：官方 Android repo @ pinned SHA `cc38316` 為 public、license metadata null、根授權檔全部 404；iOS repo API 404。
- 契約：官方 Android 直接 consume V2 `/api/*` + Basic + SSE/pairing；OpenPocket 走 Go Bridge 政策層 + 自建 `/pocket/*` + 兩段隔離 Basic。**僅底層 Session/Model API 部分重疊，不能同名即相容**。
- 安全：定義 ADR 三方案；A（官方 App 直連正式 Runtime）否決；C（受限介面）為建議路線；B（隔離測試 Runtime）可選但未獲 APK 安裝授權。
- 互通測試：**未執行 live 互通**——官方 `dev-latest` APK commit `0455643d` ≠ pinned research SHA，安裝超出既有授權 → `APK_INSTALL_APPROVAL_PENDING`。未送 prompt、未呼叫模型、未開 LAN。

## 2. 實際 API 相容性（摘要，詳見 MOBILE_V2_CONTRACT_MATRIX.md）
| 契約項 | OpenPocket | 官方 Android | 判定 |
|---|---|---|---|
| `/api/model` | 有（零價格過濾） | 有（LiveCatalog） | PARTIAL/DIVERGENT（政策不同） |
| `/api/session` 系列 | 后端使用，前端封裝 `/pocket/*` | 直接 REST + SSE | PARTIAL |
| `/api/event` SSE | 無（polling） | 有 | GAP |
| Pairing | 無 | `opencode pair`/deep link，拒純 loopback | GAP |
| Permission/Form | 自建狀態機 + Journal | LiveEvents | DIVERGENT |
| HTTP Basic | 兩段 realm 隔離 | username/password 或 pairing token | 形式上相同、憑證隔離 |

## 3. 三張 Mermaid

### 3.1 官方 App 與 OpenPocket 完整資料流
```mermaid
flowchart LR
  subgraph Official["官方 OpenCode Android (Kotlin/Compose)"]
    OA[AppFeaturePairing / manual server]
    OC[OpenCodeClient authorize Basic]
  end
  subgraph OP["OpenPocket V2 (Android Standalone)"]
    WV[WebView 工作台<br/>web/app.js]
    BR[Go Bridge :8787<br/>router.eligible + Journal + Permission]
    RT[OpenCode 2.4.2 :4096<br/>PRoot/Alpine]
  end
  OA -->|直接 /api/* + SSE + Basic| RT
  WV -->|/pocket/* + local realm Basic| BR
  BR -->|/api/model,session,prompt<br/>+ OPENCODE_SERVER_PASSWORD| RT
  BR -.政策執行點: 零價格/Journal/Permission.-> WV
  OA -.若直連正式 Runtime 會繞過上述政策.-> BR
```

### 3.2 產品模組依賴（R11 → R12，無產品碼變更）
```mermaid
flowchart TB
  R11[R11 文件層<br/>ACTIVATION_STATE / CAPABILITY_MATRIX / C1 ADR] --> R12[R12 研究層（本輪新增）]
  R12 --> LOCK[UPSTREAM_MOBILE_LOCK.json]
  R12 --> LIC[UPSTREAM_LICENSE_STATUS.md]
  R12 --> MAT[MOBILE_V2_CONTRACT_MATRIX.md]
  R12 --> ADR[ADR-MOBILE-INTEROP.md PROPOSED]
  R12 --> C1I[C1_UPSTREAM_IMPACT.md]
  R12 --> CP[R12_CHECKPOINTS.json]
  PRODUCT[R09/R10/R11 產品碼與 APK] --- R12
  NOTE[無產品碼改動 / 無新 APK / 無 iOS build]
```

### 3.3 互通里程碑與 Runtime 狀態
```mermaid
stateDiagram-v2
  [*] --> CONTRACT_REVIEW: P0-A~P0-D source analysis
  CONTRACT_REVIEW --> APK_INSTALL_PENDING: P0-E 需安裝官方 APK
  APK_INSTALL_PENDING --> READ_ONLY_VERIFY: Owner 授權 + 隔離環境 + 手動 loopback
  READ_ONLY_VERIFY --> ADR_DECISION: 路徑 C 契約審核
  ADR_DECISION --> [*]: R12_REVIEW_PENDING / Owner 批准
  APK_INSTALL_PENDING --> BLOCKED: 無授權 → INTEROP_BLOCKED_WITH_EVIDENCE
```

## 4. Android / iOS 下一階段
- **Android**：待 Owner 批准官方 APK 安裝（精確方案見 ADR §B），方可做一次有明確假設的 manual-loopback read-only 驗證；預期結果僅為 `OFFICIAL_ANDROID_LOOPBACK_VERIFIED` 或 `MANUAL_LOOPBACK_REJECTED / API_VERSION_MISMATCH / AUTH_CONTRACT_MISMATCH / ISOLATION_BLOCKED` 的如實記錄。完整雙向整合須走路徑 C 的新 ADR。
- **iOS**：官方 App = Connected Remote，不是 C1；C1 維持 `OWNER_APPROVAL_PENDING / NOT_STARTED`，見 `C1_UPSTREAM_IMPACT.md`。

## 5. 實際測試 / 未測
- 已測（唯讀/本機）：git 對帳、GitHub API / git ls-remote、raw 檔案抓取、SHA 計算、adb 裝置列舉、source-level contract 比對。
- 未測：官方 APK 安裝、手動 loopback 互通、SSE、prompt/tool、模型、付費 provider、真機、iOS build。
- 如實標記：`APK_INSTALL_APPROVAL_PENDING` / `INTEROP_BLOCKED_WITH_EVIDENCE`。

## 6. 上游授權狀態
`LEGAL_REUSE_BLOCKED`：repo public 但 license metadata null、無根授權、Core MIT 不涵蓋 App；不可複製 Kotlin 模組/資產/品牌、不可發布衍生 APK、不可逆向 iOS。詳見 `UPSTREAM_LICENSE_STATUS.md`。

## 7. 不需 Owner 批准新架構（現在）
本輪僅研究與文件，未提出需立即批准的架構变更；但**若**要進入 P0-E live 互通需 Owner 批准官方 APK 安裝，**若**要產品整合需批准新 ADR（路徑 C）。

## 8. 不變的既有 Gate
`DEVICE_BLOCKED` / `PROVIDER_BLOCKED` / `REAL_PERMISSION_GATE_BLOCKED` / `IOS_C1_OWNER_APPROVAL_PENDING` / `RELEASE_READY_NO` 均不因官方 App 發布自動解除。
