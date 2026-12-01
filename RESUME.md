# RESUME.md — R08 Runtime Closure（DSH Builder）

> 唯一進度來源為 `TODO.md`；本檔為下一個 Builder 的精確恢復點。每次原子任務完成後更新。

## Current objective
完成 R08 Runtime Closure 全閉環（Rootfs → OpenCode --version → Server Start → Authenticated Health → Same-device Go Bridge → Session → Journal → Stop → Restart → Stop）並產出交付包，停於 **REVIEW_PENDING**。

## State (2026-12-01 11:08 Asia/Taipei)
- **HEAD (worktree)**：`3a1b2c92b8bd95d61f5726e4cf2ae7550faccccb`（R07）+ 未提交 R08 工作樹 → 本輪結束前 commit 到 `builder/deepseek-r08`。
- **Worktree**：`/Users/huang/Desktop/OpenPocket-DeepSeek`（branch `builder/deepseek-r08`，從原 `main` @ `3a1b2c9` 分出）。
- **Original workspace**：`/Users/huang/Desktop/OpenPocket`（`main` @ `3a1b2c9`，未修改，仍有原 Builder 的 unstaged R08 變更；**唯讀**，不再寫入）。
- **Handoff snapshot**：`~/Desktop/OpenPocket-Handoff/R08-DSH-01/`（BASELINE.txt、unstaged.patch、untracked/、bundle、fsck）。
- **Last verified checkpoint**：全部 emulator 可驗 checkpoint PASS（見 `R08_CHECKPOINTS.json` 23 筆：19 PASS / 1 NOTE / 1 NOT_RUN / 1 NOT_VERIFIED / 1 BLOCKED）。
- **APK**：`experiments/android-runtime-host/app/build/outputs/apk/debug/app-debug.apk` SHA256 `82dcd5471496c4d130febe75de920248870a119e264cd0b422ed9b4c14ecb5bf`，193,193,449 B。

## Active task
交付包（§23）：commit → source.zip / bundle / review-delivery.zip / RELEASE.txt / TREE.txt / SHA256SUMS → 最終回報。

## Blockers / pending approval（需人工，不自動處理）
- Journal **turn-level** 持久化：需模型推論，本輪禁止 → `NOT_RUN`。
- UI→Bridge **本機認證**：僅 loopback+Origin。最小 middleware 方案待 Reviewer 裁決 → `NOT_VERIFIED`。
- 正式 Standalone Preview 產品整合：待 Reviewer / Owner。
- 真機：`DEVICE_BLOCKED`。
- iOS C1 Direct Provider ADR：未批准，不啟動。

## Changed files (this DSH round, relative to original Builder's R08 working tree)
- `experiments/android-runtime-host/app/src/main/java/app/openpocket/probe/ProbeRuntime.java`：`http(...)` 新增 `readTimeoutMs` overload（原 4 參簽名委派 12000）。
- `experiments/android-runtime-host/app/src/androidTest/java/app/openpocket/probe/ProbeRuntimeE2ETest.java`：AUTH_MATRIX 斷言收緊（必須 401 + UnauthorizedError，45 s read）；JOURNAL_FILE 改為解析 JSON 並斷言 schemaVersion=2。
- `experiments/android-runtime-host/app/src/androidTest/java/app/openpocket/probe/ProbeAuthReproTest.java`：**新增**診斷用定向測試（keep-alive vs close、逐請求計時）。保留作為 cold-start 邊界證據；非產品測試。
- `docs/evidence/R08_DIAGNOSIS.md`：狀態行更新；§6 拆為原 Builder / DSH 兩表；新增 §7 接手對帳、AUTH timeout 根因、Journal 強化、infra 事件。
- `R08_CHECKPOINTS.json`：**新增**。
- `TODO.md`：新增 R08 區段（7 [x] / 2 [ ]）。
- `RESUME.md`：**新增**（本檔）。
- 未改：任何 `*.go`、`web/`、`RUNTIME_LOCK.json`、`SBOM.json`、共用 API、Journal schema、Permission state machine。

## Next exact action
1. `cd ~/Desktop/OpenPocket-DeepSeek && git add -A experiments docs R08_CHECKPOINTS.json TODO.md RESUME.md && git commit -m "R08: runtime closure verified on emulator (auth 401 explicit, journal v2 asserted, DSH handoff reconciliation)"`
2. 產出 `dist/r08/`：`openpocket-r08-dsh-source.zip`（`git archive`）、`openpocket-r08-dsh.bundle`（`git bundle --all`）、`openpocket-r08-dsh-review-delivery.zip`、`RELEASE.txt`、`TREE.txt`、`SHA256SUMS`；APK 獨立複製為 `openpocket-r08-dsh-runtime-probe-arm64-debug.apk`。
3. 驗 ZIP CRC / `git bundle verify` / `git fsck` / 無憑證。
4. 回報：三張 Mermaid + TREE + 八關卡完成率 + 待拍板項。

## Required evidence for the next checkpoint
- `R08_CHECKPOINTS.json`、`docs/evidence/R08_DIAGNOSIS.md` §6–§7、`.toolchain/r08-dsh/dsh-e2e-final-checkpoints.txt`、`dsh-connected-e2e-final.log`、JUnit XML。

## Environment notes
- `JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home`（`/usr/libexec/java_home` 找不到 Java）。
- `ANDROID_AVD_HOME=$HOME/Desktop/OpenPocket/.toolchain/android-sdk/avd`；emulator：`-avd b1_avd -no-window -no-audio -no-boot-anim -gpu swiftshader_indirect`（managed background job）。
- adb 不在 PATH：`$HOME/Desktop/OpenPocket/.toolchain/android-sdk/platform-tools/adb`。
- `adb logcat -d` 無 `-t` 會卡住；用 `-d -t N` 或 `-d -s TAG`。
- cold boot 後 load avg 可達 40+；等 `<4` 再跑 gradle，否則 `Failed to install-write all apks`。
- Go：`$HOME/Desktop/OpenPocket/.toolchain/go/bin/go`（1.23.2）；`GOCACHE=.toolchain/go/gocache`。
- Bridge cross-build SHA 與 lock 不同僅因 vcs 戳記（§7.4）；不改 lock。
