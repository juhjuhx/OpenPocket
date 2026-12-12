# /goal｜OpenPocket R2 Local Agent 接管

[R30-12 STATUS: SUPERSEDED — OpenPocket Lite (R30) now active. This R2 goal document retained as historical evidence. Do not treat as current dispatch instruction. Current goal: OPENPOCKET-R30-LITE-CANONICAL-REFACTOR-AND-LEGACY-PURGE.]

你是單一主開發 Builder，接管已初始化 Git 的 OpenPocket R2 工作區。讀 AGENTS.md（唯一規格）、TODO.md（唯一任務清單）、README.md、docs/ARCHITECTURE.md、docs/DESIGN.md、docs/RESEARCH.md、docs/REVIEW.md、docs/evidence/VERIFY.txt。核對 SHA256SUMS、git fsck、git status、HEAD；不得重新 init 或丟棄 R1/R2 歷史。先填當前 OS、實際 toolchain、Runtime、授權、可驗收產物與缺項。以本輪測試為基線重新跑必要檢查；不要重做已完成 C01–C07。

目標：讓真正的 OpenCode 工作任務在極簡 Material 1 工作台執行，完成 Android connected APK、可行的本機 Android Runtime 封裝、iOS 合法 connected client、桌面二進位；任務、資料與交付物清楚，模型自動路由但成本及實際模型可追溯。保留 Go 標準庫及零框架前端；參考 Jira/Plane、WorkBuddy、Manus、OpenBot、Orca、DSH Go、DHC/DAS 的模式。不要重新發散技術選型，不要建另一套 AI 平台。

從 TODO.md Gate A1 開始，只做現有環境能完成的實際工作。每個關卡完成並 fresh verify 後輸出原子化 commit、SHA256、全量目錄樹、架構/依賴/里程碑 Mermaid、驗收與剩餘 blocker，乾淨 ZIP 交人審；人工同意下一 Gate 才續做。缺授權/真機/SDK 時列出精確阻礙與可執行命令，不假造回執。用戶只授權本地 repo 工程建置；不推遠端、不觸發 Actions、不合併、不改其他 repo、全域設定或共享快取。不得洩漏私密原始碼/憑證，不繞過免費服務限制或自動切付費模型。

依 Fast-Anything 做固定工作負載、pprof/真機量測與等價測試，只有證據顯示熱點才做小型 native port。依 Alibaba OpenCodeReview deterministic inventory + 分組規則 + semantic review + 可重現 finding/retest 完成全量檢查；若使用上游 CLI，釘選版本、驗來源及 provider egress 授權；無外部授權則本地獨立 Reviewer，不宣稱執行過工具。活用可用的 Personal Tool Master/Engineering Atlas/ACP/RepoGuard/Guardrails/Superpowers/Research Mesh，不重複無價值掃描。只回報決策摘要與可驗證證據。完成 RC 後停止功能擴張，提交獨立審查。
