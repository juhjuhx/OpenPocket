import XCTest
@testable import OpenPocket

// XCTest cases mirroring the headless assertion runner in tests/main.swift.
// These compile only with a real Xcode/iOS SDK toolchain; no live provider and
// no credentials are used. Fixtures exercise pure data contracts only.

final class C1ContextHarnessTests: XCTestCase {
    func testOversizedHistoryRespectsBudget() throws {
        var conv = C1Conversation(id: "a", title: "t", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        conv.messages.append(C1Message(id: "old", role: .user, text: String(repeating: "x", count: 2000), createdAt: Date()))
        let snap = try C1ContextHarness(maxCharacters: 500).snapshot(conversation: conv, prompt: "hello")
        XCTAssertLessThanOrEqual(snap.characterCount, 500)
        XCTAssertEqual(snap.characterCount, snap.serializedPayload.count)
        XCTAssertTrue(snap.recentMessages.allSatisfy { $0.text.count <= 480 })
    }

    func testOversizedPromptThrowsTypedError() {
        let conv = C1Conversation(id: "b", title: "t", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        XCTAssertThrowsError(try C1ContextHarness(maxCharacters: 500)
            .snapshot(conversation: conv, prompt: String(repeating: "p", count: 1000))) { error in
            guard case C1Error.contextBudgetExceeded(let part, _, _) = error else {
                return XCTFail("expected contextBudgetExceeded, got \(error)")
            }
            XCTAssertEqual(part, "current prompt")
        }
    }

    func testSerializedPayloadMatchesReport() throws {
        var conv = C1Conversation(id: "c", title: "t", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        for i in 0..<6 { conv.messages.append(C1Message(id: "m\(i)", role: .user, text: String(repeating: "y", count: 300), createdAt: Date())) }
        let snap = try C1ContextHarness(maxCharacters: 800).snapshot(conversation: conv, prompt: "go")
        XCTAssertLessThanOrEqual(snap.serializedPayload.count, 800)
        XCTAssertEqual(snap.apiMessages().count, 2 + snap.recentMessages.count + snap.selectedExcerpts.count)
    }
}

final class C1PersistenceTests: XCTestCase {
    private func tempDir() -> URL {
        URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("c1test-\(UUID().uuidString)")
    }

    func testCorruptIndexNeverOverwritten() {
        let dir = tempDir()
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        let idx = dir.appendingPathComponent("conversations.json")
        try? Data("not json".utf8).write(to: idx)
        let store = C1Persistence(directory: dir)
        XCTAssertThrowsError(try store.loadResult())
        let conv = C1Conversation(id: "c", title: "c", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        XCTAssertFalse(store.saveResult(conv))
        XCTAssertEqual(try? String(contentsOf: idx, encoding: .utf8), "not json")
        store.cleanupForTesting()
    }

    func testUncertainTurnsFlaggedOnReconcile() {
        let dir = tempDir()
        let store = C1Persistence(directory: dir)
        let turn = C1Turn(id: "t", conversationID: "c", state: .streaming, localRequestID: "l", createdAt: Date(), updatedAt: Date())
        let conv = C1Conversation(id: "c1", title: "r", messages: [], turns: [turn], createdAt: Date(), updatedAt: Date())
        XCTAssertTrue(store.saveResult(conv))
        XCTAssertEqual(store.reconcileResult(), 1)
        XCTAssertEqual(store.load().first?.turns.first?.state, .unknownOutcome)
        store.cleanupForTesting()
    }

    func testConcurrentSavesKeepBothIds() {
        let dir = tempDir()
        let store = C1Persistence(directory: dir)
        let a = C1Conversation(id: "a", title: "a", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        let b = C1Conversation(id: "b", title: "b", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        DispatchQueue.concurrentPerform(iterations: 2) { i in _ = store.saveResult(i == 0 ? a : b) }
        XCTAssertEqual(store.load().count, 2)
        store.cleanupForTesting()
    }

    func testExportOmitsCredentials() throws {
        let conv = C1Conversation(id: "c", title: "e", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        let data = try C1Persistence(directory: tempDir()).exportJSON(for: conv)
        let s = String(data: data, encoding: .utf8) ?? ""
        XCTAssertFalse(s.localizedCaseInsensitiveContains("authorization"))
        XCTAssertFalse(s.localizedCaseInsensitiveContains("password"))
    }
}

final class C1ProviderAdapterTests: XCTestCase {
    func testNonHTTPSOriginRejected() {
        let cfg = C1ProviderConfiguration(profileID: "p", baseURL: URL(string: "http://api.example.invalid/v1")!,
                                          modelID: "m", credentialAccount: "k", requestLimit: 1,
                                          maxContextCharacters: 100, capabilities: .default, costVerified: false)
        XCTAssertThrowsError(try C1ProviderAdapter(configuration: cfg,
                                                    urlSession: URLSession.shared, bearerToken: "x"))
    }
}
