# Gate B1 — Android Connected APK 驗證回執

日期：2026-11-30 · 狀態：**REVIEW_PENDING**（等待 Owner 驗收，不進入 B2／iOS）

## 0. 基線與裁決

- EXPECTED_HEAD `d02093587ba37f751fd6579414a2c23cefa7fde5`；Reviewer `CONDITIONAL_APPROVAL_TO_B1`。
- Gate A 正式發行仍 **BLOCKED**；本輪不重做 A1–A4，不開新 closure gate，不重新選擇技術棧。
- 保留 Java 原生 Activity + WebView、Material Design 1.0、暖白／苔綠、深淺主題、Go stdlib、Journal v2、OpenCode v2.4.2。

## 1. P0 Runtime 定向修正

| Reviewer 反例 | 收官 | 證據 |
|---|---|---|
| approve 後 Runtime pending 已空，Bridge 仍回 awaiting_permission、pending=false，需手動再查 | `/pocket/messages` 先查 pending permission：有 pending 才維持 awaiting；無 pending 時直接以既有 reconciliation 更新為 running/terminal | `TestB1ApprovedPermissionResolvesToRunning` |
| permission list/reply 只核對 Journal，未核對 Runtime 實際 session location | 兩端點在 ownership gate 後呼叫 `verifySessionLocation`；unknown session 404、location 不符 502 | `TestB1PermissionEndpointsVerifyRuntimeLocation` |
| refreshSession 未持鎖寫入 | 新增 `refreshSessionLocked`，resume/reply 的 session 同步皆在 `st.mu` 內 | `TestB1ConcurrentMessagesAndReplyNoRace`（`-race` PASS） |
| UI 核准／拒絕後中斷 polling | `replyPermission` 使用 reply 回傳狀態＋`resumeTask`，仍 running 時恢復既有 `poll()` 單一迴圈，不硬寫 running | `web/app.js`、Chromium DOM smoke PASS |

`docs/evidence/r5-b1-red.txt` → `r5-b1-green.txt`。真實 permission 仍 **BLOCKED**；未降低全域權限、未默認核准、未以 fixture 冒充真實結果。

```mermaid
flowchart TD
  UI[WebView / web/app.js] -->|permission reply| BRIDGE[Go Bridge]
  BRIDGE --> OWN[Journal Session + workspace]
  OWN --> LOC[Runtime session.get location]
  LOC --> API[v2.4.2 once / reject]
  API --> REC[reconcile -> running / terminal]
  REC --> UI
  REC --> LOCK[refreshSessionLocked: 單一狀態來源]
```

## 2. Android 工具鏈與建置

Inventory 結果：`/usr/bin/java` 為 stub；`gradle` 不存在；`sdkmanager` 22.0 存在於 Homebrew cmdline-tools；`adb` 原本不存在；無已連接設備。專案內建立：

- JDK：`/opt/homebrew/opt/openjdk@17`（OpenJDK 17.0.20.1），未改全域 default。
- Gradle 8.9 官方 bin distribution，SHA256 `d725d707bfabd4dfdc958c624003b3c80accc03f7037b5122c4b1d0ef15cecab`，與官方 published checksum 一致；正式 wrapper（含 jar、properties、`distributionSha256Sum`）已加入 `mobile/android/`。
- Android SDK：`.toolchain/android-sdk`，sdkmanager 安裝 `platforms;android-35`、`build-tools;35.0.0`、`platform-tools 37.0.3`、`emulator 37.3.10`、`system-images;android-35;google_apis;arm64-v8a`。
- 保留 AGP 8.7.3、compileSdk 35、targetSdk 35、minSdk 26。

實際命令：

```
./gradlew :app:assembleDebug   -> BUILD SUCCESSFUL (32 tasks)
./gradlew :app:lintDebug       -> BUILD SUCCESSFUL, 0 errors / 4 warnings
apksigner verify --verbose --print-certs -> Verifies, v2 true, 1 signer
aapt dump badging             -> app.openpocket.client 1.0(1), minSdk 26, targetSdk 35, INTERNET only
```

Lint warnings：`SetJavaScriptEnabled`、`DataExtractionRules`、`MissingApplicationIcon`、`SetTextI18n`；皆非錯誤。無新增廣域儲存權限、無 unrestricted JS bridge。

## 3. Connected Client 與 APK

