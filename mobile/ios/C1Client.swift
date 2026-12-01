import Foundation

// Direct Provider MVP network client for local OpenCode 2.4.2 runtime.
// Source candidate only; not compiled (no Xcode on this host).
final class C1Client: ObservableObject {
    enum State: Equatable { case idle, connecting, ready, error(String) }
    @Published private(set) var state: State = .idle
    @Published private(set) var sessions: [C1Session] = []

    private let baseURL = URL(string: "http://127.0.0.1:4096")!
    private let session = URLSession(configuration: .ephemeral)
    private var basicHeader: String? {
        guard let pw = Keychain.shared.read(service: "OpenPocket.C1", account: "runtime") else { return nil }
        let pair = "opencode:\(pw)"
        guard let data = pair.data(using: .utf8) else { return nil }
        return "Basic \(data.base64EncodedString())"
    }

    func connect(password: String) {
        state = .connecting
        Keychain.shared.write(service: "OpenPocket.C1", account: "runtime", value: password)
        Task { await listSessions() }
    }

    @MainActor
    private func listSessions() async {
        var req = URLRequest(url: baseURL.appendingPathComponent("/api/session"))
        req.httpMethod = "GET"
        req.setValue(basicHeader, forHTTPHeaderField: "Authorization")
        do {
            let (data, resp) = try await session.data(for: req)
            guard let http = resp as? HTTPURLResponse, http.statusCode == 200 else {
                state = .error("runtime rejected credentials"); return
            }
            let arr = try JSONDecoder().decode([C1Session].self, from: data)
            self.sessions = arr
            self.state = .ready
        } catch {
            state = .error(error.localizedDescription)
        }
    }

    func createSession(title: String, directory: String) async throws -> C1Session {
        let body: [String: Any] = [
            "location": ["directory": directory],
            "agent": "plan",
            "model": ["id": "hy4-flash-free", "providerID": "opencode"],
            "title": title
        ]
        var req = URLRequest(url: baseURL.appendingPathComponent("/api/session"))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue(basicHeader, forHTTPHeaderField: "Authorization")
        req.httpBody = try JSONSerialization.data(withJSONObject: body)
        let (data, resp) = try await session.data(for: req)
        guard let http = resp as? HTTPURLResponse, http.statusCode == 200 else {
            throw C1Error.runtimeRejected
        }
        let s = try JSONDecoder().decode(C1Session.self, from: data)
        await MainActor.run { self.sessions.append(s) }
        return s
    }

    func sendPrompt(sessionId: String, text: String) async throws -> String {
        let body: [String: Any] = ["text": text, "id": UUID().uuidString]
        var req = URLRequest(url: baseURL.appendingPathComponent("/api/session/\(sessionId)/prompt"))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue(basicHeader, forHTTPHeaderField: "Authorization")
        req.httpBody = try JSONSerialization.data(withJSONObject: body)
        let (data, resp) = try await session.data(for: req)
        guard let http = resp as? HTTPURLResponse, (200..<300).contains(http.statusCode) else {
            throw C1Error.runtimeRejected
        }
        return String(data: data, encoding: .utf8) ?? ""
    }

    func stop() {
        sessions.removeAll()
        state = .idle
    }
}

struct C1Session: Codable, Equatable {
    let id: String
    let title: String
    let createdAt: String
}

enum C1Error: Error, LocalizedError {
    case runtimeRejected, missingCredentials
    var errorDescription: String? {
        switch self {
        case .runtimeRejected: return "Runtime rejected the request (check credentials)."
        case .missingCredentials: return "No runtime credentials stored."
        }
    }
}

// Keychain wrapper (SecItem) — source candidate only.
enum Keychain {
    static let shared = Keychain()
    private let queue = DispatchQueue(label: "OpenPocket.C1.keychain")
    func write(service: String, account: String, value: String) {
        queue.sync {
            let data = value.data(using: .utf8)! as CFData
            let query: [String: Any] = [
                kSecClass as String: kSecClassGenericPassword,
                kSecAttrService as String: service,
                kSecAttrAccount as String: account
            ]
            SecItemDelete(query as CFDictionary)
            var add = query
            add[kSecValueData as String] = data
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
        SecItemCopyMatching(query as CFDictionary, &result)
        guard let data = result as? Data else { return nil }
        return String(data: data, encoding: .utf8)
    }
}
