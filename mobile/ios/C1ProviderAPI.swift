import Foundation

// Historical OpenCode 2.4.2 read/session wire shapes. Retained ONLY as
// decoding contracts for regression tests; NOT part of the Direct Provider
// execution path (removed in R15). No credential is stored here.
struct C1SessionListEnvelope: Codable, Equatable {
    let data: [C1ProviderSession]
}

struct C1SessionEnvelope: Codable, Equatable {
    let data: C1ProviderSession
}
