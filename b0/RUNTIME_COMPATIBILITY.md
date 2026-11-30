# B0 — Android Runtime 相容性評估（靜態／版本層級）

狀態：**CONDITIONAL / 真機未驗證**（不可解讀為通過）

## 1. 版本對帳

- OpenPocket 現有 Go Bridge 釘 pin OpenCode **v2.4.2**（A1–A4 已驗證桌面 API contract）。
- Spectra010s release v2.4.2 的 `supply-chain-lock.json` 指向 opencode source commit `fc31a485317970bcf6be7b431a9830aaef875731`，source SHA256 `81f3d918…8e9b6`，Bun 1.4.4、OpenTUI 0.9.9。該 commit 已由 GitHub API 確認存在且訊息為 `release: v2.4.2`。
- Release tag commit `dc529b92…` 為 packaging repo commit（`ci: remove the stale APT repair workflow`），與 source commit 不同但版本號一致。
- 因此版本維度相容；**Android ABI／實際事件路徑尚未在真機驗證**。

## 2. API contract 映射（推論，非 Android 實測）

| OpenPocket 依賴 | v2.4.2 contract（桌面已驗證） | Android bundle 靜態證據 |
|---|---|---|
| `GET /api/model`（zero-price policy） | `{"data":[Model...]}`、`cost.input/output/cache.read/write` | 同一 source commit；bundle 為 JS module graph + Bun launcher |
| `POST /api/session` / `GET /api/session/:id` | `location.directory`、`agent`、`model` | 同上；session 資料應位於 Termux app-private prefix，未實測 |
| `POST /api/session/:id/prompt`（caller-supplied id） | 同 id 重送回原項目、跨 session 409 | 同一 source commit；未實測 |
| `GET /api/session/:id/message?cursor=` | `cursor.next/previous`，只帶 cursor | 同上；未實測 |
| `POST /api/session/:id/interrupt` | `interrupted` boolean | 同上；未實測 |
| `GET/POST /api/session/:id/permission...` | `once/reject`、`source={type,messageID,id}` | 同上；真實 permission 仍 BLOCKED（沿用既有證據） |

## 3. native ABI 查驗

以 ELF section 解析（見 `logs/elf.txt`）：

| 檔案 | 動態需求 | 判定 |
|---|---|---|
| `libopentui-j93g54dy.so` | libc.so, libdl.so, libm.so | bionic 相容（Release notes：Zig 0.17.1 針對 bionic 建置） |
| `librust_pty_arm64.so` | libc.so, libdl.so | bionic 相容 |
| `libfff_c-fq9npn8n.so` | libc.so, libdl.so, libm.so, libz.so | bionic 相容 |
| `watcher.node` | libc++_shared.so, libc.so, libdl.so, liblog.so, libm.so | bionic/Termux 相容，需 `libc++` 依賴 |
| `iroh.linux-arm64-gnu-y1p1fc85.node` | ld-linux-aarch64.so.1, libc.so.6, libgcc_s.so.1, libm.so.6 | **glibc 目標**；JS chunk 直接 reference 該路徑；是否於 Android 啟動時載入無法靜態排除 |

結論：不能在沒有真機的情況下宣稱 ABI 完整相容。`iroh` 是 P0 風險，必須在真機首次啟動時確認。

## 4. 不依赖家用電腦

bundle/deb 皆為本地可安裝資產；launcher 以 `OPENCODE_ROOT` + Bun 在本機 prefix 執行。但「不依賴家用電腦」需真機離網啟動驗證，本輪 **未驗證**。

## 5. 禁止事項落實

未執行 curl|sh、未用 root、未關閉 SELinux、未繞過 Android W^X、未啟用 Automations／重型 MCP／RAG／Skills。建議設定 `"automations": false`，並不使用 plugin `name@latest` 自動更新。
