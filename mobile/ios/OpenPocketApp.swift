import SwiftUI
import SafariServices

// Connected client: system Safari view, not a local Agent runtime.
@main struct OpenPocketApp: App {
    var body: some Scene { WindowGroup { ConnectionView() } }
}
struct ConnectionView: View {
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
            Text("OpenPocket").font(.largeTitle.weight(.semibold))
            Text("連接你的私人工作台").foregroundStyle(.secondary)
            TextField("https://your-private-host:8787", text: $address)
                .textInputAutocapitalization(.never).autocorrectionDisabled().keyboardType(.URL)
                .textFieldStyle(.roundedBorder)
            Button("連接") { destination = valid; showing = destination != nil }
                .buttonStyle(.borderedProminent).disabled(valid == nil)
            Spacer()
        }.padding(24).sheet(isPresented: $showing) { if let destination { Browser(url: destination) } }
    }
}
struct Browser: UIViewControllerRepresentable {
    let url: URL
    func makeUIViewController(context: Context) -> SFSafariViewController { SFSafariViewController(url: url) }
    func updateUIViewController(_ uiViewController: SFSafariViewController, context: Context) {}
}
