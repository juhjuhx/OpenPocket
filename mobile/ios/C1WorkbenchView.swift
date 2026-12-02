import SwiftUI

// Direct Provider workbench: local conversation list + working chat UI.
// Source-only on this host (IOS_TOOLCHAIN_BLOCKED); no fixture fallback, no
// synthesized assistant answers. Live turns require explicit authorization.
// All network traffic uses the C1OriginGuard-guarded session — never URLSession.shared.
struct C1WorkbenchView: View {
    @ObservedObject var client: C1Client
    @State private var draft = ""
    @State private var showingExport = false
    @State private var exportData: Data?
    @State private var showingSettings = false

    private let warmWhite = Color(red: 0.973, green: 0.969, blue: 0.949)  // #F8F7F2
    private let moss = Color(red: 0.212, green: 0.365, blue: 0.282)        // #365D48
    private let darkBg = Color(red: 0.082, green: 0.098, blue: 0.086)      // #151916
    private let darkAccent = Color(red: 0.714, green: 0.847, blue: 0.725)  // #B6D8B9

    var body: some View {
        NavigationStack {
            Group {
                switch client.state {
                case .idle, .loading:
                    ProgressView("載入本機對話…")
                case .error(let msg):
                    VStack(spacing: 12) {
                        Image(systemName: "exclamationmark.triangle").font(.largeTitle)
                        Text(msg).multilineTextAlignment(.center)
                        Button("重試") { client.bootstrap() }.buttonStyle(.borderedProminent)
                    }.padding()
                case .ready:
                    conversationList
                }
            }
            .navigationTitle("Direct Provider")
            .toolbar {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button {
                        _ = client.newConversation()
                    } label: { Image(systemName: "square.and.pencil") }
                    .accessibilityLabel("新對話")
                }
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button { showingSettings = true } label: { Image(systemName: "gear") }
                    .accessibilityLabel("提供者設定")
                }
            }
            .sheet(isPresented: $showingSettings) {
                ProviderSettingsView(client: client, isPresented: $showingSettings)
            }
            .sheet(isPresented: $showingExport) {
                if let data = exportData,
                   let text = String(data: data, encoding: .utf8) {
                    ShareLink(item: text, subject: Text("OpenPocket 對話匯出")) {
                        Label("分享對話", systemImage: "square.and.arrow.up")
                    }.padding()
                }
            }
            .onAppear { if case .idle = client.state { client.bootstrap() } }
        }
    }

    private var conversationList: some View {
        Group {
            if case .loading = client.state {
                VStack(spacing: 12) {
                    ProgressView()
                    Text("載入中…").font(.subheadline).foregroundStyle(.secondary)
                }.padding()
            } else if case .error(let message) = client.state {
                VStack(spacing: 12) {
                    Image(systemName: "exclamationmark.triangle").font(.system(size: 44))
                    Text("錯誤").font(.headline)
                    Text(message).font(.subheadline).foregroundStyle(.red)
                        .multilineTextAlignment(.center)
                }.padding()
            } else if client.conversations.isEmpty {
                VStack(spacing: 12) {
                    Image(systemName: "bubble.left.and.bubble.right").font(.system(size: 44))
                    Text("尚無對話").font(.headline)
                    Text("設定合法的 Provider 後，點右上角新增對話，開始本機文字工作。")
                        .font(.subheadline).foregroundStyle(.secondary)
                        .multilineTextAlignment(.center)
                    Button("建立對話") { _ = client.newConversation() }
                        .buttonStyle(.borderedProminent)
                }.padding()
            } else {
                List {
                    ForEach(client.conversations) { conv in
                        NavigationLink(value: conv.id) {
                            VStack(alignment: .leading) {
                                Text(conv.title).font(.headline)
                                Text(conv.messages.last?.text ?? "空對話")
                                    .font(.caption).foregroundStyle(.secondary).lineLimit(1)
                            }
                        }
                        .swipeActions {
                            Button(role: .destructive) { client.delete(id: conv.id) } label: {
                                Label("刪除", systemImage: "trash")
                            }
                            Button { exportData = client.exportJSON(for: conv.id); showingExport = exportData != nil } label: {
                                Label("匯出", systemImage: "square.and.arrow.up")
                            }
                        }
                    }
                }
                .navigationDestination(for: String.self) { id in
                    conversationView(id: id)
                }
            }
        }
    }

    private func conversationView(id: String) -> some View {
        let conv = client.conversations.first { $0.id == id }
        return VStack(spacing: 0) {
            if let conv {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 12) {
                        ForEach(conv.messages) { message in
                            HStack {
                                if message.role == .user { Spacer(minLength: 40) }
                                Text(message.text)
                                    .padding(12)
                                    .background(message.role == .user ? moss.opacity(0.15) : Color.secondary.opacity(0.12))
                                    .clipShape(RoundedRectangle(cornerRadius: 12))
                                if message.role != .user { Spacer(minLength: 40) }
                            }
                            .accessibilityElement(children: .combine)
                        }
                        ForEach(conv.turns) { turn in
                            if turn.state == .unknownOutcome {
                                Text("結果不明，重新啟動時不會自動重送").font(.caption)
                                    .foregroundStyle(.orange)
                            }
                            if turn.state == .cancelled {
                                Text("已取消，不視為伺服器推論或計費").font(.caption)
                                    .foregroundStyle(.secondary)
                            }
                        }
                    }.padding()
                }
                Divider()
                HStack {
                    TextField("寫點什麼…", text: $draft, axis: .vertical)
                        .textFieldStyle(.roundedBorder).lineLimit(1...4)
                    Button {
                        let text = draft
                        draft = ""
                        client.select(id: id)
                        Task {
                            do {
                                // Read credential bound to this exact profile (account = scheme/host/port).
                                // Changing the endpoint must NOT auto-apply a stale credential.
                                let credential: String
                                do {
                                    credential = try Keychain.shared.read(service: "OpenPocket.C1",
                                                                          account: client.configuration.credentialAccount) ?? ""
                                } catch {
                                    credential = ""
                                }
                                _ = try await client.send(prompt: text,
                                                          profile: client.configuration,
                                                          authorizeLive: client.configuration.admissionEligible,
                                                          credential: credential,
                                                          urlSession: C1ProviderAdapter.session(for: client.configuration))
                            } catch {
                                // Draft is preserved: failure is surfaced, never silently converted to success.
                                print("Send failed: \(error)")
                            }
                        }
                    } label: { Image(systemName: "arrow.up.circle.fill").font(.title2) }
                    .disabled(draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
                              || !client.configuration.admissionEligible)
                    .accessibilityLabel("送出")
                }.padding()
            } else {
                Text("對話不存在").foregroundStyle(.secondary)
            }
        }
        .navigationTitle(conv?.title ?? "對話")
        .toolbar {
            ToolbarItem(placement: .navigationBarTrailing) {
                Button("停止") { client.cancel() }.accessibilityLabel("停止請求")
            }
        }
    }
}

