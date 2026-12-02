import SwiftUI

// Direct Provider entry. Not @main: the single app entry point is in
// OpenPocketApp.swift. No local runtime, no home server, no inference engine.
// The default profile is a placeholder — a real profile requires a verified
// endpoint, model ID and price before any live request is allowed.
struct C1DirectProviderEntry: View {
    @StateObject private var client: C1Client

    init() {
        let placeholder = C1ProviderConfiguration(
            profileID: "unconfigured",
            baseURL: URL(string: "https://api.example.invalid/v1")!,
            modelID: "",
            credentialAccount: "OpenPocket.C1.direct",
            costVerified: false,
            priceEvidenceTimestamp: nil,
            inputBudgetCharacters: 12_000,
            maxOutputTokens: 128,
            costCeilingUSD: nil
        )
        let docs = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first
            ?? URL(fileURLWithPath: NSTemporaryDirectory())
        _client = StateObject(wrappedValue: C1Client(configuration: placeholder,
            persistence: C1Persistence(directory: docs.appendingPathComponent("c1"))))
    }

    var body: some View {
        C1WorkbenchView(client: client)
    }
}
