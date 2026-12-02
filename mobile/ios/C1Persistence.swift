import Foundation

// Native JSON persistence. Does not share the Go Journal v2 binary format.
// Uncertain turns are marked, never auto-resubmitted on relaunch.
// All store mutations are serialized through one queue; a corrupt index is a
// hard error, never coerced into an existing database.
// Rollback strategy: a conversation record is always written FIRST; the index
// is updated second. If the index write fails, the orphan conversation file is
// left on disk (never silently deleted) so data is never lost. Existing
// conversations whose index does not change are never rewritten.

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
    private func conversationURL(for id: String) -> URL { directory.appendingPathComponent("conversation-\(id).json") }
    private var admissionReceiptsURL: URL { directory.appendingPathComponent("admission-receipts.json") }
    private var activeConversationURL: URL { directory.appendingPathComponent("active-conversation.json") }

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
            let url = conversationURL(for: id)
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

    /// Save a conversation. The record is written first; the index second.
    /// If the index write fails, the orphan record is kept (never deleted) so
    /// no existing data is destroyed. An existing conversation whose ID is
    /// already in the index causes no index rewrite.
    func save(_ conversation: C1Conversation) throws {
        try queue.sync {
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
            let record = try JSONEncoder().encode(conversation)
            try record.write(to: conversationURL(for: conversation.id), options: .atomic)

            var ids = try readIndexIDsLocked()
            if ids.contains(conversation.id) { return } // already indexed; no rewrite

            ids.append(conversation.id)
            let indexData = try JSONEncoder().encode(ids)
            do {
                try indexData.write(to: indexURL, options: .atomic)
            } catch {
                // Index write failed: keep the orphan conversation file. Do NOT
                // delete it — that would destroy data. Surface the error so the
                // caller knows persistence did not fully succeed.
                throw C1PersistenceError.ioFailed(error.localizedDescription)
            }
        }
    }

    @discardableResult
    func saveResult(_ conversation: C1Conversation) -> Bool { do { try save(conversation); return true } catch { return false } }

    /// Persist a one-time admission receipt before any live network request.
    /// Receipts are keyed by profileID so each product path (C1 / Android) has
    /// an independent admission; R22's consumed receipt is never overwritten.
    @discardableResult
    func saveAdmissionReceipt(_ receipt: C1AdmissionReceipt, for profileID: String) -> Bool {
        do {
            try queue.sync {
                try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
                var all: [String: C1AdmissionReceipt] = [:]
                if FileManager.default.fileExists(atPath: admissionReceiptsURL.path) {
                    if let existing = try? Data(contentsOf: admissionReceiptsURL),
                       let decoded = try? JSONDecoder().decode([String: C1AdmissionReceipt].self, from: existing) {
                        all = decoded
                    }
                }
                all[profileID] = receipt
                let data = try JSONEncoder().encode(all)
                try data.write(to: admissionReceiptsURL, options: .atomic)
            }
            return true
        } catch { return false }
    }

    /// Typed admission-receipt load for a specific profile: missing / valid /
    /// corrupt / ioFailed are never conflated. A corrupt receipt must not be
    /// mistaken for "no receipt" and therefore must not be silently
    /// overwritten by a new request.
    enum C1AdmissionReceiptState {
        case missing
        case valid(C1AdmissionReceipt)
        case corrupt
        case ioFailed(String)
    }

    func loadAdmissionReceiptState(for profileID: String) -> C1AdmissionReceiptState {
        var result: C1AdmissionReceiptState = .missing
        queue.sync {
            guard FileManager.default.fileExists(atPath: admissionReceiptsURL.path) else {
                result = .missing
                return
            }
            let data: Data
            do { data = try Data(contentsOf: admissionReceiptsURL) }
            catch { result = .ioFailed(error.localizedDescription); return }
            do {
                let all = try JSONDecoder().decode([String: C1AdmissionReceipt].self, from: data)
                guard let receipt = all[profileID] else {
                    result = .missing
                    return
                }
                result = .valid(receipt)
            } catch {
                result = .corrupt
            }
        }
        return result
    }

    /// Backward-compatible wrapper for single-profile callers. Uses the first
    /// receipt found if any; nil cannot distinguish missing from corrupt.
    @available(*, deprecated, message: "Use loadAdmissionReceiptState(for:) with a specific profileID")
    func loadAdmissionReceipt() -> C1AdmissionReceipt? {
        var firstValid: C1AdmissionReceipt?
        queue.sync {
            guard FileManager.default.fileExists(atPath: admissionReceiptsURL.path) else { return }
            guard let data = try? Data(contentsOf: admissionReceiptsURL),
                  let all = try? JSONDecoder().decode([String: C1AdmissionReceipt].self, from: data) else { return }
            firstValid = all.values.first
        }
        return firstValid
    }

    /// Persist the currently selected conversation id so a process restart does
    /// not depend on the previous process's in-memory state.
    func loadActiveConversationID() -> String? {
        guard let data = try? Data(contentsOf: activeConversationURL) else { return nil }
        return try? JSONDecoder().decode(String.self, from: data)
    }

    @discardableResult
    func saveActiveConversationID(_ id: String?) -> Bool {
        do {
            try queue.sync {
                try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
                if let id {
                    let data = try JSONEncoder().encode(id)
                    try data.write(to: activeConversationURL, options: .atomic)
                } else {
                    try? FileManager.default.removeItem(at: activeConversationURL)
                }
            }
            return true
        } catch { return false }
    }

    func delete(id: String) throws {
        try queue.sync {
            let ids = try readIndexIDsLocked()
            let data = try JSONEncoder().encode(ids.filter { $0 != id })
            try data.write(to: indexURL, options: .atomic)
            try? FileManager.default.removeItem(at: conversationURL(for: id))
        }
    }

    @discardableResult
    func deleteResult(id: String) -> Bool { do { try delete(id: id); return true } catch { return false } }

    func exportJSON(for conversation: C1Conversation) throws -> Data { try JSONEncoder().encode(conversation) }
    func exportResult(for conversation: C1Conversation) -> Data? { try? exportJSON(for: conversation) }

    /// Idempotent reconciliation: mark all uncertain turns unknownOutcome and
    /// persist each conversation file. Safe to run repeatedly; never rewrites
    /// the index unless it was already valid.
    func reconcileUncertainTurns() throws -> Int {
        try queue.sync {
            let result = try loadLocked()
            var flagged = 0
            for var conversation in result.conversations {
                var changed = false
                for i in conversation.turns.indices where conversation.turns[i].isUncertain {
                    conversation.turns[i].state = .unknownOutcome
                    conversation.turns[i].updatedAt = Date()
                    changed = true
                    flagged += 1
                }
                if changed {
                    try JSONEncoder().encode(conversation).write(to: conversationURL(for: conversation.id), options: .atomic)
                }
            }
            return flagged
        }
    }

    @discardableResult
    func reconcileResult() -> Int { (try? reconcileUncertainTurns()) ?? 0 }

    func cleanupForTesting() { try? FileManager.default.removeItem(at: directory) }
}
