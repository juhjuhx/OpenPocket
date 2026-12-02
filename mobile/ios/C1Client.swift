import Foundation
import Combine

// Direct Provider client. Owns the local conversation list, the bounded
// context harness, one in-flight request, and persistence. No local OpenCode
// runtime, no home server, no inference engine. A live turn is sent only when
// the caller explicitly authorizes it and the profile's price is verified.
// Admission is checked before any network request; exactly one request is
// ever in flight per client instance.
@MainActor
final class C1Client: ObservableObject {
    enum State: Equatable {
        case idle
        case loading
        case ready
        case error(String)
    }

    @Published private(set) var state: State = .idle
    @Published private(set) var conversations: [C1Conversation] = []
    @Published private(set) var activeConversationID: String?

    /// The active provider profile. Mutable only through updateConfiguration(_:)
    /// so profile swaps are validated, request-owned, and never applied while a
    /// live turn is in flight.
    private(set) var configuration: C1ProviderConfiguration
    private let persistence: C1Persistence
    private var harness: C1ContextHarness
    private var activeTask: Task<Void, Never>?
    private var activeRequestID: String?   // request ownership gate
    private let admissionLock: C1AdmissionLock   // cross-process mutual exclusion
    private var admissionHeld = false

    init(configuration: C1ProviderConfiguration, persistence: C1Persistence) {
        self.configuration = configuration
        self.persistence = persistence
        self.harness = C1ContextHarness(maxCharacters: configuration.maxContextCharacters)
        // Load existing conversations and restore the selected conversation from
        // persistence on construction, so a process restart does not depend on
        // the previous process's in-memory state.
        self.admissionLock = C1AdmissionLock(directory: persistence.directory)
        bootstrap()
    }

    /// Replace the active provider profile with validation.
    ///
    /// - Rejects while a request is in flight (request ownership gate).
    /// - Validates the endpoint: HTTPS, host present, no userinfo/password/fragment.
    /// - Syncs the context harness budget to the new profile's maxContextCharacters.
    /// - Clears the stale price proof: a new endpoint/model must be re-verified
    ///   before any live turn.
    /// - Preserves the original configuration until the new profile is validated.
    ///
    /// Returns true when the profile was replaced; false when rejected.
    func updateConfiguration(_ newConfiguration: C1ProviderConfiguration) -> Bool {
        guard activeTask == nil else { return false }
        guard isValidEndpoint(newConfiguration.baseURL) else { return false }
        // Sync context harness budget to the new profile.
        self.harness = C1ContextHarness(maxCharacters: newConfiguration.maxContextCharacters)
        // Clear stale price proof: re-verification required for the new profile.
        let cleared = C1ProviderConfiguration(
            profileID: newConfiguration.profileID,
            baseURL: newConfiguration.baseURL,
            modelID: newConfiguration.modelID,
            credentialAccount: newConfiguration.credentialAccount,
            maxContextCharacters: newConfiguration.maxContextCharacters,
            requestLimit: newConfiguration.requestLimit,
            capabilities: newConfiguration.capabilities,
            costVerified: false,
            priceEvidenceTimestamp: nil,
            inputBudgetCharacters: newConfiguration.inputBudgetCharacters,
            maxOutputTokens: newConfiguration.maxOutputTokens,
            costCeilingUSD: newConfiguration.costCeilingUSD
        )
        self.configuration = cleared
        return true
    }

