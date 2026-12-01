# R09｜Android Standalone Preview 報告

狀態：`ANDROID_STANDALONE_PREVIEW_REVIEW_PENDING` / `DEVICE_BLOCKED`（真機）/ `PROVIDER_BLOCKED`（未授權推論）

- 分支：`builder/deepseek-r08`
- HEAD：`9b839b8`（R09 產品整合）← `6df3177`（R09 本機認證）← `b5c65eb`（R08）
- Worktree：`/Users/huang/Desktop/OpenPocket-DeepSeek`
- 裝置：emulator `b1_avd`（sdk_gphone64_arm64, Android 15 / SDK 35 / arm64-v8a / page 4096 / 2048 MB）

## 1. 這一輪實際解決的問題

R08 證明了 Runtime 能在裝置上跑起來，但留下一個沒有被當成缺陷的缺口：**Go Bridge 只靠 loopback 綁定與 Origin 檢查**。在 Android 上這不是存取控制——同機任何程序都能連 127.0.0.1，也能自行偽造 `Origin` 標頭。R09 的第一件事就是把這個洞補起來，而且用「憑證」而不是「再一層檢查」來補。

第二件事是把 Probe 的能力搬進正式 App，讓使用者看到的是工作台，不是 Prepare / Start / Health / Stop 四個按鈕。

## 2. 本機認證的設計

新增 `POCKET_LOCAL_AUTH` / `POCKET_LOCAL_PASSWORD` 兩個環境變數，與既有 `POCKET_PRIVATE_ORIGIN`（遠端 HTTPS）互斥：

| 模式 | 觸發條件 | 行為 |
|---|---|---|
| 桌面 | 兩個變數皆未設 | 完全不變（既有 loopback + Origin） |
| 本機（Android） | `POCKET_LOCAL_AUTH=required` | `/pocket*` 全部要求 HTTP Basic，realm `OpenPocket local` |
| 遠端 | `POCKET_PRIVATE_ORIGIN` | 既有 `protectRemote`，不變 |

關鍵取捨：**靜態工作台外殼保持公開**（`/`、`/app.js`、`/style.css`），只有 `/pocket*` 需要憑證。理由是 WebView 必須先載入 HTML 才會遇到 API 的 401，平台才有機會透過 `onReceivedHttpAuthRequest` 交付憑證；若連外殼都 401，首次導覽就會失敗。外殼本身不含任何資料或能力，公開它不洩漏任何東西。

憑證來源：Java Host 用 `SecureRandom` 產生 32 bytes base64url，存在 app-private `SharedPreferences`（key `bridge`），只透過子程序環境變數傳給 Bridge。**不寫入** `web/app.js`、HTML、localStorage、URL、Logcat 或 git。Bridge secret 與 OpenCode runtime secret 是兩個獨立值，Bridge secret 不會被傳進 OpenCode 子程序環境。

`POCKET_LOCAL_PASSWORD` 少於 24 字元、或兩種模式同時設定，都是啟動錯誤並 `log.Fatal`——不靜默降級。

## 3. 產品整合

`mobile/android` 從「只有 Connected client」變成兩種入口：

- **在本機執行** → `OpenPocketRuntime.prepare()` → `.start()` → 等 `/api/model` 回 200 → `.startBridge()` → 等 `/pocket/status` 帶認證回 200 → 載入 `http://127.0.0.1:8787/`
- **連接私人工作台** → 輸入 HTTPS 位址（原行為保留）

`onReceivedHttpAuthRequest` 的判斷是嚴格的：只有 `standaloneStarted` 為真、`host == "127.0.0.1"`、`realm == "OpenPocket local"` 三者同時成立才 `proceed()`，否則 `cancel()`。這避免憑證被送到同機的其他 loopback 監聽者。

WebView 設定維持保守：`allowFileAccess=false`、`allowContentAccess=false`、`MIXED_CONTENT_NEVER_ALLOW`、無 `addJavascriptInterface`。`network_security_config` 只對 `127.0.0.1` 開放 cleartext。

## 4. 生命週期缺陷與修正

實測發現：**旋轉螢幕會把整個 Runtime 拆掉**。原因是 `onDestroy()` 無條件呼叫 `stopStandalone()`，Activity 重建就等於關閉服務。

修正兩處：
1. Manifest 加 `configChanges="orientation|screenSize|smallestScreenSize|screenLayout|keyboardHidden|uiMode"`，旋轉不重建 Activity。
2. `onDestroy()` 改為 `if (isFinishing() && standaloneStarted) stopStandalone();`——只有使用者真的結束 App 才停止 owned processes。

驗證：旋轉至橫向後工作台仍在、`libopencode2_bin` 計數 1；轉回直向仍正常；按 BACK 回模式頁後三個 owned process 計數 0、8787 與 4096 皆 refused。

## 5. 動態驗收結果

