import SwiftUI
import SafariServices

// Single app entry point. Mode selector: Connected Remote (existing, optional)
// or C1 Direct Provider (independent, no home server). No auto inference.
@main struct OpenPocketApp: App {
    var body: some Scene { WindowGroup { RootView() } }
}

struct RootView: View {
    enum Mode { case connected, direct }
    @State private var mode: Mode? = nil

    var body: some View {
        Group {
            if let mode {
                switch mode {
                case .connected: ConnectionView(onBack: { self.mode = nil })
                case .direct: C1DirectProviderEntry()
                }
            } else {
                VStack(spacing: 20) {
                    Text("OpenPocket").font(.largeTitle.weight(.semibold))
                    Button("私人工作台 (Connected)") { mode = .connected }
                        .buttonStyle(.borderedProminent)
                    Button("Direct Provider (C1)") { mode = .direct }
                        .buttonStyle(.bordered)
                    Text("Direct Provider 直接連接合法雲端 Provider，不需家中電腦，但仍需網路。")
                        .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
                }.padding(24)
            }
        }
    }
}

struct ConnectionView: View {
    let onBack: () -> Void
    @State private var address = ""
    @State private var destination: URL? = nil
    @State private var showing = false

    var valid: URL? {
        guard let c = URLComponents(string: address.trimmingCharacters(in: .whitespacesAndNewlines)),
              c.scheme == "https", c.host != nil, c.user == nil, c.password == nil,
              c.query == nil, c.fragment == nil, c.path.isEmpty || c.path == "/" else { return nil }
        return c.url
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 24) {
            Text("連接你的私人工作台").font(.title2.weight(.semibold))
            TextField("https://your-private-host:8787", text: $address)
                .textInputAutocapitalization(.never).autocorrectionDisabled().keyboardType(.URL)
                .textFieldStyle(.roundedBorder)
            Button("連接") { destination = valid; showing = destination != nil }
                .buttonStyle(.borderedProminent).disabled(valid == nil)
            Spacer()
        }
        .padding(24)
        .sheet(isPresented: $showing) { if let destination { SafariView(url: destination) } }
        .toolbar { ToolbarItem(placement: .navigationBarLeading) { Button("返回") { onBack() } } }
    }
}

struct SafariView: UIViewControllerRepresentable {
    let url: URL
    func makeUIViewController(context: Context) -> SFSafariViewController { SFSafariViewController(url: url) }
    func updateUIViewController(_ uiViewController: SFSafariViewController, context: Context) {}
}
