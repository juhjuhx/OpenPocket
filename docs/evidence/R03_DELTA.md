# R03 Delta — Reviewer 交付包與產品規格狀態

日期：2026-11-30 · 狀態：**REVIEW_PENDING / BLOCKED（真機）**

## 1. Reviewer 交付包

- 要求：`openpocket-r03-review-and-canonical.zip`，SHA256 `8c4477740e669f47fd1829acb04e5cbc8d47321ad6bbb818cbc287c3b3e1f6b6`。
- 本機搜尋：Desktop / Downloads / Documents（深度 8）、Spotlight `mdfind`、檔名與 SHA 關鍵字皆**未找到**。
- 因此**無法驗證外層 ZIP 與內部 SHA256SUMS，也無法取得 canonical / review / PROVENANCE.md / NEXT_ACTION.md 原文**。
- 未杜撰這三份文件的內容；`PRODUCT_AND_DECISIONS.md`、`STATUS_AND_ROADMAP.md`、`NEXT_BUILDER.md` 仍列為待補。AGENTS.md 的產品方向更新只依 R03 指令明文，不冒充 canonical 原文。

## 2. 基線對帳

- HEAD（本輪開始）：`5e1fa127b135ce88e5d0aff13a52d42a408f63fe`，等於 EXPECTED_HEAD；工作樹 0 changes；fsck 0。
- Reviewer 已獨立還原 R02：156/156 source、154/154 manifest、81 top-level + 22 subtest、race/vet/JS/Linux build PASS。本輪不重做 A1–A4 closure。

## 3. 本輪實際變更範圍

- `server.go`：permission reply 成功後**先查剩餘 pending**，仍有 pending 即維持 awaiting_permission 並提前回傳；無 pending 才做 timeline reconciliation；pending 查詢失敗回 502 並明確「state uncertain」，不寫入 terminal；reply 不重送。
- `r02_test.go`／`r03_test.go`：R02 既有 regression 之外，新增兩個**不同 Permission ID** 的反例、剩餘 pending + idle/succeeded、全部清空、查詢失敗、重複讀取與終態不倒退。
- `docs/evidence/r7-r03-red.txt`/`green.txt`/`fresh-verify.txt`：RED→GREEN 與完整 fresh verify。
- `AGENTS.md`／`TODO.md`／`ARCHITECTURE.md`／`CHANGELOG.md`／`REVIEW.md`／`VERIFY.txt`／`TREE.txt`／`SHA256SUMS`：R03 delta 與產品方向同步。
- `C1_DIRECT_PROVIDER_ADR.md`：草案，非正式批准。

## 4. 真機與 Android Runtime

- `adb devices` 無裝置；Termux CLI/prefix 不存在；無 Owner 授權 ARM64 真機。
- 真機部分 **BLOCKED**；未模擬、未用 emulator 冒充、未重複下載、未換 Astreele/PRoot/其他 OpenCode 版本、未執行未審查 curl|sh、未用 root/SELinux/W^X 例外。
- B0 既有靜態證據（`b0/`）保留；iroh glibc ABI 仍需真機確認。

## 5. 停止條件

共用核心定向修正完成；Reviewer 原始包缺失與真機缺失如實標記。停在 REVIEW_PENDING / BLOCKED，等待 ChatGPT 獨立審核；不進入 B2/B3/C1 實作。
