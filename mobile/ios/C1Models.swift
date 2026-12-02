import Foundation

// C1 concept contracts. These mirror OpenPocket's Task/Request/Turn/Admission/Outcome
// semantics without adopting the Go Journal v2 on-disk format.

enum C1Role: String, Codable {
    case user
    case assistant
    case system
}

struct C1Message: Codable, Equatable, Identifiable {
    let id: String
    let role: C1Role
    let text: String
    let createdAt: Date
}

enum C1TurnState: String, Codable {
    case idle
    case submitting
    case streaming
    case completed
    case failed
    case cancelled
    case interrupted
    case unknownOutcome
}

struct C1Turn: Codable, Equatable, Identifiable {
    let id: String
    let conversationID: String
    var state: C1TurnState
    let localRequestID: String
    var providerRequestID: String?
    var outcome: C1TurnOutcome?
    let createdAt: Date
    var updatedAt: Date

    // An uncertain terminal state must never be replayed automatically on relaunch.
    var isUncertain: Bool {
        state == .submitting || state == .streaming || state == .interrupted || state == .unknownOutcome
    }
}

struct C1TurnOutcome: Codable, Equatable {
    let text: String
    let usage: C1Usage?
    let finishedAt: Date
}

struct C1Usage: Codable, Equatable {
    let inputTokens: Int?
    let outputTokens: Int?
    let totalTokens: Int?
    let costAmount: Double?
    let currency: String?

    // Honest reporting: an absent or unverifiable price is not zero.
    var costVerified: Bool { costAmount != nil && currency != nil }
}

struct C1Conversation: Codable, Equatable, Identifiable {
    let id: String
    var title: String
    var messages: [C1Message]
    var turns: [C1Turn]
    let createdAt: Date
    var updatedAt: Date
}

struct C1ProviderConfiguration: Codable, Equatable {
    let profileID: String
    let baseURL: URL
    let modelID: String
    let credentialAccount: String
    let maxContextCharacters: Int

    init(profileID: String, baseURL: URL, modelID: String, credentialAccount: String, maxContextCharacters: Int = 12_000) {
        self.profileID = profileID
        self.baseURL = baseURL
        self.modelID = modelID
        self.credentialAccount = credentialAccount
        self.maxContextCharacters = maxContextCharacters
    }
}

struct C1ProviderCapabilities: Codable, Equatable {
    let supportsStreaming: Bool
    let supportsUsage: Bool
    let verifiedPrice: Bool
}

struct C1ContextSnapshot: Codable, Equatable {
    let instruction: String
    let recentMessages: [C1Message]
    let selectedExcerpts: [String]
    let prompt: String
    let characterCount: Int

    init(instruction: String, recentMessages: [C1Message], selectedExcerpts: [String], prompt: String, characterCount: Int) {
        self.instruction = instruction
        self.recentMessages = recentMessages
        self.selectedExcerpts = selectedExcerpts
        self.prompt = prompt
        self.characterCount = characterCount
    }
}

enum C1Error: Error, LocalizedError, Equatable {
    case missingCredentials
    case runtimeRejected(Int)
    case rateLimited
    case serverError(Int)
    case transportFailed(String)
    case malformedPayload
    case incompleteStream
    case costUnverified
    case cancelled

    var errorDescription: String? {
        switch self {
        case .missingCredentials: return "No credential is stored for this provider profile."
        case .runtimeRejected(let code): return "Provider rejected the request (HTTP \(code))."
        case .rateLimited: return "Provider rate limit reached."
        case .serverError(let code): return "Provider server error (HTTP \(code))."
        case .transportFailed(let message): return "Transport failed: \(message)"
        case .malformedPayload: return "Provider returned a malformed payload."
        case .incompleteStream: return "The response stream ended before completion."
        case .costUnverified: return "Price could not be verified; routing stopped."
        case .cancelled: return "The request was cancelled."
        }
    }
}

// OpenCode 2.4.2 wire contract. The real API wraps collections in {"data": ...}.
// Keeping the wrapper explicit prevents the "decode bare array" bug that a
// source-only client would otherwise ship unverified.

struct C1ProviderSession: Codable, Equatable, Identifiable {
    let id: String
    let projectID: String?
    let agent: String?
    let title: String?
    let model: C1ProviderModel?
    let cost: Double?
    let time: C1ProviderTime?
}

struct C1ProviderModel: Codable, Equatable {
    let id: String
    let providerID: String?
    let variant: String?
}

struct C1ProviderTime: Codable, Equatable {
    let created: Double?
    let updated: Double?
}

struct C1SessionListEnvelope: Codable, Equatable {
    let data: [C1ProviderSession]
}

struct C1SessionEnvelope: Codable, Equatable {
    let data: C1ProviderSession
}

// Stable identifiers without relying on UIKit.
enum C1ID {
    static func next(_ prefix: String) -> String {
        "\(prefix)_\(UUID().uuidString.replacingOccurrences(of: "-", with: "").prefix(16))"
    }
}
