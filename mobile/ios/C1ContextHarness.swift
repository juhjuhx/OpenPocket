import Foundation

// Bounded Context Harness. No RAG, no MCP, no unbounded history.
// Budget unit is Swift Character count (String.count) of the exact serialized
// JSON wire payload — the same bytes used for the API request. There is no
// second string that could drift from what is actually sent.

struct C1ContextHarness {
    let fixedInstruction: String
    let maxCharacters: Int

    init(fixedInstruction: String = "You are OpenPocket, a concise writing and coding assistant.", maxCharacters: Int = 12_000) {
        self.fixedInstruction = fixedInstruction
        self.maxCharacters = maxCharacters
    }

    // The one canonical transformation from selected content to wire messages.
    static func wireMessages(instruction: String,
                             recent: [C1Message],
                             excerpts: [String],
                             prompt: String) -> [[String: String]] {
        var result = [["role": "system", "content": instruction]]
        for m in recent { result.append(["role": m.role.rawValue, "content": m.text]) }
        for e in excerpts { result.append(["role": "system", "content": e]) }
        result.append(["role": "user", "content": prompt])
        return result
    }

    static func serialize(_ messages: [[String: String]]) throws -> String {
        let data = try JSONSerialization.data(withJSONObject: messages, options: [.sortedKeys])
        guard let s = String(data: data, encoding: .utf8) else { throw C1Error.malformedPayload }
        return s
    }

    func snapshot(conversation: C1Conversation, prompt: String, excerpts: [String] = []) throws -> C1ContextSnapshot {
        guard maxCharacters > 0 else {
            throw C1Error.contextBudgetExceeded(part: "maxCharacters", needed: 1, allowed: maxCharacters)
        }

        // Fixed instruction and current prompt are mandatory: never silently drop them.
        let required = try Self.serialize(Self.wireMessages(instruction: fixedInstruction, recent: [], excerpts: [], prompt: prompt))
        guard required.count <= maxCharacters else {
            let instructionOnly = try Self.serialize(Self.wireMessages(instruction: fixedInstruction, recent: [], excerpts: [], prompt: ""))
            if instructionOnly.count > maxCharacters {
                throw C1Error.contextBudgetExceeded(part: "fixed instruction", needed: instructionOnly.count, allowed: maxCharacters)
            }
            throw C1Error.contextBudgetExceeded(part: "current prompt", needed: required.count, allowed: maxCharacters)
        }

        // Canonical retained collection. Truncation edits the message itself,
        // so the snapshot, the API payload and the length all agree.
        var selected: [C1Message] = []
        func payload(for candidate: [C1Message], excerpts ex: [String]) throws -> String {
            try Self.serialize(Self.wireMessages(instruction: fixedInstruction, recent: candidate, excerpts: ex, prompt: prompt))
        }

        // Newest first: on overflow we drop the oldest, never the current prompt.
        for message in Array(conversation.messages.suffix(8)).reversed() {
            var candidate = selected
            candidate.insert(message, at: 0)
            if try payload(for: candidate, excerpts: excerpts).count <= maxCharacters {
                selected = candidate
                continue
            }
            // Try keeping a truncated prefix of this message if any room remains.
            var low = 0, high = message.text.count, best = 0
            while low <= high {
                let mid = (low + high) / 2
                let truncated = C1Message(id: message.id, role: message.role,
                                          text: String(message.text.prefix(mid)), createdAt: message.createdAt)
                var trial = selected
                trial.insert(truncated, at: 0)
                if (try? payload(for: trial, excerpts: excerpts).count) ?? (maxCharacters + 1) <= maxCharacters {
                    best = mid
                    low = mid + 1
                } else {
                    high = mid - 1
                }
            }
            if best > 0 {
                let truncated = C1Message(id: message.id, role: message.role,
                                          text: String(message.text.prefix(best)), createdAt: message.createdAt)
                selected.insert(truncated, at: 0)
            }
            break // older messages cannot fit after this one
        }

        // Excerpts are bounded the same way, after history.
        var keptExcerpts: [String] = []
        for excerpt in excerpts {
            var candidate = keptExcerpts
            candidate.append(excerpt)
            if (try? payload(for: selected, excerpts: candidate).count) ?? (maxCharacters + 1) <= maxCharacters {
                keptExcerpts = candidate
            } else { break }
        }

        let messages = Self.wireMessages(instruction: fixedInstruction, recent: selected, excerpts: keptExcerpts, prompt: prompt)
        let serialized = try Self.serialize(messages)
        guard serialized.count <= maxCharacters else {
            throw C1Error.contextBudgetExceeded(part: "assembled payload", needed: serialized.count, allowed: maxCharacters)
        }
        return C1ContextSnapshot(
            instruction: fixedInstruction,
            recentMessages: selected,
            selectedExcerpts: keptExcerpts,
            prompt: prompt,
            characterCount: serialized.count,
            serializedPayload: serialized
        )
    }
}
