import SwiftUI

// Direct Provider workbench: local conversation list + working chat UI.
// Source-only on this host (IOS_TOOLCHAIN_BLOCKED); no fixture fallback, no
// synthesized assistant answers. Live turns require explicit authorization.
struct C1WorkbenchView: View {
    @ObservedObject var client: C1Client
    @State private var draft = ""
    @State private var showingExport = false
    @State private var exportData: Data?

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
            if client.conversations.isEmpty {
                VStack(spacing: 12) {
                    Image(systemName: "bubble.left.and.bubble.right").font(.system(size: 44))
                    Text("尚無對話").font(.headline)
                    Text("點右上角新增對話，開始本機文字工作。")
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
                            // No live request is sent without explicit authorization
                            // and a verified price. This surfaces the gate honestly.
                            _ = try await client.send(prompt: text,
                                                      profile: client.configuration,
                                                      authorizeLive: false,
                                                      credential: "",
                                                      urlSession: .shared)
                        }
                    } label: { Image(systemName: "arrow.up.circle.fill").font(.title2) }
                    .disabled(draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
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
