import SwiftUI
import SafariServices

// Single app entry point. Mode selector: Connected Remote (existing) or
// C1 Direct Provider (local runtime client). No auto inference, no payment.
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
                case .direct:
                    NavigationStack {
                        C1DirectProviderEntry()
                            .toolbar {
                                ToolbarItem(placement: .navigationBarLeading) {
                                    Button("返回") { self.mode = nil }
                                }
                            }
                    }
                }
            } else {
                VStack(spacing: 20) {
                    Text("OpenPocket").font(.largeTitle.weight(.semibold))
                    Button("私人工作台 (Connected)") { mode = .connected }
                        .buttonStyle(.borderedProminent)
                    Button("本機 Direct Provider (C1)") { mode = .direct }
                        .buttonStyle(.bordered)
                    Text("本機模式需本機 OpenCode 2.4.2 Runtime。")
                        .font(.caption).foregroundStyle(.secondary)
                }.padding(24)
            }
        }
    }
}

// Connected client: system Safari view, not a local Agent runtime.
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
        .sheet(isPresented: $showing) { if let destination { Browser(url: destination) } }
        .toolbar {
            ToolbarItem(placement: .navigationBarLeading) {
                Button("返回") { onBack() }
            }
        }
    }
}

struct Browser: UIViewControllerRepresentable {
    let url: URL
    func makeUIViewController(context: Context) -> SFSafariViewController { SFSafariViewController(url: url) }
    func updateUIViewController(_ uiViewController: SFSafariViewController, context: Context) {}
}