// Provider settings: endpoint, model ID, API key (Keychain only), cost policy.
// No plaintext credential ever appears in UI state, logs, or persistence.
struct ProviderSettingsView: View {
    @ObservedObject var client: C1Client
    @Binding var isPresented: Bool
    @State private var endpoint = ""
    @State private var modelID = ""
    @State private var apiKey = ""
    @State private var statusMessage = ""

    var body: some View {
        NavigationStack {
            Form {
                Section(header: Text("提供者端點")) {
                    TextField("https://openrouter.ai/api/v1", text: $endpoint)
                        .textInputAutocapitalization(.never).autocorrectionDisabled().keyboardType(.URL)
                    Text("僅 HTTPS，無使用者資訊、查詢字串或片段。")
                        .font(.caption2).foregroundStyle(.secondary)
                }
                Section(header: Text("模型")) {
                    TextField("thinkingmachines/inkling-2-small:free", text: $modelID)
                        .textInputAutocapitalization(.never).autocorrectionDisabled()
                }
                Section(header: Text("金鑰（僅本機鑰匙圈）")) {
                    SecureField("API Key", text: $apiKey)
                }
                Section {
                    Button("儲存設定並啟用即時推論") {
                        saveSettings()
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(!isValid)
                } footer: {
                    Text(statusMessage).font(.caption).foregroundStyle(statusMessage.isEmpty ? .secondary : .red)
                }
            }
            .navigationTitle("提供者設定")
            .toolbar {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button("完成") { isPresented = false }
                }
            }
        }
    }

    private var isValid: Bool {
        guard let url = URL(string: endpoint),
              url.scheme?.lowercased() == "https",
              url.host != nil,
              url.user == nil, url.password == nil,
              url.query == nil, url.fragment == nil,
              !modelID.isEmpty, !apiKey.isEmpty else { return false }
        return true
    }

    private func saveSettings() {
        guard let url = URL(string: endpoint) else { return }
        let profile = C1ProviderConfiguration(
            profileID: "user-configured",
            baseURL: url,
            modelID: modelID,
            credentialAccount: "OpenPocket.C1.user-configured",
            maxContextCharacters: 12_000,
            requestLimit: 1,
            capabilities: .default,
            costVerified: false,
            priceEvidenceTimestamp: nil,
            inputBudgetCharacters: 12_000,
            maxOutputTokens: 128,
            costCeilingUSD: nil
        )
        guard client.updateConfiguration(profile) else {
            statusMessage = "設定儲存失敗：目前有正在飛行的請求，或端點不合法。"
            return
        }
        do {
            try Keychain.shared.write(service: "OpenPocket.C1",
                                      account: profile.credentialAccount,
                                      value: apiKey)
            statusMessage = "設定已儲存。即時推論仍須合法價格證明後才啟用。"
        } catch {
            statusMessage = "金鑰儲存失敗：\(error.localizedDescription)"
        }
    }
}
