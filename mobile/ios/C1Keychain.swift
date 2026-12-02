#if canImport(Security)
import Foundation
import Security

// Keychain credential store. Device-only, no iCloud sync, no raw-file or
// UserDefaults fallback. Every OSStatus is checked. Existing items are updated
// in place; only errSecItemNotFound may add. We never delete a live credential
// before a replacement is confirmed.
enum KeychainError: Error, LocalizedError, Equatable {
    case invalidValue
    case addFailed(OSStatus)
    case updateFailed(OSStatus)
    case readFailed(OSStatus)
    case deleteFailed(OSStatus)

    var errorDescription: String? {
        switch self {
        case .invalidValue: return "Credential is not valid UTF-8."
        case .addFailed(let s): return "Keychain add failed (OSStatus \(s))."
        case .updateFailed(let s): return "Keychain update failed (OSStatus \(s))."
        case .readFailed(let s): return "Keychain read failed (OSStatus \(s))."
        case .deleteFailed(let s): return "Keychain delete failed (OSStatus \(s))."
        }
    }
}

final class Keychain {
    static let shared = Keychain()
    private let queue = DispatchQueue(label: "OpenPocket.C1.keychain")

    private func baseQuery(service: String, account: String) -> [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account
        ]
    }

    func write(service: String, account: String, value: String) throws {
        guard let data = value.data(using: .utf8) else { throw KeychainError.invalidValue }
        try queue.sync {
            var query = baseQuery(service: service, account: account)
            query[kSecMatchLimit as String] = kSecMatchLimitOne
            let exists = SecItemCopyMatching(query as CFDictionary, nil)
            if exists == errSecSuccess {
                var attrs: [String: Any] = [kSecValueData as String: data]
                attrs[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
                let status = SecItemUpdate(query as CFDictionary, attrs as CFDictionary)
                guard status == errSecSuccess else { throw KeychainError.updateFailed(status) }
                return
            }
            guard exists == errSecItemNotFound else { throw KeychainError.readFailed(exists) }
            var add = baseQuery(service: service, account: account)
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
            let status = SecItemAdd(add as CFDictionary, nil)
            guard status == errSecSuccess else { throw KeychainError.addFailed(status) }
        }
    }

    func read(service: String, account: String) throws -> String? {
        try queue.sync {
            var query = baseQuery(service: service, account: account)
            query[kSecReturnData as String] = true
            query[kSecMatchLimit as String] = kSecMatchLimitOne
            var result: CFTypeRef?
            let status = SecItemCopyMatching(query as CFDictionary, &result)
            if status == errSecItemNotFound { return nil }
            guard status == errSecSuccess else { throw KeychainError.readFailed(status) }
            guard let data = result as? Data else { throw KeychainError.readFailed(status) }
            return String(data: data, encoding: .utf8)
        }
    }

    func delete(service: String, account: String) throws {
        try queue.sync {
            let status = SecItemDelete(baseQuery(service: service, account: account) as CFDictionary)
            guard status == errSecSuccess || status == errSecItemNotFound else {
                throw KeychainError.deleteFailed(status)
            }
        }
    }
}
#endif
