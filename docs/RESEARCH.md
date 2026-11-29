# 開源借鑑決策｜2026-11-29

研究範圍是輕量工作外殼，不是完整企業 Agent 平台。以下為來源 README/官方文件取證與候選取捨，沒有安裝或移植這些庫。發布前再次核對固定 commit、LICENSE、模型權重授權及安全公告；不得把本表視為 SBOM。

| 領域／來源 | 可借鑑能力 | 決策／驗收 |
|---|---|---|
| [Plane](https://github.com/makeplane/plane)（AGPL-3.0）/ Jira | issue、狀態、triage、sprint | KEEP 任務狀態與交付物；不搬服務或 UI。 |
| [WorkBuddy](https://intl.cloud.tencent.com/document/product/1316/84488)、Manus | 目標導向、授權工作區、結果呈現 | 只借產品模式；不複製商用 UI。 |
| [OpenBot](https://github.com/nightly-labs/openbot)、[Orca](https://www.onorca.dev/)、[OpenHands](https://github.com/OpenHands/openhands) | 工作區/Agent/隔離與結果視圖 | 不引入第二 Agent loop，Gate A/D 使用一個工作任務。OpenBot/Orca 名稱可能有其他產品；KBOT 未唯一定位。 |
| [OpenClaw](https://docs.openclaw.ai/concepts/agent) | 可替換 harness、workspace | 借契約，不搬整個 gateway。 |
| [DHC/DAS](https://github.com/hades60414-sys/DHC-AI-SYSTEM) | 權限、核准、上下文、輸出治理 | 前輪讀 README/架構；本輪僅採方法，沒有複製源碼。 |
| [OpenCode](https://github.com/anomalyco/opencode) / [v2 API](https://opencode.ai/v2/docs/api) / [client](https://opencode.ai/v2/docs/build/client) | 原版 session/model/messages/interrupt | KEEP；Gate A 釘選版本與實測，現有 JSON shape 只是契約候選。 |
| [OpenCode inference terms](https://opencode.ai/docs/console/api/inference/) / [models](https://opencode.ai/docs/models) | 官方目錄與免費通道限制 | 不直接仿造免費推論客戶端；確認實際使用授權，未知價停止。 |
| [OpenCode Mobile Next](https://github.com/Eslamasabry/opencode-mobile-next)、[Android port](https://github.com/LakoMoor/opencode-android) | 本地 runtime 封裝候選 | Gate B 比較實機、ABI、授權、商店政策；不直接複製 APK。 |
| [DSH Go](https://github.com/ccch1mneyyy/dsh-Go)（AGPL-3.0）、[DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness) | Android/iOS thin client、可組合 plugin，README 顯示 iOS 尚在開發/真機驗證，harness 為 developer preview | 借 mobile packaging 與 adapter，不搬整套 Node/Cordis 或 AGPL 程式碼；不默認第二 Runtime。 |
| [Our Free Model](https://github.com/Ebony-Vinyl/dsh-our-free-model) | 動態目錄、可用性與 BYOK | 不復刻停用的免費入口；合法 router。 |
| [DeepSeek API](https://api-docs.deepseek.com/) | OpenAI/Anthropic-compatible API | 優先 OpenCode native provider，需使用者授權、實測模型、費率與上限；不是免費保證。 |
| [Agnes catalog](https://github.com/AgnesAI-Labs/AgnesAI-Models/blob/main/MODEL_CATALOG.md) / [third-party API notes](https://github.com/1038lab/Agnes-AI/blob/main/references/api.md) | Agnes 3.0 Flash 候選 | 官方有效 ID/auth/price 未驗證；Gate E，不寫死 model。 |
| [PDF.js](https://github.com/mozilla/pdf.js) | Web PDF viewer | Gate D 按需 lazy load，離線/大檔/無障礙測試；Apache-2.0 候選。 |
| [MarkItDown](https://github.com/microsoft/markitdown) / [Docling](https://github.com/docling-project/docling) | Office/PDF 結構化解析 | MarkItDown MIT 主機按需工具先評估；Docling 較重，先不引入。 |
| [Excelize](https://github.com/qax-os/excelize) | 純 Go XLSX stream | README 當前要求 Go 1.26+，現有 Go 1.22 manifest 不直接升級；選相容釘選版或拒絕。 |
| [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) / [whisper.cpp](https://github.com/ggml-org/whisper.cpp) | 本機 ASR，前者 README 明列 Android/iOS ARM64 | OS Speech 若可確認離線先試；否則選一個，ASR/CER/RTF/記憶體/耗電與模型授權驗收。 |
| [llama.cpp](https://github.com/ggml-org/llama.cpp) | C/C++ local SLM | 私密窄任務選配，不綁權重；模型 license/RAM/品質/不出網驗證。 |
| [LazyVim](https://www.lazyvim.org/keymaps)、[Material 1](https://m1.material.io/layout/metrics-keylines.html) | command palette、keylines | KEEP 原生前端，不搬 framework。 |
| [Apple review guidelines](https://developer.apple.com/app-store/review/guidelines/) | 分發與執行程式碼限制 | iOS connected、實際簽署；不宣稱 arbitrary IPA 或本地 Linux。 |
| [Fast-Anything](https://github.com/EL4CTEO/fast-anything) | profile→hotpath→replay→A/A→rollback，Go 支援，Android simpleperf 排名 | 本輪 Go 原生 profile/bench/等價；上游 CLI 未裝、DNS 失敗。Gate F 使用固定版本與真機工作負載。 |
| [Alibaba OpenCodeReview](https://github.com/alibaba/open-code-review) | deterministic file selection/rule grouping + semantic agent，`ocr scan` 全檔 | 本輪本地逐模組審查；CLI 未裝與 provider 未授權，Gate F 真實獨立複審。 |

## 取捨
必需依賴仍為 Go stdlib + Web platform。文件、語音、SLM、MCP 只在有可驗收的需求後引入；重型工具不常駐、不預裝權重。未找到可靠的 KBOT 對應來源，不以其他同名專案冒充。外部 repo 內容不等於許可執行，未下載第三方 code。官方 README 取證：Fast-Anything blob `b1f2b5137c2f46230b826d1ad308727fb1f08c0f`；OpenCodeReview `14678eef5a9e6b854d74fcd7c0f19e0c347c6caa`；DSH Go `672bbda2b835652e79b86bf7cc34b002c9e4f20a`。這些是檔案 blob SHA，不是 commit SHA。
