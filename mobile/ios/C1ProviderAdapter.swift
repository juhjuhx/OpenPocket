#if canImport(FoundationNetworking)
import FoundationNetworking
#endif
import Foundation

// OpenAI-compatible Direct Provider adapter. Thin transport only: no Agent
// loop, no inference engine, no auto-retry, no fallback. Credentials are
// injected per call and never stored, logged, or serialized here.
//
// No endpoint or model is hardcoded: all come from C1ProviderConfiguration.
// This is a public-provider HTTPS client; it is not connected to any local
// OpenCode runtime and does not depend on a home machine.

struct C1CompletionResult {
    let text: String
    let usage: C1UsageWire?
    let providerRequestID: String?
    let model: String?
}

// A redirect must never carry the bearer token to another origin (host, port
// or scheme). URLSession follows redirects by default, so a task delegate is
// required to drop them. Compare only scheme/host/port; ignore path.
#if canImport(FoundationNetworking)
final class C1OriginGuard: NSObject, URLSessionTaskDelegate {
    let allowed: URLComponents
    init(baseURL: URL) { self.allowed = URLComponents(url: baseURL, resolvingAgainstBaseURL: false)! }

    static func sameOrigin(_ a: URL, _ b: URL) -> Bool {
        guard let ac = URLComponents(url: a, resolvingAgainstBaseURL: false),
              let bc = URLComponents(url: b, resolvingAgainstBaseURL: false) else { return false }
        return ac.scheme?.lowercased() == bc.scheme?.lowercased()
            && ac.host?.lowercased() == bc.host?.lowercased()
            && ac.port == bc.port
    }

    func urlSession(_ session: URLSession, task: URLSessionTask,
                    willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest,
                    completionHandler: @escaping (URLRequest?) -> Void) {
        if let url = request.url, Self.sameOrigin(url, allowed.url!) {
            completionHandler(request)
        } else {
            completionHandler(nil)
        }
    }
}
#endif

struct C1ProviderAdapter {
    let configuration: C1ProviderConfiguration
    let urlSession: URLSession
    let bearerToken: String

    init(configuration: C1ProviderConfiguration,
         urlSession: URLSession,
         bearerToken: String) throws {
        guard !bearerToken.isEmpty else { throw C1Error.missingCredentials }
        guard configuration.baseURL.scheme?.lowercased() == "https" else {
            throw C1Error.credentialOriginMismatch
        }
        guard let host = configuration.baseURL.host, !host.isEmpty else {
            throw C1Error.credentialOriginMismatch
        }
        self.configuration = configuration
        self.urlSession = urlSession
        self.bearerToken = bearerToken
    }

    private func makeRequest(messages: [[String: String]], stream: Bool) throws -> URLRequest {
        var req = URLRequest(url: configuration.baseURL.appendingPathComponent("chat/completions"))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        req.setValue("Bearer \(bearerToken)", forHTTPHeaderField: "Authorization")
        let body = C1ChatRequest(model: configuration.modelID, messages: messages, stream: stream)
        req.httpBody = try JSONEncoder().encode(body)
        return req
    }

    private func classify(_ http: HTTPURLResponse) throws {
        switch http.statusCode {
        case 200: return
        case 401, 403: throw C1Error.runtimeRejected(http.statusCode)
        case 429: throw C1Error.rateLimited
        default: throw C1Error.serverError(http.statusCode)
        }
    }

    func complete(messages: [[String: String]]) async throws -> C1CompletionResult {
        let req = try makeRequest(messages: messages, stream: false)
        let (data, resp) = try await urlSession.data(for: req)
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        try classify(http)
        let decoded: C1ChatResponseWire
        do { decoded = try JSONDecoder().decode(C1ChatResponseWire.self, from: data) }
        catch { throw C1Error.malformedPayload }
        let text = decoded.choices.compactMap { $0.message?.content }.joined()
        return C1CompletionResult(text: text, usage: decoded.usage,
                                  providerRequestID: decoded.id, model: decoded.model)
    }

    // SSE frame parser is pure and testable without a network stack: accepts
    // data: frames, UTF-8 across chunks, final usage, and [DONE].
    static func parseSSEFrames(_ frames: [String]) throws -> C1CompletionResult {
        var text = ""
        var usage: C1UsageWire?
        var providerID: String?
        var model: String?
        var sawDone = false
        for frame in frames {
            for line in frame.split(separator: "\n") where line.hasPrefix("data:") {
                let payload = line.dropFirst("data:".count).trimmingCharacters(in: .whitespaces)
                if payload == "[DONE]" { sawDone = true; continue }
                guard let d = payload.data(using: .utf8) else { continue }
                do {
                    let chunk = try JSONDecoder().decode(C1SSEChunkWire.self, from: d)
                    providerID = providerID ?? chunk.id
                    model = model ?? chunk.model
                    for choice in chunk.choices { if let c = choice.delta.content { text.append(c) } }
                    if let u = chunk.usage { usage = u }
                } catch { throw C1Error.malformedPayload }
            }
        }
        guard sawDone || !text.isEmpty else { throw C1Error.incompleteStream }
        return C1CompletionResult(text: text, usage: usage,
                                  providerRequestID: providerID, model: model)
    }

    func stream(messages: [[String: String]]) async throws -> C1CompletionResult {
        let req = try makeRequest(messages: messages, stream: true)
        let (bytes, resp) = try await urlSession.bytes(for: req)
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        try classify(http)
        var frames: [String] = []
        var buffer = ""
        for try await line in bytes.lines {
            buffer.append(line)
            while let range = buffer.range(of: "\n\n") {
                frames.append(String(buffer[buffer.startIndex..<range.lowerBound]))
                buffer = String(buffer[range.upperBound...])
            }
        }
        if !buffer.isEmpty { frames.append(buffer) }
        return try Self.parseSSEFrames(frames)
    }
}