19 個 checkpoint，全部 PASS（`.toolchain/r09/r09-e2e-checkpoints.txt`）：

| Checkpoint | 結果 |
|---|---|
| ROOTFS_READY | entries=7409, bytes=176,414,620 |
| OPENCODE_VERSION | `exit=0 output=opencode v2.4.2` |
| RUNTIME_START | pid 存活 |
| AUTH_MATRIX | correct 200 / none 401 realm `Secure Area` / wrong 401 |
| BRIDGE_AUTH_MISSING | 401 + realm `OpenPocket local` |
| BRIDGE_AUTH_WRONG | 401 |
| WORKBENCH_SHELL | 200（index.html 2,895 B，無憑證） |
| BRIDGE_AUTH_VERIFIED | 200 `{"journal":"ok","live":true,"mode":"runtime"}` |
| WORKBENCH_ASSET | 200（app.js） |
| WORKBENCH_POST_UNAUTH | 401 |
| WORKBENCH_POST_AUTH | 404 `unknown session`（抵達 handler） |
| TASKS_BEFORE | 200 `{"tasks":[]}` |
| SESSION_CREATE | 200 `ses_dd02f6d11ffek1jDnrzNUVvlNB` |
| PORTS_CLOSED | 8787 / 4096 皆 failed |
| RUNTIME_RESTART | pid 存活 |
| SESSION_AFTER_RESTART | 含同一 session id |
| BRIDGE_RESTART | 200 |
| FINAL_STOP | 兩者 stopped |

JUnit：`tests="1" failures="0" errors="0" skipped="0" time="42.672"`。

工作台畫面：`.toolchain/r09/r09-workbench-live.png`（1080×2400，暖白底、苔綠按鈕、`今天要完成什麼？`、四張快速開始卡片、底部輸入區與 `OpenCode Runtime · 自動路由`）。

## 6. 量測

| 項目 | 數值 |
|---|---|
| APK | 193,200,071 B；native 146,193,529 / rootfs asset 45,918,410 / dex 1,064,054 |
| App PSS / RSS | 98,611 KB / 234,060 KB |
| App threads | 54 |
| OpenCode RSS | 239,828 KB |
| Bridge RSS | 6,656 KB |
| PRoot RSS | 3,456 KB |
| Cold prepare | 89,613 ms（emulator，軟體 GPU） |
| Warm prepare | 2,786 ms |
| 停止後殘留 | 0 process、2 port refused |

APK 不是本輪優化目標：`libopencode2_bin.so` 佔 264.9 MB 未壓縮，是 Runtime 本體，不可裁。

## 7. 沒做到的事（如實記錄）

- **Journal turn-level**：`NOT_RUN`。需要真實模型推論，本輪未授權；只驗了 session metadata 與重啟後讀回。
- **LIVE provider**：`NOT_RUN`。沒有任何 provider 呼叫，`cost 0` 是 session metadata 的預設值，不是計費證據。
- **真機**：`DEVICE_BLOCKED`。
- **16 KB page 執行**：`NOT_RUN`。靜態 LOAD alignment 全部 ≥16 KB，但 emulator 是 4 KB page，沒有 16 KB 裝置可實跑。
- **Connected 模式遠端密碼對話框**：已實作，僅 Go 單元測試覆蓋，未做 emulator 動態回歸（無可用私人 HTTPS 端點）。
- **fd 計數**：`NOT_MEASURED`（app-private `/proc` 對 shell 不可讀）。

## 8. 未修的風險

1. **第三方發布者信任未建立**：Androc / PRoot / OpenCode 二進位的再散布授權與 publisher identity 仍待 Owner 裁決，這是正式分發的阻斷項，不是工程項。
2. **emulator 不穩定**：本輪遇到 system_server 反覆 `FATAL EXCEPTION`、`Can't find service: activity/input/meminfo`，需重啟 emulator 才能繼續。這會讓「一次跑完」的驗收在 CI 上不可靠。
3. **冷啟動 90 秒**：rootfs 解包在 emulator 上約 90 秒，其中大量時間花在 `TAR_LINK_FALLBACK`（Android app-private 檔案系統不允許 hardlink，退化為複製 bytes）。真機上可能更快，但未測。

## 9. 建置與驗證指令

```bash
export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
export PATH=/Users/huang/Desktop/OpenPocket/.toolchain/go/bin:$PATH
export GOCACHE=/Users/huang/Desktop/OpenPocket/.toolchain/go/gocache
cd ~/Desktop/OpenPocket-DeepSeek
go test -count=1 ./... && go test -race -count=1 ./... && go vet ./... && node --check web/app.js
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid=" -o .toolchain/r09-bridge/libopenpocket_bridge.so .
cd mobile/android && ./gradlew :app:assembleDebug :app:lintDebug :app:connectedDebugAndroidTest
```