    private func isValidEndpoint(_ url: URL) -> Bool {
        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            return false
        }
        guard components.scheme?.lowercased() == "https" else { return false }
        guard let host = components.host, !host.isEmpty else { return false }
        guard components.user == nil, components.password == nil else { return false }
        guard components.fragment == nil else { return false }
        return true
    }

    func bootstrap() {
        state = .loading
        do {
            let result = try persistence.loadResult()
            conversations = result.conversations
            let flagged = try persistence.reconcileUncertainTurns()
            _ = flagged
            conversations = try persistence.loadResult().conversations
            // Restore the selected conversation from persistence so a process
            // restart does not depend on the previous process's memory.
            if let savedID = persistence.loadActiveConversationID(),
               conversations.contains(where: { $0.id == savedID }) {
                activeConversationID = savedID
            }
            state = .ready
        } catch {
            // A corrupt index is surfaced, never silently converted to empty.
            state = .error(error.localizedDescription)
        }
    }

    func newConversation(title: String = "新對話") -> C1Conversation? {
        let conv = C1Conversation(id: C1ID.next("conv"), title: title,
                                  messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        guard persistence.saveResult(conv) else {
            state = .error("儲存對話失敗")
            return nil
        }
        conversations.append(conv)
        activeConversationID = conv.id
        persistence.saveActiveConversationID(conv.id)
        return conv
    }

    func select(id: String) { activeConversationID = id; persistence.saveActiveConversationID(id) }

    func delete(id: String) {
        guard persistence.deleteResult(id: id) else {
            state = .error("刪除對話失敗")
            return
        }
        if activeConversationID == id { activeConversationID = nil; persistence.saveActiveConversationID(nil) }
        conversations.removeAll { $0.id == id }
    }

    func exportJSON(for id: String) -> Data? {
        guard let conv = conversations.first(where: { $0.id == id }) else { return nil }
        return persistence.exportResult(for: conv)
    }

    /// Returns true when a new live turn may begin: client idle, profile
    /// admission-eligible, within request limit, and a conversation is selected.
    var canBeginTurn: Bool {
        activeTask == nil && configuration.admissionEligible && activeConversationID != nil
    }

    // A live turn requires: explicit authorization, a verified price with
    // evidence, a credential in Keychain bound to this exact provider profile,
    // and no other request in flight. No fixture or fallback is ever used as a
    // successful answer.
    func send(prompt: String,
              profile: C1ProviderConfiguration,
              authorizeLive: Bool,
              credential: String,
              urlSession: URLSession) async throws {
        // --- Admission gate (P0-D): checked before any network request ---
        guard authorizeLive else { throw C1Error.liveInferenceNotAuthorized }
        guard profile.costVerified, profile.priceProofComplete else {
            throw C1Error.costUnverified
        }
        guard activeTask == nil else {
            throw C1Error.serverError(429) // single in-flight; request limit enforced
        }
        // Cross-process admission: at most one process may hold the one-time
        // admission for a product path. Non-blocking; another process is
        // refused immediately with no transport call.
        guard admissionLock.tryLock() else {
            throw C1Error.serverError(429) // admission held by another process
        }
        admissionHeld = true
        defer { if admissionHeld { admissionLock.unlock(); admissionHeld = false } }
        guard let convID = activeConversationID,
              var conv = conversations.first(where: { $0.id == convID }) else {
            throw C1Error.malformedPayload
        }

        // One-time admission receipt persisted before any network request.
        // Fail closed: a corrupt or unreadable receipt is never treated as
        // "no receipt" (which would allow overwriting it), and an existing
        // receipt that already consumed the request limit blocks re-admission.
        switch persistence.loadAdmissionReceiptState(for: profile.profileID) {
        case .valid(let existing) where existing.requestCount >= profile.requestLimit:
            throw C1Error.serverError(429) // request limit exhausted
        case .valid:
            throw C1Error.serverError(429) // admission already established; single-turn gate
        case .corrupt:
            throw C1Error.ioFailed("admission receipt is corrupt; refusing to proceed (fail closed)")
        case .ioFailed(let reason):
            throw C1Error.ioFailed("admission receipt unreadable: \(reason); refusing to proceed (fail closed)")
        case .missing:
            break
        }
        let localRequestID = C1ID.next("req")
        let receipt = C1AdmissionReceipt(
            profileID: profile.profileID,
            endpointOrigin: profile.baseURL.host ?? "",
            modelID: profile.modelID,
            priceVerified: profile.costVerified,
            priceEvidenceTimestamp: profile.priceEvidenceTimestamp,
            inputBudgetCharacters: profile.inputBudgetCharacters,
            maxOutputTokens: profile.maxOutputTokens,
            costCeilingUSD: profile.costCeilingUSD,
            requestCount: 1,
            authorizedAt: Date(),
            localRequestID: localRequestID
        )
        guard persistence.saveAdmissionReceipt(receipt, for: profile.profileID) else {
            throw C1Error.ioFailed("admission receipt persist failed")
        }

        let snapshot = try harness.snapshot(conversation: conv, prompt: prompt, excerpts: [])
        let adapter = try C1ProviderAdapter(configuration: profile,
                                            urlSession: urlSession,
                                            bearerToken: credential)
        let turn = C1Turn(id: C1ID.next("turn"), conversationID: convID,
                          state: .submitting, localRequestID: localRequestID,
                          createdAt: Date(), updatedAt: Date())
        conv.turns.append(turn)
        conv.messages.append(C1Message(id: C1ID.next("msg"), role: .user,
                                       text: prompt, createdAt: Date()))
        // Persist pending turn THEN sync in-memory (P0-E: successful save first).
        guard persistence.saveResult(conv) else { throw C1Error.ioFailed("save failed") }
        conversations = conversations.map { $0.id == convID ? conv : $0 }

        activeRequestID = localRequestID

        let task = Task<Void, Never> { [weak self] in
            do {
                let result = try await adapter.stream(messages: snapshot.apiMessages())
                await MainActor.run {
                    guard let self else { return }
                    // Request ownership: apply only to the matching conv/turn/request.
                    self.apply(result: result, to: convID, turnID: turn.id,
                               localRequestID: localRequestID)
                }
            } catch is CancellationError {
                await MainActor.run {
                    self?.mark(turnID: turn.id, in: convID, state: .cancelled)
                    self?.activeTask = nil
                    self?.activeRequestID = nil
                }
            } catch {
                // Delivery uncertainty: keep unknownOutcome, never auto-resend,
                // and never claim the server did not infer or was not billed.
                await MainActor.run {
                    self?.mark(turnID: turn.id, in: convID, state: .unknownOutcome)
                    self?.activeTask = nil
                    self?.activeRequestID = nil
                }
            }
        }
        activeTask = task
        try await task.value
        activeTask = nil
        activeRequestID = nil
    }

    func cancel() {
        activeTask?.cancel()
        if admissionHeld { admissionLock.unlock(); admissionHeld = false }
        activeTask = nil
        activeRequestID = nil
        if let id = activeConversationID {
            for i in conversations.indices where conversations[i].id == id {
                for j in conversations[i].turns.indices where conversations[i].turns[j].isUncertain {
                    conversations[i].turns[j].state = .cancelled
                    conversations[i].turns[j].updatedAt = Date()
                }
            }
            if let conv = conversations.first(where: { $0.id == id }) { _ = persistence.saveResult(conv) }
        }
    }

    private func apply(result: C1CompletionResult, to convID: String, turnID: String,
                       localRequestID: String) {
        guard let i = conversations.firstIndex(where: { $0.id == convID }) else { return }
        var conv = conversations[i]
        guard let t = conv.turns.firstIndex(where: { $0.id == turnID }) else { return }
        // Ownership gate: ignore stale callbacks from superseded requests.
        guard conv.turns[t].localRequestID == localRequestID else { return }
        conv.turns[t].state = .completed
        conv.turns[t].providerRequestID = result.providerRequestID
        conv.turns[t].outcome = C1TurnOutcome(
            text: result.text,
            usage: result.usage.map { C1Usage(inputTokens: $0.prompt_tokens,
                                               outputTokens: $0.completion_tokens,
                                               totalTokens: $0.total_tokens,
                                               costAmount: nil, currency: nil) },
            finishedAt: Date())
        conv.turns[t].updatedAt = Date()
        conv.messages.append(C1Message(id: C1ID.next("msg"), role: .assistant,
                                       text: result.text, createdAt: Date()))
        conv.updatedAt = Date()
        guard persistence.saveResult(conv) else {
            state = .error("儲存回覆失敗")
            return
        }
        conversations[i] = conv
    }

    private func mark(turnID: String, in convID: String, state: C1TurnState) -> Bool {
        guard let i = conversations.firstIndex(where: { $0.id == convID }) else { return false }
        var conv = conversations[i]
        guard let t = conv.turns.firstIndex(where: { $0.id == turnID }) else { return false }
        conv.turns[t].state = state
        conv.turns[t].updatedAt = Date()
        // Never claim a terminal/uncertain state in memory unless it is
        // durably persisted; on failure leave memory unchanged so restart
        // reconciliation sees the truthful uncertain turn.
        guard persistence.saveResult(conv) else { return false }
        conversations[i] = conv
        return true
    }
}
