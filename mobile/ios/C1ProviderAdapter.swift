#if canImport(FoundationNetworking)
import FoundationNetworking
#else
import Foundation
#endif

// OpenAI-compatible Direct Provider adapter. Thin transport only: no Agent
// loop, no inference engine, no auto-retry, no fallback. Credentials are
// injected per call and never stored, logged, or serialized here.
//
// No endpoint or model is hardcoded: all come from C1ProviderConfiguration.
// This is a public-provider HTTPS client; it is not connected to any local
// OpenCode runtime and does not depend on a home machine.

struct C1CompletionResult {
    let text: String          // assistant final content (delta.content only)
    let reasoningText: String // reasoning model trace (delta.reasoning?.text), never mixed into text
    let usage: C1UsageWire?
    let providerRequestID: String?
    let model: String?
    let sawDone: Bool
}

// A redirect must never carry the bearer token to another origin (host, port
// or scheme). URLSession follows redirects by default, so a task delegate is
// required to drop them. Compare only scheme/host/port; ignore path.
final class C1OriginGuard: NSObject, URLSessionTaskDelegate {
    let allowedScheme: String
    let allowedHost: String
    let allowedPort: Int?

    init(baseURL: URL) {
        self.allowedScheme = baseURL.scheme?.lowercased() ?? ""
        self.allowedHost = baseURL.host?.lowercased() ?? ""
        self.allowedPort = baseURL.port
    }

    static func sameOrigin(_ requestURL: URL, scheme: String, host: String, port: Int?) -> Bool {
        guard let rs = requestURL.scheme?.lowercased(),
              let rh = requestURL.host?.lowercased() else { return false }
        return rs == scheme && rh == host && requestURL.port == port
    }

    func urlSession(_ session: URLSession, task: URLSessionTask,
                    willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest,
                    completionHandler: @escaping (URLRequest?) -> Void) {
        if let url = request.url,
           Self.sameOrigin(url, scheme: allowedScheme, host: allowedHost, port: allowedPort) {
            completionHandler(request)
        } else {
            // Cross-origin redirect: drop it so the bearer never leaves the profile origin.
            completionHandler(nil)
        }
    }

