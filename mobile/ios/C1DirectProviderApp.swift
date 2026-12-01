import SwiftUI

// Direct Provider MVP — local OpenCode 2.4.2 runtime client.
// Source candidate only; not compiled (no Xcode on this host).
// Talks to 127.0.0.1:4096 OpenCode runtime with Basic Auth.
// No model inference, no payment, no physical device, no external exposure.
@main struct C1DirectProviderApp: App {
    @StateObject private var client = C1Client()
    var body: some Scene {
        WindowGroup {
            C1WorkbenchView(client: client)
        }
    }
}
