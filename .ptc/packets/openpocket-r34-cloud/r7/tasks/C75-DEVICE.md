# C75-DEVICE
Retain physical verification; no local emulator heavy build.

Use existing healthy ADB and authorized device only. No device => BLOCKED_DEVICE; do not start local AVD below storage floor. Standard Ubuntu x86 emulator cannot establish ARM64 native runtime acceptance; use verified compatible runner only if actually available and authorized. Existing v19 test is historical; latest candidate needs source-bound signed APK, 20 cycles, 30-min workload, three authorized zero-cost turns, SAF/IME/DPI, stop/recovery/duplicate, upgrade and permission checks. No live external inference without explicit authorization. Publish only sanitized summaries with exact hashes, no raw device data.

Checks: devices. Report commands, actual exits, observed output, CI URL, changed paths, blocker and next action. No blind retry.
