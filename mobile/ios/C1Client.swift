import Foundation
import Combine

// Direct Provider client for the local OpenCode 2.4.2 runtime.
// Thin adapter only: no Agent loop, no inference, no payment.
// Credentials live in Keychain and are injected into C1ProviderAPI per call;
// they are never stored here, logged, or exported.

final class C1Client: ObservableObject {
    enum State: Equatable {
        case idle
        case connecting
        case ready
        case error(String)
    }

    @Published private(set) var state: State = .idle
    @Published private(set) var sessions: [C1ProviderSession] = []

    let configuration: C1ProviderConfiguration
    private let persistence: C1Persistence
    private let harness = C1ContextHarness()

    init(configuration: C1ProviderConfiguration, persistence: C1Persistence) {
        self.configuration = configuration
        self.persistence = persistence
    }

    private var password: String? {
        Keychain.shared.read(service: configuration.credentialAccount, account: "runtime")
    }

    private func api() throws -> C1ProviderAPI {
        guard let pw = password else { throw C1Error.missingCredentials }
        return try C1ProviderAPI(
            configuration: configuration,
            urlSession: URLSession(configuration: .ephemeral),
            username: "opencode",
            password: pw
        )
    }

    func connect(password: String) async {
        state = .connecting
        Keychain.shared.write(service: configuration.credentialAccount, account: "runtime", value: password)
        do {
            let api = try self.api()
            let verified = try await api.verifyModelCatalog()
            guard verified else { throw C1Error.malformedPayload }
            let list = try await api.listSessions()
            await MainActor.run {
                self.sessions = list
                self.state = .ready
            }
        } catch {
            await MainActor.run { self.state = .error(error.localizedDescription) }
        }
    }

    func createSession(title: String, directory: String) async throws -> C1ProviderSession {
        let api = try self.api()
        let created = try await api.createSession(title: title, directory: directory)
        await MainActor.run { self.sessions.append(created) }
        return created
    }

    // Persist an optimistic, never-auto-replayed turn. A real model Turn
    // requires explicit Owner authorization and a live provider gate; absent
    // that, we only record structure, never synthesize an assistant answer.
    func recordPendingTurn(conversationID: String, prompt: String) -> C1Turn? {
        guard var conv = persistence.load().first(where: { $0.id == conversationID }) else { return nil }
        let snapshot = harness.snapshot(conversation: conv, prompt: prompt, excerpts: [])
        let turn = C1Turn(
            id: C1ID.next("turn"),
            conversationID: conversationID,
            state: .submitting,
            localRequestID: C1ID.next("req"),
            createdAt: Date(),
            updatedAt: Date()
        )
        var message = C1Message(id: C1ID.next("msg"), role: .user, text: prompt, createdAt: Date())
        conv.messages.append(message)
        conv.turns.append(turn)
        conv.updatedAt = Date()
        _ = snapshot
        persistence.save(conv)
        return turn
    }

    func stop() {
        sessions.removeAll()
        state = .idle
    }
}

// Keychain wrapper. Secrets are device-only and never leave the app-private
// store. No iCloud synchronization, no raw-file fallback.
enum Keychain {
    static let shared = Keychain()
    private let queue = DispatchQueue(label: "OpenPocket.C1.keychain")

    func write(service: String, account: String, value: String) {
        queue.sync {
            guard let data = value.data(using: .utf8) else { return }
            let base: [String: Any] = [
                kSecClass as String: kSecClassGenericPassword,
                kSecAttrService as String: service,
                kSecAttrAccount as String: account
            ]
            SecItemDelete(base as CFDictionary)
            var add = base
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
            SecItemAdd(add as CFDictionary, nil)
        }
    }

    func read(service: String, account: String) -> String? {
        var result: CFTypeRef?
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne
        ]
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        guard status == errSecSuccess, let data = result as? Data else { return nil }
        return String(data: data, encoding: .utf8)
    }
}
