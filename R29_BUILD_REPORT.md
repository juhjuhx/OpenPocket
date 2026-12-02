# R29_BUILD_REPORT.md — OpenPocket Lite R29 Build Verification

Status: R29 draft. Phase 5 actual build verification per goal. All commands run with explicit toolchain paths; no global cache cleaning; no Xcode/simulator; no physical device.

## Environment

| Item | Value |
|------|-------|
| OS | macOS 15.8.1 (darwin/arm64) |
| Canonical root | /Users/huang/Desktop/OpenPocket |
| Branch | feat/openpocket-lite-r24 |
| HEAD | 4b3410c |
| Go | /Users/huang/Desktop/OpenPocket/.toolchain/go/bin/go (go1.23.2 darwin/arm64) |
| GOCACHE | /Users/huang/Desktop/OpenPocket/.toolchain/go/gocache (preserved) |
| Java | /opt/homebrew/opt/openjdk@17 (openjdk 17.0.20.1) |
| Gradle | /Users/huang/Desktop/OpenPocket/.toolchain/gradle-8.9/bin/gradle |
| Swift | swiftc 6.1.2 (CLI only; no Xcode, no simulator) |
| Node | node (for web/app.js syntax check) |
| Disk available | ~30Gi (local volume disk3s5, 86% used) |

## Go bridge (desktop + Android shared)

| Command | cwd | Exit | Test count | Artifact | SHA256 |
|---------|-----|------|------------|----------|--------|
| go test -count=1 ./... | /Users/huang/Desktop/OpenPocket | 0 | ok openpocket 3.268s | — | — |
| go vet ./... | /Users/huang/Desktop/OpenPocket | 0 | — | — | — |
| go build -trimpath -o /tmp/r29-openpocket . | /Users/huang/Desktop/OpenPocket | 0 | — | /tmp/r29-openpocket (9,370,962 B) | not recorded (temp) |
| node --check web/app.js | /Users/huang/Desktop/OpenPocket | 0 | — | — | — |

## Swift headless product CLI (no Xcode/simulator)

| Command | cwd | Exit | Result | Artifact |
|---------|-----|------|--------|----------|
| sh tests/run-headless.sh | mobile/ios | 0 | passed=103 failed=0 | (temp build) |
| sh scripts/build-cli.sh | mobile/ios | 0 | built | dist/r21/bin/openpocket-cli (Mach-O 64-bit arm64) |
| openpocket-cli --help | repo root | 0 | usage printed | — |
| openpocket-cli status | repo root | 0 | profile shown (unconfigured-safe) | — |

## Android

| Item | Status | Notes |
|------|--------|-------|
| Gradle assemble | NOT_RUN in R29 | Frozen R09 APK `1ceec623…59e5` preserved; no code change in R29 |
| Emulator | emulator-5554 available (Android 15 SDK35 arm64-v8a) | Not used for new build in R29 |
| APK install | NOT_RUN | No new APK built |

## iOS

| Item | Status | Notes |
|------|--------|-------|
| swiftc headless | passed=103 failed=0 | Core logic verified |
| Xcode/Simulator build | IOS_BUILD_DEFERRED_BY_OWNER | INSTALL_XCODE=FALSE per goal |
| IPA | NOT_CREATED | No empty-shell IPA per goal |

## Git governance

| Check | Result |
|-------|--------|
| git fsck --full | clean |
| git diff --check | clean |
| git status | clean (except .openpocket-cli-data/, archive/ untracked) |
| Remote | juhjuhx/OpenPocket (private, empty, ADMIN) — preflight verified |
| Force-push / merge shared history | none |

## Risks / NOT_RUN items

- Android Gradle assemble not executed in R29 (frozen APK path preserved; no code change).
- iOS native build deferred (Owner declined Xcode).
- Live provider turn not executed (PROVIDER_BLOCKED pending Owner credential; MAX_NEW_C1_POSTS/MAX_NEW_ANDROID_POSTS not consumed in R29).
- Real device not available (DEVICE_BLOCKED).
