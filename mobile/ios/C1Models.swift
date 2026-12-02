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
    var text: String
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

struct C1ProviderCapabilities: Codable, Equatable {
    let supportsStreaming: Bool
    let supportsUsage: Bool
    let verifiedPrice: Bool

    static let `default` = C1ProviderCapabilities(supportsStreaming: true, supportsUsage: true, verifiedPrice: false)
}

// Direct Provider configuration: no hardcoded endpoint or model. Every profile
// is explicit about origin, credential reference, limits and verified cost.
// costVerified is NOT a price claim by itself: it must be backed by
// priceEvidenceTimestamp and an actual verified price/cost ceiling.
struct C1ProviderConfiguration: Codable, Equatable {
    let profileID: String
    let baseURL: URL
    let modelID: String
    let credentialAccount: String
    let maxContextCharacters: Int
    let requestLimit: Int
    let capabilities: C1ProviderCapabilities
    let costVerified: Bool
    let priceEvidenceTimestamp: Date?
    let inputBudgetCharacters: Int
    let maxOutputTokens: Int
    let costCeilingUSD: Double?

    init(profileID: String,
         baseURL: URL,
         modelID: String,
         credentialAccount: String,
         maxContextCharacters: Int = 12_000,
         requestLimit: Int = 1,
         capabilities: C1ProviderCapabilities = .default,
         costVerified: Bool = false,
         priceEvidenceTimestamp: Date? = nil,
         inputBudgetCharacters: Int = 12_000,
         maxOutputTokens: Int = 128,
         costCeilingUSD: Double? = nil) {
        self.profileID = profileID
        self.baseURL = baseURL
        self.modelID = modelID
        self.credentialAccount = credentialAccount
        self.maxContextCharacters = maxContextCharacters
        self.requestLimit = max(1, requestLimit)
        self.capabilities = capabilities
        self.costVerified = costVerified
        self.priceEvidenceTimestamp = priceEvidenceTimestamp
        self.inputBudgetCharacters = max(0, inputBudgetCharacters)
        self.maxOutputTokens = max(1, maxOutputTokens)
        self.costCeilingUSD = costCeilingUSD
    }

    /// Returns true only when cost is verified AND backed by a price evidence timestamp.
    var priceProofComplete: Bool { costVerified && priceEvidenceTimestamp != nil }

    /// Returns true when this profile is eligible for a live turn: authorized,
    /// price verified with evidence, within the single-request limit, within the
    /// hard output cap, and at zero test cost. Any violation fails closed.
    var admissionEligible: Bool {
        costVerified
        && priceProofComplete
        && requestLimit == 1
        && maxOutputTokens >= 1 && maxOutputTokens <= 128
        && (costCeilingUSD ?? 0.0) <= 0.0
    }
}

// Admission receipt persisted once before any live network request. A request
// count of one makes the profile single-in-flight by construction.
struct C1AdmissionReceipt: Codable, Equatable {
    let profileID: String
    let endpointOrigin: String
    let modelID: String
    let priceVerified: Bool
    let priceEvidenceTimestamp: Date?
    let inputBudgetCharacters: Int
    let maxOutputTokens: Int
    let costCeilingUSD: Double?
    let requestCount: Int
    let authorizedAt: Date
    let localRequestID: String
    let authorizationID: String = UUID().uuidString
    let remaining: Int = 0
}

/// Non-secret price evidence for a product provider profile. Only the digest
/// (and expiry) is persisted alongside the profile; raw pricing pages are not
/// stored. `costVerified` must be derived from this evidence, never from a
/// user toggle or a model name containing "free".
struct C1PriceProof: Codable, Equatable {
    let providerID: String
    let profileID: String
    let canonicalOrigin: String
    let baseEndpoint: URL
    let exactModelID: String
    let inputPriceUSD: Double
    let outputPriceUSD: Double
    let additionalRequestFeesUSD: Double
    let currency: String
    let sourceURL: URL
    let verifiedAt: Date
    let expiresAt: Date?
    let pricingEvidenceDigest: String

    var isExpired: Bool {
        guard let expiresAt else { return true }
        return Date() > expiresAt
    }

    /// Estimate only — never substitutes for an actual provider invoice.
    func estimatedCostUSD(inputCharacters: Int, outputCharacters: Int) -> Double {
        let inputUnits = max(0, inputCharacters) / 1_000
        let outputUnits = max(0, outputCharacters) / 1_000
        return Double(inputUnits) * inputPriceUSD
            + Double(outputUnits) * outputPriceUSD
            + additionalRequestFeesUSD
    }

    func matches(profileID: String, modelID: String, baseEndpoint: URL) -> Bool {
        self.profileID == profileID
            && self.exactModelID == modelID
            && self.baseEndpoint.host == baseEndpoint.host
            && self.baseEndpoint.scheme == baseEndpoint.scheme
    }
}

