import Foundation

// Native JSON persistence. Does not share the Go Journal v2 binary format.
// Uncertain turns are marked, never auto-resubmitted on relaunch.
// All store mutations are serialized through one queue; a corrupt index is a
// hard error, never coerced into an empty database.

struct C1LoadResult {
    let conversations: [C1Conversation]
    let corruptConversationIDs: [String]
}

enum C1PersistenceError: Error, LocalizedError, Equatable {
    case corruptIndex
    case corruptConversation(String)
    case ioFailed(String)

    var errorDescription: String? {
        switch self {
        case .corruptIndex: return "Conversation index is corrupt; refusing to overwrite it."
        case .corruptConversation(let id): return "Conversation \(id) is corrupt."
        case .ioFailed(let m): return "Storage I/O failed: \(m)"
        }
    }
}

final class C1Persistence {
    let directory: URL
    private let queue = DispatchQueue(label: "OpenPocket.C1.persistence")

    init(directory: URL) { self.directory = directory }

    private var indexURL: URL { directory.appendingPathComponent("conversations.json") }
    private func fileURL(for id: String) -> URL { directory.appendingPathComponent("conversation-\(id).json") }

    // Internal helpers assume the caller holds `queue`.
    private func readIndexIDsLocked() throws -> [String] {
        guard FileManager.default.fileExists(atPath: indexURL.path) else { return [] }
        let data: Data
        do { data = try Data(contentsOf: indexURL) }
        catch { throw C1PersistenceError.ioFailed(error.localizedDescription) }
        do { return try JSONDecoder().decode([String].self, from: data) }
        catch { throw C1PersistenceError.corruptIndex }
    }

    private func loadLocked() throws -> C1LoadResult {
        let ids = try readIndexIDsLocked()
        var conversations: [C1Conversation] = []
        var corrupt: [String] = []
        for id in ids {
            let url = fileURL(for: id)
            guard FileManager.default.fileExists(atPath: url.path) else { corrupt.append(id); continue }
            do {
                let data = try Data(contentsOf: url)
                conversations.append(try JSONDecoder().decode(C1Conversation.self, from: data))
            } catch { corrupt.append(id) }
        }
        return C1LoadResult(conversations: conversations, corruptConversationIDs: corrupt)
    }

    func loadResult() throws -> C1LoadResult { try queue.sync { try loadLocked() } }

    func load() -> [C1Conversation] { (try? loadResult())?.conversations ?? [] }

    func save(_ conversation: C1Conversation) throws {
        try queue.sync {
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
            let record = try JSONEncoder().encode(conversation)
            var ids = try readIndexIDsLocked()
            if !ids.contains(conversation.id) { ids.append(conversation.id) }
            let indexData = try JSONEncoder().encode(ids)
            try record.write(to: fileURL(for: conversation.id), options: .atomic)
            do { try indexData.write(to: indexURL, options: .atomic) }
            catch {
                try? FileManager.default.removeItem(at: fileURL(for: conversation.id))
                throw C1PersistenceError.ioFailed(error.localizedDescription)
            }
        }
    }

    @discardableResult
    func saveResult(_ conversation: C1Conversation) -> Bool { do { try save(conversation); return true } catch { return false } }

    func delete(id: String) throws {
        try queue.sync {
            let ids = try readIndexIDsLocked()
            let data = try JSONEncoder().encode(ids.filter { $0 != id })
            try data.write(to: indexURL, options: .atomic)
            try? FileManager.default.removeItem(at: fileURL(for: id))
        }
    }

    @discardableResult
    func deleteResult(id: String) -> Bool { do { try delete(id: id); return true } catch { return false } }

    func exportJSON(for conversation: C1Conversation) throws -> Data { try JSONEncoder().encode(conversation) }
    func exportResult(for conversation: C1Conversation) -> Data? { try? exportJSON(for: conversation) }

    func reconcileUncertainTurns() throws -> Int {
        try queue.sync {
            let result = try loadLocked()
            var flagged = 0
            for var conversation in result.conversations {
                for i in conversation.turns.indices where conversation.turns[i].isUncertain {
                    conversation.turns[i].state = .unknownOutcome
                    flagged += 1
                }
                try JSONEncoder().encode(conversation).write(to: fileURL(for: conversation.id), options: .atomic)
            }
            return flagged
        }
    }

    @discardableResult
    func reconcileResult() -> Int { (try? reconcileUncertainTurns()) ?? 0 }

    func cleanupForTesting() { try? FileManager.default.removeItem(at: directory) }
}
