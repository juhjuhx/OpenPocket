import SwiftUI

// Direct Provider entry. Not @main: the single app entry point is in
// OpenPocketApp.swift, which selects between Connected and C1 modes.
// No model inference, no payment, no physical device, no external exposure.
struct C1DirectProviderEntry: View {
    @StateObject private var client: C1Client = {
        let config = C1ProviderConfiguration(
            profileID: "c1-local",
            baseURL: URL(string: "http://127.0.0.1:4096")!,
            modelID: "hy4-flash-free",
            credentialAccount: "OpenPocket.C1"
        )
        let docs = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first!
        return C1Client(configuration: config, persistence: C1Persistence(directory: docs.appendingPathComponent("c1")))
    }()

    var body: some View {
        C1WorkbenchView(client: client)
    }
}
