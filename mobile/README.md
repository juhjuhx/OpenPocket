# Mobile connected edition (source candidates, not compiled)
Android Java WebView (HTTPS only, no JavaScript native bridge; file chooser candidate) and iOS SwiftUI + system Safari view share the exact host UI. These are thin connected clients, not standalone Android Linux Runtime or a local iOS Agent. File picker / export / authentication and real-device lifecycle still require testing; Safari/Chrome themselves are the simpler first option.

## iOS C1 Direct Provider (R15: OWNER_APPROVED architecture, source + headless-tested)
`mobile/ios/` is now a genuine Direct Provider candidate — not an OpenCode Runtime client. Architecture approved by Owner 2026-12-02 (m02124); see `C1_DIRECT_PROVIDER_ADR.md`.

Structure (single `@main`, single app target):
- `OpenPocketApp.swift` — the only `@main`; root mode selector (Direct Provider / Connected Remote)
- `C1DirectProviderApp.swift` — `C1DirectProviderEntry` view (not `@main`)
- `C1Client.swift` — @MainActor client: local conversations, one in-flight Task, explicit `authorizeLive`, unknownOutcome never auto-resends, real `cancel()`
- `C1Keychain.swift` — `final class` Keychain (SecItemAdd/Update/CopyMatching/Delete with typed OSStatus), `WhenUnlockedThisDeviceOnly`, no UserDefaults/files
- `C1ProviderAdapter.swift` — HTTPS-only OpenAI-compatible `POST {baseURL}/chat/completions`, Bearer auth, SSE parsing, `C1OriginGuard` blocks cross-origin credential forwarding; endpoint/model come from config, never hardcoded
- `C1Models.swift`, `C1ContextHarness.swift`, `C1Persistence.swift` — bounded context (serialized-character budget), serialized native JSON store with corrupt-index safety
- `C1ProviderAPI.swift` — legacy OpenCode wire envelopes retained **only** for offline contract tests; not in the Direct Provider execution path
- `C1WorkbenchView.swift` — local conversation list, composer, cancel, export; Material 1 warm-white/moss-green/light-dark; VoiceOver + Dynamic Type

This is a **source candidate only**: no Xcode/iOS SDK on this host (`IOS_TOOLCHAIN_BLOCKED`), so it cannot be compiled, signed, or simulator-built. For headless core verification run `cd mobile/ios && sh tests/run-headless.sh` (37 assertions, pure Foundation). `tests/XCTestCases.swift` is provided for a future XcodeGen+Xcode unit-test target.

**No live inference.** The adapter contract and error handling are verified, but there is no endpoint/model/BYOK credential/verified price/cost cap/consent → `PROVIDER_BLOCKED`. `LIVE_PROVIDER_VERIFIED` must not be claimed. Connected Remote remains an optional mode.

Android: JDK 17, Gradle 8.9, Android SDK 35. From `mobile/android`, run `gradle :app:assembleDebug`. No SDK/Gradle was available in this host. Test and sign separately; do not claim Play Store compliance.
iOS: macOS, Xcode 16+ and XcodeGen. `./build.sh` builds a simulator candidate. For device, generate the project, set a unique bundle ID and developer team in Xcode, select an iPhone, build and sign. No unsigned IPA is usable on arbitrary iPhones. Apple distribution review remains separate.

Standalone Android path: run original OpenCode 2 in a user-controlled Termux/PRoot environment and run the Go bridge beside it (`go build .` within that environment), use Chrome localhost; later reuse the upstream Android runtime and implement a managed local bridge. Neither Termux nor an Android native runtime is bundled/tested here. Do not auto-download unpinned runtime binaries. iOS uses a remote private host. Use valid TLS cert and private VPN network for remote access.
