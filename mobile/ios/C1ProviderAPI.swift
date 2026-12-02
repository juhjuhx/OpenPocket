import Foundation

// Pure-Foundation adapter for the OpenCode 2.4.2 read/session API.
// No inference is initiated here. Credentials are injected, never stored in
// this type, and never serialized into any log or export payload.

struct C1ProviderAPI {
    let configuration: C1ProviderConfiguration
    let urlSession: URLSession
    let basicHeader: String

    init(configuration: C1ProviderConfiguration, urlSession: URLSession, username: String, password: String) throws {
        guard !password.isEmpty else { throw C1Error.missingCredentials }
        let pair = "\(username):\(password)"
        guard let data = pair.data(using: .utf8) else { throw C1Error.missingCredentials }
        self.configuration = configuration
        self.urlSession = urlSession
        self.basicHeader = "Basic \(data.base64EncodedString())"
    }

    private func request(_ path: String) -> URLRequest {
        var req = URLRequest(url: configuration.baseURL.appendingPathComponent(path))
        req.setValue(basicHeader, forHTTPHeaderField: "Authorization")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        return req
    }

    func listSessions() async throws -> [C1ProviderSession] {
        let (data, resp) = try await urlSession.data(for: request("/api/session"))
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        switch http.statusCode {
        case 200:
            do {
                return try JSONDecoder().decode(C1SessionListEnvelope.self, from: data).data
            } catch {
                throw C1Error.malformedPayload
            }
        case 401: throw C1Error.runtimeRejected(401)
        case 429: throw C1Error.rateLimited
        default: throw C1Error.serverError(http.statusCode)
        }
    }

    func createSession(title: String, directory: String) async throws -> C1ProviderSession {
        var req = request("/api/session")
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        let body: [String: Any] = [
            "location": ["directory": directory],
            "agent": "plan",
            "model": ["id": configuration.modelID, "providerID": "opencode"],
            "title": title
        ]
        req.httpBody = try JSONSerialization.data(withJSONObject: body)
        let (data, resp) = try await urlSession.data(for: req)
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        switch http.statusCode {
        case 200:
            do { return try JSONDecoder().decode(C1SessionEnvelope.self, from: data).data }
            catch { throw C1Error.malformedPayload }
        case 401: throw C1Error.runtimeRejected(401)
        case 429: throw C1Error.rateLimited
        default: throw C1Error.serverError(http.statusCode)
        }
    }

    func verifyModelCatalog() async throws -> Bool {
        let (_, resp) = try await urlSession.data(for: request("/api/model"))
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        switch http.statusCode {
        case 200: return true
        case 401: throw C1Error.runtimeRejected(401)
        case 429: throw C1Error.rateLimited
        default: throw C1Error.serverError(http.statusCode)
        }
    }
}
