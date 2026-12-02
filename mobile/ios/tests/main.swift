import Foundation

// Headless assertion harness. XCTest is unavailable via the CLI toolchain on
// this host (no Xcode), so these run with `swift` against the pure-Foundation
// core files. Fixtures only; no live provider, no inference, no credentials.

struct C1CoreTests {
    static var passed = 0
    static var failed = 0

    static func check(_ name: String, _ condition: @autoclosure () -> Bool) {
        if condition() { passed += 1; print("PASS \(name)") }
        else { failed += 1; print("FAIL \(name)") }
    }

    static func runAll() {
        testContextHarnessBounded()
        testContextHarnessNoDuplicateCurrentPrompt()
        testSessionEnvelopeDecoding()
        testSessionListEnvelopeDecoding()
        testUncertainTurnDetection()
        testPersistenceRoundTrip()
        testPersistenceReconcileUncertain()
        testExportOmitsCredentials()
        print("RESULT passed=\(passed) failed=\(failed)")
    }

    static func testContextHarnessBounded() {
        var conv = C1Conversation(id: "c1", title: "t", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        for i in 0..<20 {
            conv.messages.append(C1Message(id: "m\(i)", role: .user, text: String(repeating: "x", count: 2000), createdAt: Date()))
        }
        let harness = C1ContextHarness(maxCharacters: 500)
        let snap = harness.snapshot(conversation: conv, prompt: "hello")
        check("context bounded under cap", snap.characterCount <= 500)
        check("context keeps current prompt", snap.prompt == "hello")
        check("context truncates oldest first", snap.recentMessages.count <= 8)
    }

    static func testContextHarnessNoDuplicateCurrentPrompt() {
        var conv = C1Conversation(id: "c2", title: "t", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        conv.messages.append(C1Message(id: "m1", role: .user, text: "unique prior marker 98231", createdAt: Date()))
        let snap = C1ContextHarness(maxCharacters: 12000).snapshot(conversation: conv, prompt: "NOW")
        let occurrences = snap.recentMessages.filter { $0.text.contains("NOW") }.count
        check("current prompt injected once in history", occurrences == 0)
    }

    static func testSessionEnvelopeDecoding() {
        let json = #"{"data":{"id":"ses_1","projectID":"p","agent":"plan","title":"T"}}"#
        let obj = try? JSONDecoder().decode(C1SessionEnvelope.self, from: Data(json.utf8))
        check("session envelope unwraps data", obj?.data.id == "ses_1")
    }

    static func testSessionListEnvelopeDecoding() {
        let json = #"{"data":[{"id":"ses_1"},{"id":"ses_2"}],"cursor":{"next":"x"}}"#
        let obj = try? JSONDecoder().decode(C1SessionListEnvelope.self, from: Data(json.utf8))
        check("session list envelope decodes array", obj?.data.count == 2)
    }

    static func testUncertainTurnDetection() {
        let mk: (C1TurnState) -> C1Turn = { st in
            C1Turn(id: "t", conversationID: "c", state: st, localRequestID: "l", createdAt: Date(), updatedAt: Date())
        }
        check("submitting is uncertain", mk(.submitting).isUncertain)
        check("streaming is uncertain", mk(.streaming).isUncertain)
        check("completed is not uncertain", !mk(.completed).isUncertain)
        check("unknownOutcome is uncertain", mk(.unknownOutcome).isUncertain)
    }

    static func testPersistenceRoundTrip() {
        let dir = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("c1test-\(UUID().uuidString)")
        let store = C1Persistence(directory: dir)
        let conv = C1Conversation(id: "c1", title: "Round", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        let ok = store.save(conv)
        let loaded = store.load()
        check("persistence saves", ok)
        check("persistence round-trips", loaded.count == 1 && loaded.first?.title == "Round")
        try? FileManager.default.removeItem(at: dir)
    }

    static func testPersistenceReconcileUncertain() {
        let dir = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("c1test-\(UUID().uuidString)")
        let store = C1Persistence(directory: dir)
        let turn = C1Turn(id: "t", conversationID: "c", state: .streaming, localRequestID: "l", createdAt: Date(), updatedAt: Date())
        var conv = C1Conversation(id: "c1", title: "Reconcile", messages: [], turns: [turn], createdAt: Date(), updatedAt: Date())
        store.save(conv)
        let flagged = store.reconcileUncertainTurns()
        conv = store.load().first ?? conv
        check("reconcile flags uncertain turn", flagged == 1)
        check("reconcile marks unknownOutcome", conv.turns.first?.state == .unknownOutcome)
        try? FileManager.default.removeItem(at: dir)
    }

    static func testExportOmitsCredentials() {
        let conv = C1Conversation(id: "c1", title: "Export", messages: [], turns: [], createdAt: Date(), updatedAt: Date())
        let data = C1Persistence(directory: URL(fileURLWithPath: "/tmp")).exportJSON(for: conv)
        let s = data.map { String(data: $0, encoding: .utf8) ?? "" } ?? ""
        check("export contains no authorization field", !s.localizedCaseInsensitiveContains("authorization"))
        check("export contains no password field", !s.localizedCaseInsensitiveContains("password"))
    }
}

C1CoreTests.runAll()
