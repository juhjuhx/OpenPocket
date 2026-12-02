import Foundation

// Lightweight, bounded Context Harness. No RAG, no MCP, no unbounded history.
// Produces a deterministic, capped snapshot so the same message is injected once.

struct C1ContextHarness {
    let fixedInstruction: String
    let maxCharacters: Int

    init(fixedInstruction: String = "You are OpenPocket, a concise writing and coding assistant.", maxCharacters: Int = 12_000) {
        self.fixedInstruction = fixedInstruction
        self.maxCharacters = maxCharacters
    }

    func snapshot(conversation: C1Conversation, prompt: String, excerpts: [String] = []) -> C1ContextSnapshot {
        let recent = Array(conversation.messages.suffix(8))
        var parts: [String] = [fixedInstruction]
        parts.append(contentsOf: recent.map { "\($0.role.rawValue): \($0.text)" })
        parts.append(contentsOf: excerpts)
        parts.append("user: \(prompt)")

        // Truncate from the oldest injected content first, never the current prompt.
        let current = "user: \(prompt)"
        var kept: [String] = []
        var total = current.count
        for part in parts.dropLast().reversed() {
            if total + part.count + 1 <= maxCharacters {
                kept.insert(part, at: 0)
                total += part.count + 1
            }
        }
        var result = kept
        result.append(current)
        let joined = result.joined(separator: "\n")
        return C1ContextSnapshot(
            instruction: fixedInstruction,
            recentMessages: recent,
            selectedExcerpts: excerpts,
            prompt: prompt,
            characterCount: joined.count
        )
    }
}