- Java 原生 `MainActivity` + WebView；HTTPS only、Basic Auth 提示、同 origin 導航限制、`MIXED_CONTENT_NEVER_ALLOW`、`allowFileAccess=false`、`allowContentAccess=false`；密碼不寫入明文設定或日誌。
- SDK debug keystore 置於專案 `.toolchain`（非全域），僅 debug APK；Manifest `usesCleartextTraffic=false`、`allowBackup=false`、`android:exported=true`，僅 `INTERNET` 權限。
- APK：`app.openpocket.client`、`versionCode 1`、`versionName 0.1`、minSdk 26、targetSdk 35；SHA256 `903c883bb72efc97a1205d605d1f39f003c73e1ce8b7021826510cf32d586b3a`，10,657 bytes；v2 簽署 certificate SHA-256 `7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92`。

```mermaid
flowchart LR
  subgraph Native[Android native]
    A[MainActivity] --> W[WebView same-origin HTTPS]
    A --> F[SAF file chooser callback]
  end
  subgraph Host[Bridge host]
    B[Go Bridge private HTTPS + Basic Auth] --> R[(OpenCode v2.4.2)]
  end
  W -->|TLS verified| B
  B -->|tasks + messages| W
  F -->|file text quote only| W
```

## 4. Emulator 實際驗收

`docs/evidence/b1-emulator.txt` 與 `docs/evidence/screenshots/`：

- AVD `b1_avd`，Android 15 (SDK 35)、arm64-v8a、userdebug、WebView 124.0.6367.219；cold boot 17 s；`emulator-5554`。
- `adb install -r` → Success；`am start -W` → Status ok、COLD、TotalTime 4545 ms、WaitTime 4615 ms。
- UI dump 確認連線頁三個文字；invalid URL `http://example.com` 顯示「請輸入 HTTPS 服務位址」（截圖）。
- WebView 載入 `https://10.0.2.2:8443` 且 host 無服務時顯示 `net::ERR_CONNECTION_REFUSED`，WebViews=1；**未使用 SSL bypass**。
- HOME→前景恢復後 top activity 仍為 `app.openpocket.client/.MainActivity`；橫屏截圖已保存；logcat 無 `FATAL EXCEPTION`、無 ANR。
- `dumpsys meminfo`：TOTAL PSS 33,484 KB、RSS 151,888 KB、Views 8、WebViews 1。

未驗證／BLOCKED：真實私人 HTTPS handshake + Basic Auth（emulator 無法安裝受信任 CA：bootloader locked 使 system remount 失敗、`android.credentials.INSTALL` 無法解析；不採用 SSL bypass）；SAF 多檔選取／保存／分享完整流程（程式碼路徑存在，未真機操作）；實體設備（無 Owner 授權）；真實 permission approve/deny（沿用既有 BLOCKED 證據）。

```mermaid
gantt
  dateFormat YYYY-MM-DD
  title Gate B1 里程碑
  section 完成
  Permission/Session 定向修復 :done, 2026-11-30, 1d
  Toolchain + wrapper + SDK :done, 2026-11-30, 1d
  assembleDebug + lintDebug :done, 2026-11-30, 1d
  APK signing verification :done, 2026-11-30, 1d
  Emulator boot + install + UI :done, 2026-11-30, 1d
  Gate B1 ZIP :done, 2026-11-30, 1d
  section 待裁決
  B1 REVIEW_PENDING :milestone, 2026-12-01, 1d
  B2 standalone :2026-12-02, 5d
```

## 5. Fresh verify

`docs/evidence/r5-b1-fresh-verify.txt`：go test **79 top-level + 22 subtest，0 FAIL**；`-race` 0；`-cover` **73.5%**；`go vet` 0；`node --check web/app.js` 0；`go build -trimpath` 0。`tests/browser_a3.py` PASS；Chromium DOM smoke PASS（不可當作 Android Native 驗收）。

## 6. 完整目錄樹