// Budget unit is explicitly Swift Character count (String.count), NOT tokens
// and NOT UTF-8 bytes. The canonical serialized payload is the single source
// of truth for both the API body and characterCount.
struct C1ContextSnapshot: Codable, Equatable {
    let instruction: String
    let recentMessages: [C1Message]
    let selectedExcerpts: [String]
    let prompt: String
    let characterCount: Int
    let serializedPayload: String

    init(instruction: String,
         recentMessages: [C1Message],
         selectedExcerpts: [String],
         prompt: String,
         characterCount: Int,
         serializedPayload: String) {
        self.instruction = instruction
        self.recentMessages = recentMessages
        self.selectedExcerpts = selectedExcerpts
        self.prompt = prompt
        self.characterCount = characterCount
        self.serializedPayload = serializedPayload
    }

    // The exact ordered message array sent to the provider. Built from the
    // same canonical collection used for characterCount.
    func apiMessages() -> [[String: String]] {
        var result = [["role": "system", "content": instruction]]
        for m in recentMessages { result.append(["role": m.role.rawValue, "content": m.text]) }
        for e in selectedExcerpts { result.append(["role": "system", "content": e]) }
        result.append(["role": "user", "content": prompt])
        return result
    }
}

enum C1Error: Error, LocalizedError, Equatable {
    case missingCredentials
    case credentialOriginMismatch
    case runtimeRejected(Int)
    case rateLimited
    case serverError(Int)
    case transportFailed(String)
    case malformedPayload
    case incompleteStream
    case costUnverified
    case cancelled
    case contextBudgetExceeded(part: String, needed: Int, allowed: Int)
    case corruptIndex
    case corruptConversation(String)
    case ioFailed(String)
    case liveInferenceNotAuthorized

    var errorDescription: String? {
        switch self {
        case .missingCredentials: return "No credential is stored for this provider profile."
        case .credentialOriginMismatch: return "Credential was not forwarded: provider origin does not match the profile."
        case .runtimeRejected(let code): return "Provider rejected the request (HTTP \(code))."
        case .rateLimited: return "Provider rate limit reached."
        case .serverError(let code): return "Provider server error (HTTP \(code))."
        case .transportFailed(let message): return "Transport failed: \(message)"
        case .malformedPayload: return "Provider returned a malformed payload."
        case .incompleteStream: return "The response stream ended before completion."
        case .costUnverified: return "Price could not be verified; routing stopped."
        case .cancelled: return "The request was cancelled."
        case .contextBudgetExceeded(let part, let needed, let allowed):
            return "Context budget exceeded by \(part): needs \(needed) characters, allowed \(allowed)."
        case .corruptIndex: return "Conversation index is corrupt; refusing to overwrite it."
        case .corruptConversation(let id): return "Conversation \(id) is corrupt."
        case .ioFailed(let message): return "Storage I/O failed: \(message)"
        case .liveInferenceNotAuthorized: return "Live model inference is not authorized for this profile."
        }
    }
}

// MARK: - OpenAI-compatible wire contracts (Direct Provider)

struct C1ChatRequest: Codable, Equatable {
    let model: String
    let messages: [[String: String]]
    let stream: Bool
    let maxTokens: Int

    enum CodingKeys: String, CodingKey {
        case model, messages, stream
        case maxTokens = "max_tokens"
    }
}

struct C1ChatMessageWire: Codable, Equatable {
    let role: String
    let content: String?
}

struct C1ChatChoiceWire: Codable, Equatable {
    let index: Int
    let message: C1ChatMessageWire?
    let finish_reason: String?
}

struct C1UsageWire: Codable, Equatable {
    let prompt_tokens: Int?
    let completion_tokens: Int?
    let total_tokens: Int?
}

struct C1ChatResponseWire: Codable, Equatable {
    let id: String?
    let model: String?
    let choices: [C1ChatChoiceWire]
    let usage: C1UsageWire?
}

struct C1ReasoningWire: Codable, Equatable {
    let text: String?
}

struct C1DeltaWire: Codable, Equatable {
    let role: String?
    let content: String?
    let reasoning: C1ReasoningWire?
}

struct C1DeltaChoiceWire: Codable, Equatable {
    let index: Int
    let delta: C1DeltaWire
    let finish_reason: String?
}

struct C1SSEChunkWire: Codable, Equatable {
    let id: String?
    let model: String?
    let choices: [C1DeltaChoiceWire]?
    let usage: C1UsageWire?
}

// Historical OpenCode read-api session shape retained for offline decoding
// tests only. The Runtime client itself was removed from the Direct Provider
// execution path in R15; envelopes live in C1ProviderAPI.swift.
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

enum C1ID {
    static func next(_ prefix: String) -> String {
        "\(prefix)_\(UUID().uuidString.replacingOccurrences(of: "-", with: "").prefix(16))"
    }
}
