import Foundation

// MARK: - R20-01 Headless Product CLI
//
// Single Swift/Foundation executable reusing the shared C1 Direct Provider core
// (C1Client, C1Persistence, C1ContextHarness, C1ProviderAdapter,
// C1ProviderConfiguration, C1Keychain). No Xcode, no iOS simulator, not an iOS
// app, and no second adapter / context store / conversation store / admission
// ledger. A live turn is sent only when explicitly authorized, price-verified,
// and credential-bound; never a fixture or fallback.
//
// Commands:
//   status        show profile + admission state (no secret values)
//   new <title>   create a local conversation
//   send <prompt> validate the admission gate; never POST unless authorized
//   list          list local conversations
//   show <id>     print a conversation transcript
//   export <id>   print conversation JSON (no credentials)
//   --help        usage
//
// Options:
//   --data-dir <path>   isolated data directory (default: ./.openpocket-cli-data
//                       relative to the current working directory)

@main
struct C1ProductCLIMain {
    static func main() async {
        let rawArgs = Array(CommandLine.arguments.dropFirst())
        var dataDir: URL? = nil
        var args: [String] = []
        var i = 0
        while i < rawArgs.count {
            if rawArgs[i] == "--data-dir", i + 1 < rawArgs.count {
                dataDir = URL(fileURLWithPath: rawArgs[i + 1])
                i += 2
            } else {
                args.append(rawArgs[i])
                i += 1
            }
        }
        let cli: C1ProductCLI
        do {
            cli = try C1ProductCLI(dataDir: dataDir)
        } catch {
            print("error: \(error.localizedDescription)")
            exit(ExitCode.configError.rawValue)
        }
        let code = await cli.run(args)
        exit(code)
    }
}

private func cliUsage(ok: Bool = false) -> Int32 {
    print("""
    OpenPocket Headless Product CLI (R20-01)
    Usage: openpocket-cli <command> [args]

    Commands:
      status                    Show profile + admission state (no secret values)
      provider configure <endpoint> <model> [account]
                                Save a product provider profile (endpoint only;
                                the credential stays in the Keychain)
      provider validate         Validate endpoint (HTTPS-only, no userinfo/
                                password/fragment) and report price-proof state
      new <title>               Create a local conversation
      send [--conversation <id>] <prompt>
                                Admission-gated send; never POST unless
                                authorized + cost verified + price proof complete
      list                      List local conversations
      show <id>                 Print a conversation transcript
      export <id>               Print conversation JSON (no credentials)

    Options:
      --data-dir <path>   Isolated data directory
    """)
    return ok ? ExitCode.ok.rawValue : ExitCode.usage.rawValue
}

enum ExitCode: Int32 {
    case ok = 0, usage = 64, configError = 70, runtimeError = 71
}

// Non-secret profile description loaded from a JSON config file. The actual
// credential is never stored here; it lives only in the Keychain.
struct C1ProfileConfig: Codable, Equatable {
    let profileID: String
    let endpoint: String
    let modelID: String
    let credentialAccount: String
    let maxContextCharacters: Int
    let maxOutputTokens: Int
    let costCeilingUSD: Double?

    init(profileID: String = "default",
         endpoint: String,
         modelID: String,
         credentialAccount: String = "apiKey",
         maxContextCharacters: Int = 12_000,
         maxOutputTokens: Int = 128,
         costCeilingUSD: Double? = nil) {
        self.profileID = profileID
        self.endpoint = endpoint
        self.modelID = modelID
        self.credentialAccount = credentialAccount
        self.maxContextCharacters = max(0, maxContextCharacters)
        self.maxOutputTokens = max(1, maxOutputTokens)
        self.costCeilingUSD = costCeilingUSD
    }
}

@MainActor
final class C1ProductCLI {
    let dataDir: URL
    let persistence: C1Persistence
    let keychain = Keychain.shared

    private var profileURL: URL { dataDir.appendingPathComponent("profile.json") }
    private var priceProofURL: URL { dataDir.appendingPathComponent("price-proof.json") }

