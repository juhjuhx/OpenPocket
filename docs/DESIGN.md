# Product / Design · R2 canonical

OpenPocket 的第一層是「今天要完成什麼」，不要求用戶先懂模型、terminal 或 API。主要操作順序：描述目標 → 選資料 → 確認允許的操作 → 實際執行 → 驗證 → 帶走成果。桌面 rail、手機五個入口（工作/任務/檔案/工具/設定），同一套原生 Web UI；原生層只做 OS 有關的 pairing、選檔、分享與生命週期。主畫面不提供模型 picker；advanced diagnostics 顯示實際 route、成本、限制與失敗，不隱瞞付費或資料外送。

Material 1 keylines、4/8px rhythm、44px 觸控、150ms 有意義的狀態變換、原生字體、focus-visible、reduced motion。淺色 #f8f7f2/#242820/#365d48，深色 #151916/#edf1e9/#b6d8b9。保留暖白/苔綠、紙面感、克制陰影、Mac 檔案預覽與 LazyVim command palette；不增加玻璃、裝飾圖、滿版卡片、遠端字型。任務參考 Jira issue/status 與 Manus/WorkBuddy artifact-first；OpenBot/Orca worktree 只借權限與工作區邊界，預設不平行開多 Agent。

| 頁面 | R2 實作 | Gate 目標 |
|---|---|---|
| 工作 | 文字草稿、真實 Runtime polling adapter、停止請求、離線預覽 | 真實事件/權限卡/成果驗收 |
| 任務 | 本機預覽歷史、目前 live 任務 | durable journal、恢復、搜尋、真實狀態 |
| 檔案 | 本地選擇、文字/圖片預覽、明確引用文字、Markdown 匯出 | PDF/Office、實際 workspace artifact manifest/分享 |
| 工具 | 候選 Skill/command palette | 經驗證的 Runtime tool/skill |
| 設定 | 深淺、預覽/配置狀態、Agnes 待接入 | 配對/合法 provider/用量與資料邊界 |

UI 必須區分「預覽草稿 / 排隊 / 處理中 / 完成 / 停止 / 需處理 / 狀態待確認」，不可顯示假推論或假進度。附件僅在瀏覽器記憶體，最多 20 檔/64 MiB，文字預覽 1 MiB、引用單檔 8 KiB、總 prompt 16,000 bytes；不在不同任務間殘留。任務頁不等同持久化 live 任務。高密度歷史、實機 safe area、觸控/鍵盤、螢幕閱讀器、錯誤/空狀態、語音選配在各 Gate 驗收。
