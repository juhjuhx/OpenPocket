# Mobile connected edition (source candidates, not compiled)
Android Java WebView (HTTPS only, no JavaScript native bridge; file chooser candidate) and iOS SwiftUI + system Safari view share the exact host UI. These are thin connected clients, not standalone Android Linux Runtime or a local iOS Agent. File picker / export / authentication and real-device lifecycle still require testing; Safari/Chrome themselves are the simpler first option.

## iOS C1 Direct Provider MVP (source only, not compiled)
`mobile/ios/` also contains the C1 Direct Provider candidate:
- `C1DirectProviderApp.swift` — SwiftUI `@main` entry
- `C1Client.swift` — URLSession client to local OpenCode 2.4.2 runtime on `127.0.0.1:4096` with HTTP Basic Auth; credentials stored in Keychain (`OpenPocket.C1` / `runtime`)
- `C1WorkbenchView.swift` — setup/connect, session list, create session, send prompt, stop

This is a **source candidate only**: no Xcode/iOS SDK on this host, so it cannot be compiled or signed. It talks only to 127.0.0.1 loopback, never to remote hosts, and performs no model inference.

Android: JDK 17, Gradle 8.9, Android SDK 35. From `mobile/android`, run `gradle :app:assembleDebug`. No SDK/Gradle was available in this host. Test and sign separately; do not claim Play Store compliance.
iOS: macOS, Xcode 16+ and XcodeGen. `./build.sh` builds a simulator candidate. For device, generate the project, set a unique bundle ID and developer team in Xcode, select an iPhone, build and sign. No unsigned IPA is usable on arbitrary iPhones. Apple distribution review remains separate.

Standalone Android path: run original OpenCode 2 in a user-controlled Termux/PRoot environment and run the Go bridge beside it (`go build .` within that environment), use Chrome localhost; later reuse the upstream Android runtime and implement a managed local bridge. Neither Termux nor an Android native runtime is bundled/tested here. Do not auto-download unpinned runtime binaries. iOS uses a remote private host. Use valid TLS cert and private VPN network for remote access.
