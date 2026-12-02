# RESUME.md — OPENPOCKET-R19-DSH-TO-OPENCODE-CANONICAL-INTEGRATION (DSH Builder A)

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder / Reviewer 的精確恢復點。不以 R15/R16/R17/R18 過期內容恢復開發；恢復時請以 canonical HEAD 為準。

## Current objective
DSH 最終收束並移交：完成 R19-A（A01 工作區拓撲盤點 → A08 DSH 最終交付與退場），交由 OpenCode 執行 R19-B/C/D（接管驗收、雙主線 Git integration、正式工作區合流）與 R20（產品續跑）。不重新開發 OpenPocket，不重寫產品骨架，不丟棄既有成果。

## State（2026-12-02 R19-A04，Asia/Taipei）
- **工作區**：`~/Desktop/OpenPocket` 唯一正式 ROOT；`OpenPocket-DeepSeek` 為同 `.git` 的 linked worktree（DSH 執行）；`OpenPocket-opencode` 非獨立 repo（含 OpenCode R08 未提交變更與建置產物）；`OpenPocket-Handoff` 為 R08 歸檔；`OpenPocket-Archive` 空目標。
- **ROOT main**：HEAD `3a1b2c92b8bd95d61f5726e4cf2ae7550faccccb`（UPLOADED_MAIN_HEAD，R07-era 基線），tree `592a3d72…`，乾淨。
- **DSH branch `builder/deepseek-r08`**：HEAD `20a8218174b87d97d588442eb99e8afa30e62649`（完整 SHA，R18 最終交付頭），乾淨；`main..DSH = 0 left / 28 right`（純線性擴展，main 為嚴格祖先）。
- **OpenCode 單獨歷史**：無（非獨立 repo；其 R08 已併入 DSH 28 commits）。
- **產品基線 APK**：`1ceec623…59e5`（R09）未重編、未改名。Go bridge、Journal v2 無修改。
- **Last verified checkpoint**：headless `RESULT passed=65 failed=0`（R17）；`go test/vet/build` ok、`node --check` ok；`git fsck --full` exit 0；`git diff --check` exit 0。
- **R18 dist 對帳**：source.zip `6b2e262f…`、bundle `0889e7ff…`、review-delivery.zip `479b0cfd…`、RELEASE.txt `95051061…`，shasum -c 8/8 OK，bundle verify complete history。

## 本輪實際完成（R17→R18 已做，列為既有成果）
1. R15 四項 Reviewer 缺陷 RED→GREEN（Keychain final class / Context 單一 serializedPayload / Persistence corrupt-index 安全），headless 37→65 斷言全過。
2. R16/R17 Direct Provider 架構收斂：HTTPS-only OpenAI-compatible adapter + C1OriginGuard；C1Client @MainActor + authorizeLive/costVerified + 真 cancel + unknownOutcome 不重送；本機 conversation 工作台；ADR OWNER_APPROVED。
3. R17 P0 缺陷修復：配置檔切換 guard / Keychain 憑證讀取 / base URL 驗證 / wire max_tokens=128 / 耐久 admission ledger / 單一 in-flight / 所有權守衛 / 持久化失敗回滾。
4. R18 SHA-bound 交付（dist/r18 四檔）與 R18_FINAL_STATE.md（三張 Mermaid、四層棧、ASCII tree）。
5. R19-A01 工作區拓撲盤點（WORKSPACE_TOPOLOGY.json / WORKSPACE_INVENTORY.md）。

## 下次恢復的精確動作
1. 讀 `WORKSPACE_TOPOLOGY.json`、`WORKSPACE_INVENTORY.md`、`TODO.md`（R19 區段）、`STATE.md`、`CONTRACT.md`。
2. 確認 DSH 唯一寫入鎖；無其他 Builder。
3. 執行 R19-A04→A08：修正 STATE/TODO/RESUME/Checkpoints；建立 archive/r19-pre-integration-main、archive/r19-dsh-final、archive/r19-opencode-before-takeover（opencode 非 repo → tar 快照，非 git ref）；執行必要回歸（go test/vet/build、node --check、Swift headless 65/65）；生成 R19 接管契約文件；建立 source.zip/.bundle/takeover.zip/RELEASE.txt/SHA256SUMS；ZIP CRC + bundle verify + 隔離 restore + fsck + SHA256SUMS 全通過後釋放工作鎖、停止產品修改、不自主開啟 R20。
4. 交由 OpenCode：讀 OPENCODE_TAKEOVER.md + HANDOFF_STATE.json，核對 SHA 後取得寫入權（B01–B03），執行 C01–C07 integration（預期 fast-forward main → DSH；OpenCode 無獨立提交歷史），執行 D01–D09 workspace closure，輸出 D09 最終 SHA-bound 交付。

## 陷阱
- 不要把 headless Swift 65/65 當成 iOS simulator build 或可安裝 App（IOS_BUILD_DEFERRED_BY_OWNER，無 Xcode）。
- 不要把 adapter contract 通過當成 LIVE_PROVIDER_VERIFIED（PRODUCT_CREDENTIAL_MISSING / PROVIDER_QUOTA_UNVERIFIED，live requests=0）。
- 不要把 R14 `API_VERSION_MISMATCH` 當成已確認根因（現為 SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED）。
- `C1ProviderAPI.swift` 的 `/api/model`、`/api/session` envelopes 只供離線測試，不是 Direct Provider API。
- 官方 App package 是 `ai.opencode.mobilecode.debug`，不是 `app.openpocket.client`。
- 期望 HEAD 應為 DSH 完整 SHA `20a8218…`（非 R17 `43adac79…`，非前綴補齊的 da2d231/20a8218）。
- OpenPocket-opencode 是 untracked 目錄（非 repo），其 R08 變更無獨立 git ref；恢復需用 tar 快照而非 git checkout。
- Provider缺失不阻斷交接；Xcode缺失不阻斷交接；Headless產品CLI未完成，列為 OpenCode 接管後第一項產品任務（R20-01）。

## 陷阱補充（R19）
- 不得自行假冒 OpenCode 接管；DSH 完成 handoff 即停止寫入。
- 不得重新執行 DSH 已完成的工作（OpenCode 接管後）。
- 不得 GitHub push / PR merge / Actions / force push / 改寫已存在歷史。
- 不得新增未批准依賴、不得重設 Runtime、不得重新啟動官方 Android interop 研究。
- 未批准真機安裝；不掃描其他 Agent 秘密；不擅自挪用 Agent 認證；不付費 fallback；不自動重送。