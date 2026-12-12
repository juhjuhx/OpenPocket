# UPSTREAM_LICENSE_STATUS.md — 上游 Mobile 授權狀態（R12）

> 日期 2026-12-01；Builder DSH。本檔記錄**可觀察事實**，不是 ChatGPT 的 independent verification。

## 現況：LEGAL_REUSE_BLOCKED（禁止重用官方 App 原始碼）

| 查證項 | 方法 | 結果 |
|---|---|---|
| Repository 公開性 | `git ls-remote` + GitHub API | public，`full_name=anomalyco/opencode-android` |
| GitHub license metadata | `GET /repos/anomalyco/opencode-android/license` | `404 Not Found`（license = null） |
| 根目錄授權檔 | raw URL probe @ pinned SHA：`LICENSE`/`LICENSE.md`/`LICENSE.txt`/`COPYING`/`COPYING.md`/`NOTICE` | 全部 404；抓取的檔案樹中未見專案根授權 |
| 個別授權 | 上游 `AGENTS.md` / README | 字型 Inter、OpenMono 為 OFL 且 licence text 隨附；Mermaid 等個別授權存在 |
| 上游 Core | 既有 `RUNTIME_LOCK.json` / `THIRD_PARTY_NOTICES.md` | OpenCode Core 2.4.2 為 MIT（**僅 Core**，不自動涵蓋獨立 Android App） |
| 官方 release APK | GitHub asset digest | `dev-latest` APK SHA256 `073b36b8…46398a9`，144,268,902 B，commit `0455643d…`（≠ pinned research SHA） |
| iOS repo | `GET /repos/anomalyco/opencode-ios` | 404；無法取得私有/ unpublished 原始碼 |

## 與 ChatGPT 前置調查的關係
ChatGPT 前置結論（public repo / license metadata null / 無根授權 / 個別授權存在 / iOS repo 404 / Core MIT 不涵蓋 App）**全部與本輪 Builder  observation 一致**。此一致性不構成新的獨立驗證——兩者皆為公開端點觀察。

## 取得的 legal 含義
- OpenCode Core MIT **不**授權重用 `opencode-android` 這個獨立專案的 Kotlin 模組、資產或品牌。
- 無根授權 = 無明確條款可重用其原始碼；「公開可讀」≠「可合法複製/改作/再散布」。

## 本輪允許 / 禁止（依工作單 §3）
允許：相容性分析、公開 API 研究、官方二進位測試（需另行安裝授權）。
禁止：
- 複製官方 App 原始碼進 OpenPocket；
- 直接搬移 Kotlin 模組、資產或品牌；
- 發布衍生 APK；
- 逆向取得私有 iOS 原始碼；
- 冒充官方 App。

## 解鎖條件
若上游之後新增 LICENSE，需保存：確切授權全文、授權 SHA256、適用日期、適用範圍（模組/資產/品牌），提交 PMO 後才能重新評估。目前 `LEGAL_REUSE_BLOCKED` 不自動解除。