    /// Convenience: build a URLSession whose task delegate enforces this origin guard.
    static func makeGuardedSession(baseURL: URL) -> URLSession {
        let config = URLSessionConfiguration.default
        config.timeoutIntervalForRequest = 30
        config.timeoutIntervalForResource = 60
        return URLSession(configuration: config,
                          delegate: C1OriginGuard(baseURL: baseURL),
                          delegateQueue: nil)
    }
}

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

    /// Build a guarded session for this profile. Callers that do not supply
    /// their own session should use this so the OriginGuard is always active
    /// on the production send path (never URLSession.shared bare).
    static func session(for configuration: C1ProviderConfiguration) -> URLSession {
        C1OriginGuard.makeGuardedSession(baseURL: configuration.baseURL)
    }

    private func makeRequest(messages: [[String: String]], stream: Bool) throws -> URLRequest {
        var req = URLRequest(url: configuration.baseURL.appendingPathComponent("chat/completions"))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        req.setValue("Bearer \(bearerToken)", forHTTPHeaderField: "Authorization")
        let body = C1ChatRequest(model: configuration.modelID, messages: messages, stream: stream,
                                 maxTokens: configuration.maxOutputTokens)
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
        guard !text.isEmpty else { throw C1Error.incompleteStream }
        return C1CompletionResult(text: text, reasoningText: "", usage: decoded.usage,
                                  providerRequestID: decoded.id, model: decoded.model,
                                  sawDone: true)
    }

    // MARK: - SSE frame parser (pure, testable without a network stack)

    // Each frame is one complete SSE event: header lines separated by \n.
    // Multiple data: lines within one event are concatenated with \n per the SSE spec.
    // Success requires BOTH non-empty text content AND a [DONE] terminator.
    // A partial stream without [DONE], or [DONE] with no text, is incomplete.
    static func parseSSEFrames(_ frames: [String]) throws -> C1CompletionResult {
        var text = ""
        var reasoningText = ""
        var usage: C1UsageWire?
        var providerID: String?
        var model: String?
        var sawDone = false

        for frame in frames {
            var dataPayloads: [String] = []
            for line in frame.components(separatedBy: "\n") {
                var lineStr = line
                // Strip a trailing carriage return (CRLF transport) before processing.
                if lineStr.hasSuffix("\r") { lineStr.removeLast() }
                guard lineStr.hasPrefix("data:") else { continue }
                var payload = String(lineStr.dropFirst("data:".count))
                // SSE spec: optional single leading space after "data:" is stripped.
                if payload.hasPrefix(" ") { payload = String(payload.dropFirst()) }
                dataPayloads.append(payload)
            }

            guard !dataPayloads.isEmpty else { continue }

            let combined = dataPayloads.joined(separator: "\n")

            if combined == "[DONE]" {
                sawDone = true
                continue
            }

            // Try parsing the combined payload as one SSE chunk (most providers send
            // one data: line per event). If that fails, fall back to per-line parsing.
            let parsed: () throws -> C1SSEChunkWire = {
                guard let d = combined.data(using: .utf8) else { throw C1Error.malformedPayload }
                return try JSONDecoder().decode(C1SSEChunkWire.self, from: d)
            }

            do {
                let chunk = try parsed()
                providerID = providerID ?? chunk.id
                model = model ?? chunk.model
                for choice in chunk.choices ?? [] {
                    if let c = choice.delta.content { text.append(c) }
                    if let r = choice.delta.reasoning?.text { reasoningText.append(r) }
                }
                if let u = chunk.usage { usage = u }
            } catch {
                // Per-line fallback: some providers send one JSON object per data: line.
                var lineParsed = false
                for payload in dataPayloads {
                    guard let d = payload.data(using: .utf8) else { continue }
                    do {
                        let chunk = try JSONDecoder().decode(C1SSEChunkWire.self, from: d)
                        providerID = providerID ?? chunk.id
                        model = model ?? chunk.model
                        for choice in chunk.choices ?? [] {
                            if let c = choice.delta.content { text.append(c) }
                            if let r = choice.delta.reasoning?.text { reasoningText.append(r) }
                        }
                        if let u = chunk.usage { usage = u }
                        lineParsed = true
                    } catch {
                        // continue trying other lines
                    }
                }
                guard lineParsed else { throw C1Error.malformedPayload }
            }
        }

        guard sawDone && !text.isEmpty else {
            throw C1Error.incompleteStream
        }
        return C1CompletionResult(text: text, reasoningText: reasoningText, usage: usage,
                                  providerRequestID: providerID, model: model,
                                  sawDone: sawDone)
    }

    func stream(messages: [[String: String]]) async throws -> C1CompletionResult {
        let req = try makeRequest(messages: messages, stream: true)
        let (bytes, resp) = try await urlSession.bytes(for: req)
        guard let http = resp as? HTTPURLResponse else { throw C1Error.transportFailed("non-HTTP response") }
        try classify(http)

        // SSE framing: events are separated by blank lines. bytes.lines strips line
        // terminators, so an empty line marks the end of an event. We must NOT join
        // all lines into one buffer (that would concatenate separate events into
        // invalid JSON), nor drop empty lines (that loses the frame boundary).
        var frames: [String] = []
        var currentEvent: [String] = []
        for try await line in bytes.lines {
            if line.isEmpty {
                if !currentEvent.isEmpty {
                    frames.append(currentEvent.joined(separator: "\n"))
                    currentEvent.removeAll()
                }
            } else {
                currentEvent.append(line)
            }
        }
        if !currentEvent.isEmpty {
            frames.append(currentEvent.joined(separator: "\n"))
        }
        return try Self.parseSSEFrames(frames)
    }
}