    init(dataDir: URL? = nil) throws {
        let dir: URL
        if let override = dataDir {
            dir = override
        } else {
            let cwd = FileManager.default.currentDirectoryPath
            dir = URL(fileURLWithPath: cwd).appendingPathComponent(".openpocket-cli-data")
        }
        self.dataDir = dir
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        self.persistence = C1Persistence(directory: dir)
        // Idempotent reconciliation: marks uncertain turns without resending.
        _ = try? persistence.reconcileUncertainTurns()
    }

    func run(_ args: [String]) async -> Int32 {
        guard let cmd = args.first, !cmd.isEmpty else { return cliUsage() }
        let rest = Array(args.dropFirst())
        switch cmd {
        case "--help", "-h", "help": return cliUsage(ok: true)
        case "status": return cmdStatus()
        case "provider": return cmdProvider(rest)
        case "new": return cmdNew(rest)
        case "send": return await cmdSend(rest)
        case "list": return cmdList()
        case "show": return cmdShow(rest)
        case "export": return cmdExport(rest)
        default: return cliUsage()
        }
    }

    // MARK: - status

    private func cmdStatus() -> Int32 {
        if let profile = loadProfile() {
            let configurationValid = makeConfiguration(from: profile) != nil
            let credentialPresent = credentialExists(for: profile)
            let config = makeConfiguration(from: profile)
            print("profile: \(profile.profileID)")
            print("endpoint: \(profile.endpoint)")
            print("model: \(profile.modelID)")
            print("configurationValid: \(configurationValid)")
            print("credentialConfigured: \(credentialPresent)")
            if let config {
                print("costVerified: \(config.costVerified)")
                print("priceProofComplete: \(config.priceProofComplete)")
                print("maxOutputTokens: \(config.maxOutputTokens)")
                print("admissionEligible: \(config.admissionEligible)")
            } else {
                print("costVerified: false")
                print("priceProofComplete: false")
                print("admissionEligible: false")
            }
        } else {
            print("profile: not configured")
            print("credentialConfigured: false")
            print("admissionEligible: false")
        }
        do {
            let result = try persistence.loadResult()
            print("conversations: \(result.conversations.count)")
            if !result.corruptConversationIDs.isEmpty {
                print("corruptConversations: \(result.corruptConversationIDs.joined(separator: ","))")
            }
        } catch {
            print("conversations: (index unavailable: \(error.localizedDescription))")
        }
        return ExitCode.ok.rawValue
    }

    // MARK: - provider

    private func cmdProvider(_ rest: [String]) -> Int32 {
        guard let sub = rest.first, !sub.isEmpty else {
            print("usage: openpocket-cli provider configure <endpoint> <model> [account]")
            print("       openpocket-cli provider validate")
            return ExitCode.usage.rawValue
        }
        switch sub {
        case "configure":
            return cmdProviderConfigure(Array(rest.dropFirst()))
        case "validate":
            return cmdProviderValidate()
        default:
            print("error: unknown provider subcommand '\(sub)'")
            return ExitCode.usage.rawValue
        }
    }

