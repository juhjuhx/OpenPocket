import SwiftUI

// Direct Provider MVP workbench UI. Source candidate; not compiled on this
// host (IOS_TOOLCHAIN_BLOCKED). Local workbench only, no inference.
struct C1WorkbenchView: View {
    @ObservedObject var client: C1Client
    @State private var showSetup = false
    @State private var password = ""
    @State private var newTitle = ""
    @State private var newDir = ""

    var body: some View {
        NavigationStack {
            Group {
                switch client.state {
                case .idle:
                    setupView
                case .connecting:
                    VStack { ProgressView("連接本機 Runtime…") }
                case .ready:
                    workbenchView
                case .error(let msg):
                    VStack(spacing: 12) {
                        Text(msg).foregroundStyle(.red)
                        Button("重試") { showSetup = true }
                    }
                }
            }
            .navigationTitle("OpenPocket C1")
            .sheet(isPresented: $showSetup) {
                VStack(spacing: 20) {
                    Text("本機 Runtime 憑證").font(.headline)
                    SecureField("OpenCode Runtime 密碼", text: $password)
                        .textFieldStyle(.roundedBorder)
                    Button("連接") {
                        let pw = password
                        Task { await client.connect(password: pw) }
                        showSetup = false
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(password.isEmpty)
                    Text("僅用於本機 OpenCode 2.4.2 Runtime，不傳至任何遠端服務。")
                        .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
                    Spacer()
                }.padding(24)
            }
        }
    }

    private var setupView: some View {
        VStack(spacing: 16) {
            Text("OpenPocket C1 Direct Provider").font(.title2).bold()
            Text("連接到本機執行的 OpenCode 2.4.2 Runtime")
                .foregroundStyle(.secondary)
            Button("輸入 Runtime 密碼並連接") { showSetup = true }
                .buttonStyle(.borderedProminent)
            Text("本輪不發送模型推論。此客戶端只讀取與建立工作階段。")
                .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
            Spacer()
        }.padding(24)
    }

    private var workbenchView: some View {
        List {
            Section("工作階段") {
                ForEach(client.sessions, id: \.id) { s in
                    HStack {
                        VStack(alignment: .leading) {
                            Text(s.title ?? s.id).font(.headline)
                            Text(s.id).font(.caption2).foregroundStyle(.secondary)
                        }
                        Spacer()
                    }
                }
            }
            Section("建立新工作階段") {
                TextField("標題", text: $newTitle)
                TextField("工作區目錄", text: $newDir)
                Button("建立") {
                    let t = newTitle, d = newDir
                    Task { try? await client.createSession(title: t, directory: d) }
                }.disabled(newTitle.isEmpty || newDir.isEmpty)
            }
        }
        .toolbar {
            ToolbarItem(placement: .navigationBarTrailing) {
                Button("停止") { client.stop() }
            }
        }
    }
}
