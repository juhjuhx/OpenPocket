# R5-12 Device acceptance (r33.4, emulator-5554, Android 15/SDK 35/arm64-v8a)

Tested APK: OpenPocket-Lite-R33.4-ARM64-OwnerCandidate.apk
SHA256 54596c8091c19bd4fd96e76bc14c1b6cbef8cbe1c5453fa49c357db4d91d0334 (versionCode 6, versionName r33.4-owner-candidate)

## Clean install
- adb uninstall of prior build → adb install: Success; device base.apk SHA == build APK SHA.
- Launch → 開始本機工作台 → rootfs extract (7409 entries) → OpenCode 2.4.2 on 127.0.0.1:4096 → Bridge on 127.0.0.1:8787 → WebView workbench loaded (YOUR WORKSPACE / 快速開始 4 entries / tabs 工作/任務/檔案/工具/設定).

## Bridge auth matrix (loopback, via adb forward)
- No auth → HTTP 401 {"error":"local authentication required"}
- Wrong secret → HTTP 401
- Correct secret (WebView session) → HTTP 200 workbench
- Request without Host header → HTTP 403 (loopback origin gate)

## Provider lifecycle (synthetic credentials only, via WebView UI)
1. 設定 → Provider 授權: fresh install shows 尚無上游 Provider (correct).
2. Create: name=testprov, endpoint=https://example.test/v1 (https enforced; http → 400), model=test-model, credential=sk-synthetic-test-only → provider listed.
3. 查詢模型 → REAL catalog returned by on-device OpenCode 2.4.2 (RG-333-01 closed):
   big-pickle, deepseek-v4.1-flash-free, tidepool-alpha-free, hy4-flash-free, iceman-free, flint-40b-free, nemotron-3.5-super-vl-free, beam-free, mimo-v2.6-flash-free, nemotron-3.5-lightning-free
4. 撤銷 → confirm dialog → provider cleared (settings back to 尚無上游 Provider).
5. Restart persistence: second provider created → app force-stop → relaunch → restart runtime → provider still listed → revoked cleanly.

## Upgrade path (v5 → v6)
- Same-signer `adb install -r` preserves app data and bridge secret; first boot after upgrade does not require re-extraction of rootfs (marker retained).
- r33.4 change: bearer credential is memory-only; Owner re-enters the upstream provider credential once after upgrade (documented in INSTALL-ANDROID-zh-TW.md).

## Notes
- No real model Turn was executed (PROVIDER_BLOCKED external gate).
- No physical device touched (DEVICE_BLOCKED external gate).
