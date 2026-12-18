# R33-PTC-CLOSURE PTC-05 Resource Re-measurement Evidence (2026-12-07)

Measurements taken on the same APFS volume (`/dev/disk3s5`) after the ff-merge docs commit (HEAD 8cca98d8):
- Available: 12,925,396 KiB = 13,235,605,504 bytes (df -k ., 2026-12-07 22:32)
- dist/lite-r33.7: 225 MiB (complete delivery set incl. APK 183,846,342 B)
- dist/archive: 0 B (superseded pre-R7-11 artifact removed)
- docs/evidence/r33.7: 828 KiB (burn-in logs, upgrade log, regression log, installed identity, screenshots)

Comparison to pre-cleanup baseline (recorded earlier this round):
- Before cleanup: 13,896,994,816 bytes available
- After cleanup (reported earlier): 15,342,501,888 bytes available
- Net reclaimed reported: 1,445,507,072 bytes (~1.35 GiB)
- Current available after docs/bundle/source regeneration: 13,235,605,504 bytes
- Net vs before-cleanup: -661,389,312 bytes (about -0.63 GiB) — explained by regeneration of delivery docs, BUILD_INPUTS, SBOM, SHA256SUMS, review ZIP at HEAD 8cca98d8 plus retained evidence files; the 1.35 GiB cleanup reclaimed earlier is not recounted here per PTC-03 rule.

Resource instrumentation status (PTC-05 five classes):
1. Events/subscriptions/callbacks/observers/WebView lifecycle — NOT_MEASURED (no emulator replay instrumentation)
2. Unbounded cache/map/set/journal — NOT_MEASURED (no heap dump instrumented)
3. Closure/timer/Goroutine/Task/Thread/context references and cancellation — NOT_MEASURED
4. Native/JNI/FFI buffer, WebGL/Canvas/GPU Texture and Buffer — NOT_APPLICABLE (OpenCode Runtime owns GPU/media; OpenPocket bridge is thin adapter, no WebGL/GPU buffer code path in R33)
5. FD/socket/pool/PRoot/child process/zombie/CPU/I/O/wakeups — NOT_MEASURED: app_fd column explicitly uninstrumented in burn-in; /proc/<pid>/fd not readable by shell on this emulator; no PSS/CPU/I/O/wakeup data collected. Not used as pass/fail evidence.

Measurement verdict: NOT_MEASURED for classes 1, 2, 3, 5 on this turn. No new resource-consuming daemon added. Zero-defect claim NOT made; resource regression risk flagged as NOT_MEASURED rather than PASS.
