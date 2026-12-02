import Foundation

// Atomic, native JSON persistence. Does not share the Go Journal v2 binary format.
// Uncertain turns are marked, never auto-resubmitted on relaunch.

struct C1Persistence {
    let directory: URL

    init(directory: URL) {
        self.directory = directory
    }

    private var indexURL: URL { directory.appendingPathComponent("conversations.json") }
    private func fileURL(for id: String) -> URL {
        directory.appendingPathComponent("conversation-\(id).json")
    }

    func load() -> [C1Conversation] {
        guard let data = try? Data(contentsOf: indexURL),
              let ids = try? JSONDecoder().decode([String].self, from: data) else { return [] }
        return ids.compactMap { id in
            guard let d = try? Data(contentsOf: fileURL(for: id)),
                  let c = try? JSONDecoder().decode(C1Conversation.self, from: d) else { return nil }
            return c
        }
    }

    @discardableResult
    func save(_ conversation: C1Conversation) -> Bool {
        do {
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
            let encoder = JSONEncoder()
            let data = try encoder.encode(conversation)
            // Atomic write: no partially written record.
            try data.write(to: fileURL(for: conversation.id), options: .atomic)
            var ids = load().map { $0.id }
            if !ids.contains(conversation.id) { ids.append(conversation.id) }
            let indexData = try encoder.encode(ids)
            try indexData.write(to: indexURL, options: .atomic)
            return true
        } catch {
            return false
        }
    }

    @discardableResult
    func delete(id: String) -> Bool {
        do {
            try FileManager.default.removeItem(at: fileURL(for: id))
            let ids = load().map { $0.id }.filter { $0 != id }
            let data = try JSONEncoder().encode(ids)
            try data.write(to: indexURL, options: .atomic)
            return true
        } catch {
            return false
        }
    }

    // Export omits credentials by construction: only conversation content is encoded.
    func exportJSON(for conversation: C1Conversation) -> Data? {
        try? JSONEncoder().encode(conversation)
    }

    // On relaunch, mark any turn with an uncertain state as interrupted/unknown;
    // never replay it. Returns the number of turns that were flagged.
    @discardableResult
    func reconcileUncertainTurns() -> Int {
        var flagged = 0
        for var conversation in load() {
            for i in conversation.turns.indices where conversation.turns[i].isUncertain {
                conversation.turns[i].state = .unknownOutcome
                flagged += 1
            }
            save(conversation)
        }
        return flagged
    }
}
