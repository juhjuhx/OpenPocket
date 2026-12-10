# D02 Android WebView evidence (2026-12-10, emulator b1_avd API 35)

Installed v14 release build (versionCode 14, non-debuggable) on headless emulator.

## Verified REAL
- Tap 開始本機工作台 -> runtime process started (OpenPocketRuntime started pid=3507, later 4396) and bridge started (pid=3536/4435).
- Listening on 127.0.0.1:4096 (opencode serve) and 127.0.0.1:8787 (Go bridge); from inside device, /pocket/status returns 401 Basic realm="OpenPocket local" -> auth enforced.
- WebView renders workbench UI (screenshots): "OpenCode Runtime · 自動路由 · 可提交" status; PRoot SELinux exec granted for bun runtime files (logcat avc granted).
- Unique nonce typed into composer (webview-after-send.png shows nonce-1796907587-android).

## Not established (bounded limitation)
- Assistant reply to the sent turn did not render. Send tap produced no visible turn; repeated attempts caused one ANR (app relaunched). Root cause not yet isolated: could be runtime model router having no live model, or WebView JS submit path. Next session: instrument bridge /pocket/send authed from device, inspect journal, then retry. Per FINAL_DELTA: Android turn remains unproven; desktop pinned-2.4.2 fixture turn IS proven. No mock substitution recorded.
- Fixture provider config is NOT packaged in release (by design); Android router runs live-model eligibility, so deterministic nonce reply requires the same test-only config injection on device — not yet done.

## Artifacts
- webview-after-start.png, webview-after-send.png, webview-after-reply.png, webview-after-send2.png, webview-after-submit3.png, webview-after-send4.png, status-pill.png, webview-final-turn.png, webview-final-turn2.png
