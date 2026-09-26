import Foundation
import Security

/// Keychain'de genel parola öğeleri (`kSecClassGenericPassword`). Security çağrıları iş parçacığı güvenlidir;
/// her yerden kullanılabilir. Öğeler yalnızca bu cihazda ve ilk kilit açılışından sonra okunur, yedekle taşınmaz.
nonisolated struct KeychainStore: Sendable {
    struct Failure: Error, Equatable {
        let status: OSStatus
    }

    var service: String = "com.yabidi.app.auth"

    /// Yazar ya da günceller.
    func save(_ data: Data, account: String) throws {
        let query = baseQuery(account)
        let attributes: [String: Any] = [
            kSecValueData as String: data,
            kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly,
        ]
        var status = SecItemUpdate(query as CFDictionary, attributes as CFDictionary)
        if status == errSecItemNotFound {
            status = SecItemAdd(query.merging(attributes) { _, new in new } as CFDictionary, nil)
        }
        guard status == errSecSuccess else { throw Failure(status: status) }
    }

    /// Öğe yoksa nil.
    func read(account: String) throws -> Data? {
        var query = baseQuery(account)
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var result: CFTypeRef?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        switch status {
        case errSecSuccess: return result as? Data
        case errSecItemNotFound: return nil
        default: throw Failure(status: status)
        }
    }

    /// Öğe yoksa hata vermez.
    func delete(account: String) throws {
        let status = SecItemDelete(baseQuery(account) as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else { throw Failure(status: status) }
    }

    func saveString(_ value: String, account: String) throws {
        try save(Data(value.utf8), account: account)
    }

    func readString(account: String) throws -> String? {
        try read(account: account).map { String(decoding: $0, as: UTF8.self) }
    }

    private func baseQuery(_ account: String) -> [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
    }
}
