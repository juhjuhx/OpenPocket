# OpenPocket Lite — Mobile platforms

[Product README](../README.md) · [Runtime lock](../docs/security/RUNTIME_LOCK.json) · [Latest R33 review](../docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md)

## Current R33.9 candidate
Builder reports ARM64 v12, same private signer; source reviewed at `01964f6`. Actual R33.9 APK and raw logs not independently obtained. UI settings/submit, real fixture turn, offline diagnostics, SAF and resource/upgrade gates remain open. [Review](../docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md). Keep local SDK config untracked; use actual SDK location.

## Historical R33.8 candidate
[Independent review](../docs/review/r33/R33_8_INDEPENDENT_REVIEW.md). ARM64 v11 same private signer. Workspace API path fix, health fields, diagnostic ZIP endpoint and SAF wiring present. Full real OpenCode turn, physical export, insets and resource checks pending. R33.7 below is historical rollback evidence.

## Android standalone
- Source: [android/](android/), Java WebView and managed local runtime.
- Package app.openpocket.client, arm64-v8a, minSdk 26, targetSdk 35.
- Pinned OpenCode 2.4.2, PRoot/Alpine rootfs, same-device Go bridge. Loopback ports 4096 and 8787.
- Bridge UI is embedded in the Go executable. Rebuilding the Java/Gradle package alone does not rebuild this UI or the bridge handlers.

### Build workflow
Use JDK 17, SDK 35, the checked-in Gradle wrapper, verified pinned runtime inputs and the existing authorized owner-test signing identity. Inspect [app/build.gradle](android/app/build.gradle), the actual sourceSets paths and [runtime lock](../docs/security/RUNTIME_LOCK.json).

1. Freeze exact build inputs; build a fresh Linux ARM64 Go bridge from the current source and embedded web assets.
2. Stage the verified bridge together with required native/runtime assets at the actual Gradle sourceSets paths. Check each staged hash and runtime provenance.
3. Run the available release assembly task with the approved private test signing configuration. Verify final APK entries, signature, merged manifest, embedded web bytes and bridge identity.
4. Test on an isolated clean emulator, including authenticated runtime/bridge health, UI, settings, restart, upgrade, and resource lifecycle. Model requests require separate authorization.
5. Generate current install instructions and artifact hashes. Retain the actual APK as a standalone owner deliverable.

R33.7 (v10) APK and v2 signature, all 18 runtime assets and exact independent Go binary reproduction verified. Builder emulator upgrade/burn-in evidence received; physical and live inference remain untested. Arbitrary BYOK registration and revoke disabled; use supported native Runtime configuration only after authorized acceptance. Private test signer is not commercial signing identity.

## iOS connected remote
[OpenPocketApp.swift](ios/OpenPocketApp.swift) is the single app source listed in [project.yml](ios/project.yml). The retired C1 Direct Provider source is not part of the current target. The connected client uses a trusted private HTTPS host; no native iOS runtime or built IPA is claimed. Xcode and native testing remain deferred by owner decision.

## PTC closure
[R33.7 final reconciliation](../docs/review/r33/R33_PTC_FINAL_RECONCILIATION.md): unchanged APK frozen for private testing, no new assembly for documentation only. The installed-size and resource measurements are not fully verified.

## Installation and data preservation
Use the exact independently reviewed APK and matching SHA-256. Check prior signer compatibility before attempting an update. An uninstall can remove application data. Confirm backup/export and restore, and measure available space for APK, extracted native assets and expanded rootfs. No root or global security bypass is needed for the intended test path. Do not distribute bundled runtime binaries until obligations are established.