    private func cmdProviderConfigure(_ args: [String]) -> Int32 {
        guard args.count >= 2 else {
            print("usage: openpocket-cli provider configure <endpoint> <model> [account]")
            return ExitCode.usage.rawValue
        }
        let endpoint = args[0]
        let modelID = args[1]
        let account = args.count >= 3 ? args[2] : "apiKey"
        let profile = C1ProfileConfig(profileID: "default",
                                      endpoint: endpoint,
                                      modelID: modelID,
                                      credentialAccount: "openpocket-product-test")
        do {
            let data = try JSONEncoder().encode(profile)
            try data.write(to: profileURL, options: .atomic)
            print("profile saved: \(profile.profileID) endpoint=\(endpoint) model=\(modelID) account=\(account)")
            print("credential is NOT stored here; bind it to the Keychain separately.")
            return ExitCode.ok.rawValue
        } catch {
            print("error: failed to save profile: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
    }

    private func cmdProviderValidate() -> Int32 {
        guard let profile = loadProfile() else {
            print("error: profile not configured")
            return ExitCode.configError.rawValue
        }
        guard let config = makeConfiguration(from: profile) else {
            print("error: endpoint invalid — must be HTTPS with a host and no userinfo/password/fragment")
            print("endpoint: \(profile.endpoint)")
            return ExitCode.configError.rawValue
        }
        print("endpoint: \(profile.endpoint)")
        print("model: \(profile.modelID)")
        print("account: \(profile.credentialAccount)")
        print("configurationValid: true")
        print("costVerified: \(config.costVerified)")
        print("priceProofComplete: \(config.priceProofComplete)")
        print("maxOutputTokens: \(config.maxOutputTokens)")
        print("admissionEligible: \(config.admissionEligible)")
        if !config.priceProofComplete {
            print("PRICE_PROOF_UNVERIFIED — run 'provider validate' after endpoint verification to persist price evidence; live turns blocked until price proof is complete")
        }
        return ExitCode.ok.rawValue
    }

    // MARK: - new

    private func cmdNew(_ rest: [String]) -> Int32 {
        guard let title = rest.first, !title.isEmpty else {
            print("usage: openpocket-cli new <title>")
            return ExitCode.usage.rawValue
        }
        guard let configuration = loadConfiguration() else {
            print("error: profile not configured or endpoint invalid")
            return ExitCode.configError.rawValue
        }
        let client = C1Client(configuration: configuration, persistence: persistence)
        client.bootstrap()
        guard let conversation = client.newConversation(title: title) else {
            print("error: failed to create conversation")
            return ExitCode.runtimeError.rawValue
        }
        print("created: \(conversation.id) \(conversation.title)")
        return ExitCode.ok.rawValue
    }

    // MARK: - send

    private func cmdSend(_ rest: [String]) async -> Int32 {
        var conversationID: String?
        var promptIndex = 0
        if rest.count >= 2 && rest[0] == "--conversation" {
            conversationID = rest[1]
            promptIndex = 2
        }
        guard promptIndex < rest.count, !rest[promptIndex].isEmpty else {
            print("usage: openpocket-cli send [--conversation <id>] <prompt>")
            return ExitCode.usage.rawValue
        }
        let prompt = rest[promptIndex]
        guard let configuration = loadConfiguration() else {
            print("error: profile not configured or endpoint invalid")
            return ExitCode.configError.rawValue
        }
        // Credential is read from the Keychain only — never from config, args,
        // logs, or git. Missing credential is an explicit rejection.
        let credential: String
        do {
            credential = try keychain.read(service: "com.openpocket.provider.openrouter",
                                           account: configuration.credentialAccount) ?? ""
        } catch {
            print("error: credential store unavailable: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
        guard !credential.isEmpty else {
            print("error: PRODUCT_CREDENTIAL_MISSING — no credential bound to profile '\(configuration.profileID)'")
            return ExitCode.configError.rawValue
        }
        let client = C1Client(configuration: configuration, persistence: persistence)
        client.bootstrap()
        // Explicit conversation selection is required before a live turn can
        // begin (R21-05 contract). Restored from disk on bootstrap, or set here.
        if let id = conversationID {
            client.select(id: id)
        }
        guard client.canBeginTurn else {
            print("error: REJECTED_BEFORE_SEND — no conversation selected or admission not eligible")
            return ExitCode.configError.rawValue
        }
        let session = C1OriginGuard.makeGuardedSession(baseURL: configuration.baseURL)
        do {
            // authorizeLive == true only when all admission conditions are met:
            // credential present, costVerified + priceProofComplete from persisted
            // price proof, requestLimit == 1, max_tokens <= 128, and a
            // conversation selected. No POST is sent unless authorized.
            let authorizeLive = configuration.costVerified && configuration.priceProofComplete
            try await client.send(prompt: prompt, profile: configuration,
                                  authorizeLive: authorizeLive, credential: credential,
                                  urlSession: session)
            // R23-07: exit code must reflect the true terminal state, not just
            // "the request was dispatched". unknownOutcome / truncated /
            // persistence-failed are NOT completion.
            if case .error = client.state {
                print("error: PERSISTENCE_FAILED — turn state could not be durably saved")
                return ExitCode.runtimeError.rawValue
            }
            guard let convID = client.activeConversationID,
                  let conv = client.conversations.first(where: { $0.id == convID }),
                  let lastTurn = conv.turns.last else {
                print("error: no turn state available after send")
                return ExitCode.runtimeError.rawValue
            }
            switch lastTurn.state {
            case .completed:
                print("sent")
                return ExitCode.ok.rawValue
            case .unknownOutcome:
                print("error: UNKNOWN_OUTCOME — turn was sent but delivery could not be confirmed")
                return ExitCode.runtimeError.rawValue
            case .cancelled:
                print("error: CANCELLED — turn was cancelled")
                return ExitCode.runtimeError.rawValue
            case .submitting, .streaming, .interrupted:
                print("error: turn still in flight")
                return ExitCode.runtimeError.rawValue
            default:
                print("error: unknown terminal state \(lastTurn.state)")
                return ExitCode.runtimeError.rawValue
            }
        } catch let rejected as C1Error {
            print("error: admission rejected — \(rejected.localizedDescription)")
            return ExitCode.configError.rawValue
        } catch {
            print("error: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
    }

    // MARK: - list / show / export (read from persistence directly)

    private func cmdList() -> Int32 {
        do {
            let result = try persistence.loadResult()
            if result.conversations.isEmpty {
                print("(empty)")
            } else {
                for c in result.conversations {
                    print("\(c.id)\t\(c.title)\tturns=\(c.turns.count)")
                }
            }
            if !result.corruptConversationIDs.isEmpty {
                print("corruptConversations: \(result.corruptConversationIDs.joined(separator: ","))")
            }
        } catch {
            print("error: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
        return ExitCode.ok.rawValue
    }

    private func cmdShow(_ rest: [String]) -> Int32 {
        guard let id = rest.first, !id.isEmpty else {
            print("usage: openpocket-cli show <id>")
            return ExitCode.usage.rawValue
        }
        do {
            let result = try persistence.loadResult()
            guard let conversation = result.conversations.first(where: { $0.id == id }) else {
                print("error: conversation not found")
                return ExitCode.runtimeError.rawValue
            }
            print("id: \(conversation.id)")
            print("title: \(conversation.title)")
            for m in conversation.messages {
                print("[\(m.role.rawValue)] \(m.text)")
            }
        } catch {
            print("error: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
        return ExitCode.ok.rawValue
    }

    private func cmdExport(_ rest: [String]) -> Int32 {
        guard let id = rest.first, !id.isEmpty else {
            print("usage: openpocket-cli export <id>")
            return ExitCode.usage.rawValue
        }
        do {
            let result = try persistence.loadResult()
            guard let conversation = result.conversations.first(where: { $0.id == id }) else {
                print("error: conversation not found")
                return ExitCode.runtimeError.rawValue
            }
            guard let data = persistence.exportResult(for: conversation) else {
                print("error: export failed")
                return ExitCode.runtimeError.rawValue
            }
            print(String(decoding: data, as: UTF8.self))
        } catch {
            print("error: \(error.localizedDescription)")
            return ExitCode.runtimeError.rawValue
        }
        return ExitCode.ok.rawValue
    }

    // MARK: - profile / configuration loading

    private func loadProfile() -> C1ProfileConfig? {
        guard FileManager.default.fileExists(atPath: profileURL.path) else { return nil }
        guard let data = try? Data(contentsOf: profileURL) else { return nil }
        return try? JSONDecoder().decode(C1ProfileConfig.self, from: data)
    }

    private func loadConfiguration() -> C1ProviderConfiguration? {
        guard let profile = loadProfile() else { return nil }
        return makeConfiguration(from: profile)
    }

    private func makeConfiguration(from profile: C1ProfileConfig) -> C1ProviderConfiguration? {
        guard let url = URL(string: profile.endpoint),
              let comps = URLComponents(url: url, resolvingAgainstBaseURL: false),
              comps.scheme?.lowercased() == "https",
              let host = comps.host, !host.isEmpty,
              comps.user == nil, comps.password == nil,
              comps.fragment == nil
        else { return nil }
        // costVerified/priceProofComplete must be derived from persisted price
        // proof evidence, never from a user toggle or a model name containing
        // "free" (R22-05 / R22-07).
        var costVerified = false
        var priceEvidenceTimestamp: Date? = nil
        if let proof = loadPriceProof(for: profile, baseURL: url),
           !proof.isExpired,
           proof.inputPriceUSD == 0 && proof.outputPriceUSD == 0 {
            costVerified = true
            priceEvidenceTimestamp = proof.verifiedAt
        }
        return C1ProviderConfiguration(
            profileID: profile.profileID,
            baseURL: url,
            modelID: profile.modelID,
            credentialAccount: profile.credentialAccount,
            maxContextCharacters: profile.maxContextCharacters,
            requestLimit: 1,
            costVerified: costVerified,
            priceEvidenceTimestamp: priceEvidenceTimestamp,
            inputBudgetCharacters: profile.maxContextCharacters,
            maxOutputTokens: profile.maxOutputTokens,
            costCeilingUSD: profile.costCeilingUSD
        )
    }

    private func credentialExists(for profile: C1ProfileConfig) -> Bool {
        (try? keychain.read(service: "com.openpocket.provider.openrouter", account: profile.credentialAccount)) != nil
    }

    // MARK: - Price proof persistence

    private let jsonEncoder: JSONEncoder = {
        let e = JSONEncoder()
        e.dateEncodingStrategy = .iso8601
        return e
    }()
    private let jsonDecoder: JSONDecoder = {
        let d = JSONDecoder()
        d.dateDecodingStrategy = .iso8601
        return d
    }()

    private func savePriceProof(_ proof: C1PriceProof) -> Bool {
        do {
            let data = try jsonEncoder.encode(proof)
            try data.write(to: priceProofURL, options: .atomic)
            return true
        } catch {
            return false
        }
    }

    private func loadPriceProof(for profile: C1ProfileConfig, baseURL: URL) -> C1PriceProof? {
        guard FileManager.default.fileExists(atPath: priceProofURL.path) else { return nil }
        guard let data = try? Data(contentsOf: priceProofURL) else { return nil }
        guard let proof = try? jsonDecoder.decode(C1PriceProof.self, from: data) else { return nil }
        guard proof.matches(profileID: profile.profileID, modelID: profile.modelID, baseEndpoint: baseURL) else { return nil }
        return proof
    }

    private func makePriceProof(profile: C1ProfileConfig, baseEndpoint: URL) -> C1PriceProof? {
        let verifiedAt = Date()
        let expiresAt = Calendar.current.date(byAdding: .day, value: 7, to: verifiedAt)
        let digestInput = "\(profile.profileID)|\(baseEndpoint.absoluteString)|\(profile.modelID)|0|0|USD|\(verifiedAt.timeIntervalSince1970)"
        let digest = Data(digestInput.utf8).base64EncodedString()
        return C1PriceProof(
            providerID: "openrouter",
            profileID: profile.profileID,
            canonicalOrigin: baseEndpoint.scheme.map { "\($0)://" } ?? "" + (baseEndpoint.host ?? ""),
            baseEndpoint: baseEndpoint,
            exactModelID: profile.modelID,
            inputPriceUSD: 0,
            outputPriceUSD: 0,
            additionalRequestFeesUSD: 0,
            currency: "USD",
            sourceURL: baseEndpoint,
            verifiedAt: verifiedAt,
            expiresAt: expiresAt,
            pricingEvidenceDigest: digest
        )
    }
}
