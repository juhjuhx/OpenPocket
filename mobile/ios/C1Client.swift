import Foundation
import Combine

// Direct Provider client. Owns the local conversation list, the bounded
// context harness, one in-flight request, and persistence. No local OpenCode
// runtime, no home server, no inference engine. A live turn is sent only when
// the caller explicitly authorizes it and the profile's price is verified.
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

    let configuration: C1ProviderConfiguration
    private let persistence: C1Persistence
    private let harness: C1ContextHarness
    private var activeTask: Task<Void, Never>?

    init(configuration: C1ProviderConfiguration, persistence: C1Persistence) {
        self.configuration = configuration
        self.persistence = persistence
        self.harness = C1ContextHarness(maxCharacters: configuration.maxContextCharacters)
    }

    func bootstrap() {
        state = .loading
        do {
            let result = try persistence.loadResult()
            conversations = result.conversations
            _ = try persistence.reconcileUncertainTurns()
            conversations = (try? persistence.loadResult().conversations) ?? result.conversations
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
        return conv
    }

    func select(id: String) { activeConversationID = id }

    func delete(id: String) {
        guard persistence.deleteResult(id: id) else {
            state = .error("刪除對話失敗")
            return
        }
        if activeConversationID == id { activeConversationID = nil }
        conversations.removeAll { $0.id == id }
    }

    func exportJSON(for id: String) -> Data? {
        guard let conv = conversations.first(where: { $0.id == id }) else { return nil }
        return persistence.exportResult(for: conv)
    }

    // A live turn requires: explicit authorization, a verified price, and a
    // credential in Keychain bound to this exact provider profile. No fixture
    // or fallback is ever used as a successful answer.
    func send(prompt: String,
              profile: C1ProviderConfiguration,
              authorizeLive: Bool,
              credential: String,
              urlSession: URLSession) async throws {
        guard authorizeLive else { throw C1Error.liveInferenceNotAuthorized }
        guard profile.costVerified else { throw C1Error.costUnverified }
        guard let convID = activeConversationID,
              var conv = conversations.first(where: { $0.id == convID }) else {
            throw C1Error.malformedPayload
        }

        let snapshot = try harness.snapshot(conversation: conv, prompt: prompt, excerpts: [])
        let adapter = try C1ProviderAdapter(configuration: profile,
                                            urlSession: urlSession,
                                            bearerToken: credential)
        let turn = C1Turn(id: C1ID.next("turn"), conversationID: convID,
                          state: .submitting, localRequestID: C1ID.next("req"),
                          createdAt: Date(), updatedAt: Date())
        conv.turns.append(turn)
        conv.messages.append(C1Message(id: C1ID.next("msg"), role: .user,
                                       text: prompt, createdAt: Date()))
        guard persistence.saveResult(conv) else { throw C1Error.ioFailed("save failed") }

        let task = Task<Void, Never> { [weak self] in
            do {
                let result = try await adapter.stream(messages: snapshot.apiMessages())
                await MainActor.run {
                    guard let self else { return }
                    self.apply(result: result, to: convID, turnID: turn.id)
                }
            } catch is CancellationError {
                await MainActor.run { self?.mark(turnID: turn.id, in: convID, state: .cancelled) }
            } catch {
                // Do not distinguish delivery uncertainty as success; keep it
                // unknown and never auto-resend on relaunch.
                await MainActor.run { self?.mark(turnID: turn.id, in: convID, state: .unknownOutcome) }
            }
        }
        activeTask = task
        await task.value
        activeTask = nil
    }

    func cancel() {
        activeTask?.cancel()
        activeTask = nil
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

    private func apply(result: C1CompletionResult, to convID: String, turnID: String) {
        guard let i = conversations.firstIndex(where: { $0.id == convID }) else { return }
        var conv = conversations[i]
        guard let t = conv.turns.firstIndex(where: { $0.id == turnID }) else { return }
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

    private func mark(turnID: String, in convID: String, state: C1TurnState) {
        guard let i = conversations.firstIndex(where: { $0.id == convID }) else { return }
        var conv = conversations[i]
        guard let t = conv.turns.firstIndex(where: { $0.id == turnID }) else { return }
        conv.turns[t].state = state
        conv.turns[t].updatedAt = Date()
        _ = persistence.saveResult(conv)
        conversations[i] = conv
    }
}