```
OpenPocket/
  .github/workflows/verify.yml
  .gitignore
  AGENTS.md
  PROMPT.md
  README.md
  TODO.md
  a2_1_test.go
  a2_contract_test.go
  a3_closure_test.go
  a3_contract_test.go
  a3_extra_test.go
  a3_final_test.go
  a3_idempotency_test.go
  a3_matrix_test.go
  a3_permission_test.go
  a3_server_test.go
  a4_test.go
  b1_test.go
  closure_test.go
  docs/ARCHITECTURE.md
  docs/CHANGELOG.md
  docs/DESIGN.md
  docs/RESEARCH.md
  docs/REVIEW.md
  docs/TREE.txt
  docs/evidence/GATE-A1.md
  docs/evidence/GATE-A2.1.md
  docs/evidence/GATE-A2.md
  docs/evidence/GATE-A3-CLOSURE.md
  docs/evidence/GATE-A3-FINAL.md
  docs/evidence/GATE-A3.md
  docs/evidence/GATE-A4.md
  docs/evidence/GATE-B1.md
  docs/evidence/VERIFY.txt
  docs/evidence/b1-emulator.txt
  docs/evidence/b1-invalid-url.xml
  docs/evidence/b1-ui.xml
  docs/evidence/b1-webview.xml
  docs/evidence/r1-bench.txt
  docs/evidence/r1-cpu.txt
  docs/evidence/r2-a1-models.txt
  docs/evidence/r2-a1-official-docs.md
  docs/evidence/r2-a1-stats.json
  docs/evidence/r2-a1-synthetic.txt
  docs/evidence/r2-a2-bridge-e2e.txt
  docs/evidence/r2-a2-contract/interrupt-busy.json
  docs/evidence/r2-a2-contract/interrupt-idle.json
  docs/evidence/r2-a2-contract/messages-completed.json
  docs/evidence/r2-a2-contract/messages-interrupted.json
  docs/evidence/r2-a2-contract/messages-second-model.json
  docs/evidence/r2-a2-contract/model-switch-error.json
  docs/evidence/r2-a2-contract/model-switch.json
  docs/evidence/r2-a2-contract/prompt-admission.json
  docs/evidence/r2-a2-contract/session-completed.json
  docs/evidence/r2-a2-contract/session-create.json
  docs/evidence/r2-a2-contract/session-get.json
  docs/evidence/r2-a2-fresh-verify.txt
  docs/evidence/r2-a2-green.txt
  docs/evidence/r2-a2-model-list-sanitized.json
  docs/evidence/r2-a2-perf.txt
  docs/evidence/r2-a2-project-list-sanitized.json
  docs/evidence/r2-a2-provider-list-sanitized.json
  docs/evidence/r2-a2-red.txt
  docs/evidence/r2-a2-session-list-sanitized.json
  docs/evidence/r2-a2.1-fresh-verify.txt
  docs/evidence/r2-a2.1-green.txt
  docs/evidence/r2-a2.1-red.txt
  docs/evidence/r2-a2.1-synthetic.txt
  docs/evidence/r2-bench.txt
  docs/evidence/r2-cpu.txt
  docs/evidence/r2-local-cover-20261129.txt
  docs/evidence/r2-local-race-20261129.txt
  docs/evidence/r2-local-verify-20261129.txt
  docs/evidence/r3-a3-closure-fresh-verify.txt
  docs/evidence/r3-a3-closure-green.txt
  docs/evidence/r3-a3-closure-metrics.txt
  docs/evidence/r3-a3-closure-permission.txt
  docs/evidence/r3-a3-closure-red.txt
  docs/evidence/r3-a3-closure-synthetic.txt
  docs/evidence/r3-a3-final-fresh-verify.txt
  docs/evidence/r3-a3-final-green.txt
  docs/evidence/r3-a3-final-red.txt
  docs/evidence/r3-a3-fresh-verify.txt
  docs/evidence/r3-a3-green.txt
  docs/evidence/r3-a3-permission-probe.txt
  docs/evidence/r3-a3-red.txt
  docs/evidence/r3-a3-synthetic.txt
  docs/evidence/r4-a4-fresh-verify.txt
  docs/evidence/r4-a4-green.txt
  docs/evidence/r4-a4-live.txt
  docs/evidence/r4-a4-red.txt
  docs/evidence/r5-b1-fresh-verify.txt
  docs/evidence/r5-b1-green.txt
  docs/evidence/r5-b1-red.txt
  docs/evidence/red.txt
  docs/evidence/screenshots/b1-connect-screen.png
  docs/evidence/screenshots/b1-invalid-url.png
  docs/evidence/screenshots/b1-landscape.png
  docs/evidence/screenshots/b1-webview-network-error.png
  go.mod
  journal.go
  journal_test.go
  main.go
  main_test.go
  mobile/README.md
  mobile/android/.gradle/8.9/checksums/checksums.lock
  mobile/android/.gradle/8.9/checksums/md5-checksums.bin
  mobile/android/.gradle/8.9/checksums/sha1-checksums.bin
  mobile/android/.gradle/8.9/dependencies-accessors/gc.properties
  mobile/android/.gradle/8.9/executionHistory/executionHistory.bin
  mobile/android/.gradle/8.9/executionHistory/executionHistory.lock
  mobile/android/.gradle/8.9/fileChanges/last-build.bin
  mobile/android/.gradle/8.9/fileHashes/fileHashes.bin
  mobile/android/.gradle/8.9/fileHashes/fileHashes.lock
  mobile/android/.gradle/8.9/fileHashes/resourceHashesCache.bin
  mobile/android/.gradle/8.9/gc.properties
  mobile/android/.gradle/buildOutputCleanup/buildOutputCleanup.lock
  mobile/android/.gradle/buildOutputCleanup/cache.properties
  mobile/android/.gradle/buildOutputCleanup/outputFiles.bin
  mobile/android/.gradle/file-system.probe
  mobile/android/.gradle/vcs-1/gc.properties
  mobile/android/app/build.gradle
  mobile/android/app/build/intermediates/android_test_lint_model/debug/generateDebugAndroidTestLintModel/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/android_test_lint_model/debug/generateDebugAndroidTestLintModel/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/android_test_lint_model/debug/generateDebugAndroidTestLintModel/debug.xml
  mobile/android/app/build/intermediates/android_test_lint_model/debug/generateDebugAndroidTestLintModel/module.xml
  mobile/android/app/build/intermediates/android_test_lint_partial_results/debug/lintAnalyzeDebugAndroidTest/out/lint-partial.xml
  mobile/android/app/build/intermediates/annotation_processor_list/debug/javaPreCompileDebug/annotationProcessors.json
  mobile/android/app/build/intermediates/apk_ide_redirect_file/debug/createDebugApkListingFileRedirect/redirect.txt
  mobile/android/app/build/intermediates/app_metadata/debug/writeDebugAppMetadata/app-metadata.properties
  mobile/android/app/build/intermediates/compatible_screen_manifest/debug/createDebugCompatibleScreenManifests/output-metadata.json
  mobile/android/app/build/intermediates/compile_and_runtime_not_namespaced_r_class_jar/debug/processDebugResources/R.jar
  mobile/android/app/build/intermediates/compile_app_classes_jar/debug/bundleDebugClassesToCompileJar/classes.jar
  mobile/android/app/build/intermediates/default_proguard_files/global/proguard-android-optimize.txt-8.7.3
  mobile/android/app/build/intermediates/default_proguard_files/global/proguard-android.txt-8.7.3
  mobile/android/app/build/intermediates/default_proguard_files/global/proguard-defaults.txt-8.7.3
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/dirs_bucket_0/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/dirs_bucket_1/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/dirs_bucket_2/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/dirs_bucket_3/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/jar_d55b872373f436b28c1a4ccbdb1718ee9842e56c702759f80dbff6a82d9c2161_bucket_0/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/jar_d55b872373f436b28c1a4ccbdb1718ee9842e56c702759f80dbff6a82d9c2161_bucket_1/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/jar_d55b872373f436b28c1a4ccbdb1718ee9842e56c702759f80dbff6a82d9c2161_bucket_2/graph.bin
  mobile/android/app/build/intermediates/desugar_graph/debug/dexBuilderDebug/out/currentProject/jar_d55b872373f436b28c1a4ccbdb1718ee9842e56c702759f80dbff6a82d9c2161_bucket_3/graph.bin
  mobile/android/app/build/intermediates/dex/debug/mergeProjectDexDebug/0/classes.dex
  mobile/android/app/build/intermediates/dex/debug/mergeProjectDexDebug/14/classes.dex
  mobile/android/app/build/intermediates/dex_archive_input_jar_hashes/debug/dexBuilderDebug/out
  mobile/android/app/build/intermediates/dex_number_of_buckets_file/debug/dexBuilderDebug/out
  mobile/android/app/build/intermediates/incremental/debug-mergeJavaRes/merge-state
  mobile/android/app/build/intermediates/incremental/debug/mergeDebugResources/compile-file-map.properties
  mobile/android/app/build/intermediates/incremental/debug/mergeDebugResources/merger.xml
  mobile/android/app/build/intermediates/incremental/debug/packageDebugResources/compile-file-map.properties
  mobile/android/app/build/intermediates/incremental/debug/packageDebugResources/merger.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebug/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebug/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebug/debug.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebug/module.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugAndroidTest/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugAndroidTest/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugAndroidTest/debug.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugAndroidTest/module.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugUnitTest/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugUnitTest/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugUnitTest/debug.xml
  mobile/android/app/build/intermediates/incremental/lintAnalyzeDebugUnitTest/module.xml
  mobile/android/app/build/intermediates/incremental/mergeDebugAssets/merger.xml
  mobile/android/app/build/intermediates/incremental/mergeDebugJniLibFolders/merger.xml
  mobile/android/app/build/intermediates/incremental/mergeDebugShaders/merger.xml
  mobile/android/app/build/intermediates/incremental/packageDebug/tmp/debug/dex-renamer-state.txt
  mobile/android/app/build/intermediates/incremental/packageDebug/tmp/debug/zip-cache/androidResources
  mobile/android/app/build/intermediates/incremental/packageDebug/tmp/debug/zip-cache/javaResources0
  mobile/android/app/build/intermediates/javac/debug/compileDebugJavaWithJavac/classes/app/openpocket/client/MainActivity$1.class
  mobile/android/app/build/intermediates/javac/debug/compileDebugJavaWithJavac/classes/app/openpocket/client/MainActivity$2.class
  mobile/android/app/build/intermediates/javac/debug/compileDebugJavaWithJavac/classes/app/openpocket/client/MainActivity.class
  mobile/android/app/build/intermediates/linked_resources_binary_format/debug/processDebugResources/linked-resources-binary-format-debug.ap_
  mobile/android/app/build/intermediates/linked_resources_binary_format/debug/processDebugResources/output-metadata.json
  mobile/android/app/build/intermediates/lint-cache/lintAnalyzeDebug/api-versions-49-35.bin
  mobile/android/app/build/intermediates/lint-cache/lintAnalyzeDebug/lint-cache-version.txt
  mobile/android/app/build/intermediates/lint-cache/lintAnalyzeDebugAndroidTest/lint-cache-version.txt
  mobile/android/app/build/intermediates/lint-cache/lintAnalyzeDebugUnitTest/lint-cache-version.txt
  mobile/android/app/build/intermediates/lint-cache/lintReportDebug/lint-cache-version.txt
  mobile/android/app/build/intermediates/lint_intermediate_text_report/debug/lintReportDebug/lint-results-debug.txt
  mobile/android/app/build/intermediates/lint_partial_results/debug/lintAnalyzeDebug/out/lint-definite.xml
  mobile/android/app/build/intermediates/lint_partial_results/debug/lintAnalyzeDebug/out/lint-partial.xml
  mobile/android/app/build/intermediates/lint_partial_results/debug/lintAnalyzeDebug/out/lint-resources.xml
  mobile/android/app/build/intermediates/lint_report_lint_model/debug/generateDebugLintReportModel/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/lint_report_lint_model/debug/generateDebugLintReportModel/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/lint_report_lint_model/debug/generateDebugLintReportModel/debug.xml
  mobile/android/app/build/intermediates/lint_report_lint_model/debug/generateDebugLintReportModel/module.xml
  mobile/android/app/build/intermediates/lint_return_value/debug/lintReportDebug/return-value-debug.txt
  mobile/android/app/build/intermediates/local_only_symbol_list/debug/parseDebugLocalResources/R-def.txt
  mobile/android/app/build/intermediates/manifest_merge_blame_file/debug/processDebugMainManifest/manifest-merger-blame-debug-report.txt
  mobile/android/app/build/intermediates/merged_java_res/debug/mergeDebugJavaResource/base.jar
  mobile/android/app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml
  mobile/android/app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml
  mobile/android/app/build/intermediates/merged_manifests/debug/processDebugManifest/output-metadata.json
  mobile/android/app/build/intermediates/navigation_json/debug/extractDeepLinksDebug/navigation.json
  mobile/android/app/build/intermediates/nested_resources_validation_report/debug/generateDebugResources/nestedResourcesValidationReport.txt
  mobile/android/app/build/intermediates/packaged_manifests/debug/processDebugManifestForPackage/AndroidManifest.xml
  mobile/android/app/build/intermediates/packaged_manifests/debug/processDebugManifestForPackage/output-metadata.json
  mobile/android/app/build/intermediates/project_dex_archive/debug/dexBuilderDebug/out/4794bb351f7a126a3507575e8d317edc9c4a29e40743d8eebd690badb1360986_0.jar
  mobile/android/app/build/intermediates/project_dex_archive/debug/dexBuilderDebug/out/app/openpocket/client/MainActivity$1.dex
  mobile/android/app/build/intermediates/project_dex_archive/debug/dexBuilderDebug/out/app/openpocket/client/MainActivity$2.dex
  mobile/android/app/build/intermediates/project_dex_archive/debug/dexBuilderDebug/out/app/openpocket/client/MainActivity.dex
  mobile/android/app/build/intermediates/runtime_symbol_list/debug/processDebugResources/R.txt
  mobile/android/app/build/intermediates/signing_config_versions/debug/writeDebugSigningConfigVersions/signing-config-versions.json
  mobile/android/app/build/intermediates/source_set_path_map/debug/mapDebugSourceSetPaths/file-map.txt
  mobile/android/app/build/intermediates/stable_resource_ids_file/debug/processDebugResources/stableIds.txt
  mobile/android/app/build/intermediates/unit_test_lint_model/debug/generateDebugUnitTestLintModel/debug-artifact-dependencies.xml
  mobile/android/app/build/intermediates/unit_test_lint_model/debug/generateDebugUnitTestLintModel/debug-artifact-libraries.xml
  mobile/android/app/build/intermediates/unit_test_lint_model/debug/generateDebugUnitTestLintModel/debug.xml
  mobile/android/app/build/intermediates/unit_test_lint_model/debug/generateDebugUnitTestLintModel/module.xml
  mobile/android/app/build/intermediates/unit_test_lint_partial_results/debug/lintAnalyzeDebugUnitTest/out/lint-partial.xml
  mobile/android/app/build/outputs/apk/debug/app-debug.apk
  mobile/android/app/build/outputs/apk/debug/output-metadata.json
  mobile/android/app/build/outputs/logs/manifest-merger-debug-report.txt
  mobile/android/app/build/reports/lint-results-debug.html
  mobile/android/app/build/reports/lint-results-debug.txt
  mobile/android/app/build/reports/lint-results-debug.xml
  mobile/android/app/build/tmp/compileDebugJavaWithJavac/previous-compilation-data.bin
  mobile/android/app/src/main/AndroidManifest.xml
  mobile/android/app/src/main/java/app/openpocket/client/MainActivity.java
  mobile/android/build.gradle
  mobile/android/gradle/wrapper/gradle-wrapper.jar
  mobile/android/gradle/wrapper/gradle-wrapper.properties
  mobile/android/gradlew
  mobile/android/gradlew.bat
  mobile/android/local.properties
  mobile/android/settings.gradle
  mobile/ios/OpenPocketApp.swift
  mobile/ios/build.sh
  mobile/ios/project.yml
  policy.go
  policy_test.go
  recovery.go
  recovery_test.go
  router.go
  runtime.go
  scripts/build.sh
  scripts/verify.sh
  server.go
  skills/brief/SKILL.md
  skills/document/SKILL.md
  tests/browser_a3.py
  tests/browser_smoke.py
  tests/journal_longcycle.py
  web/app.js
  web/index.html
  web/style.css
  .git/  (initialized history and objects; not source manifest)
  .toolchain/  (repo-local toolchain, SDK, keystore and API evidence; gitignored)
  .gate-a1/  (isolated runtime workspace and durable journal; gitignored)
  dist/  (build artifacts and external RELEASE; gitignored)
```

## 7. 限制

Permission 正式發行仍受 BLOCKED 限制；真實工具操作與人工核准未取得完整驗收前不得視為已發行功能。B1 僅完成連線客戶端與 emulator 可驗證部分；B2 Standalone、iOS、文件解析、語音、OCR、BYOK 皆非本輪範圍。停止於 **REVIEW_PENDING**。
