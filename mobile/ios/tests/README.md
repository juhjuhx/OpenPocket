# Headless core tests

`main.swift` is a plain assertion runner over the Foundation-only C1 core
files (`C1Models.swift`, `C1ContextHarness.swift`, `C1Persistence.swift`,
`C1ProviderAPI.swift`). It exists because XCTest is unavailable via the CLI
toolchain on this host (`IOS_TOOLCHAIN_BLOCKED`: no Xcode/iOS SDK/simctl).

Run from `mobile/ios/`:

```
swiftc -o /tmp/c1tests C1Models.swift C1ContextHarness.swift \
  C1Persistence.swift C1ProviderAPI.swift tests/main.swift
/tmp/c1tests
# RESULT passed=16 failed=0
```

Coverage: bounded context harness (oldest-first truncation, current prompt
injected once), real `{ "data": ... }` envelope decoding, uncertain-turn
detection, atomic persistence round-trip, relaunch reconciliation to
`unknownOutcome` (no auto-resend), and credential-free export.

This validates pure core logic only. It is **not** an iOS simulator build and
does not exercise SwiftUI views. Fixtures only; no live provider, no inference.
