import Foundation
import Security

/// Keychain'de genel parola öğeleri (`kSecClassGenericPassword`). Security çağrıları iş parçacığı güvenlidir;
/// her yerden kullanılabilir. Öğeler yalnızca bu cihazda ve ilk kilit açılışından sonra okunur, yedekle taşınmaz.
///
/// Uygulama ve widget bu dosyayı ortak derler. Erişim grupları (entitlements › keychain-access-groups):
/// - Uygulama: önce kendi grubu `<takım>.com.yabidi.app`, sonra ortak `<takım>.com.yabidi.shared`. Grup verilmeden
///   yazılan öğe listenin ilk grubuna, yani uygulamanın kendi grubuna gider: oturum (yenileme token'ı) widget'a
///   görünmez.
/// - Widget: yalnızca ortak grup. Orada yalnızca widget token'ı durur (`WidgetCredential`).
/// Grup verilmeden okuma ve silme, sürecin erişebildiği bütün gruplarda arar.
nonisolated struct KeychainStore: Sendable {
    struct Failure: Error, Equatable {
        let status: OSStatus
    }

    var service: String = "com.yabidi.app.auth"
    /// nil: okuma ve silmede erişilebilen bütün gruplar, yazmada varsayılan grup (entitlements'taki ilk grup).
    var accessGroup: String? = nil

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
        var query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        if let accessGroup { query[kSecAttrAccessGroup as String] = accessGroup }
        return query
    }

    // MARK: - Erişim grubu

    /// Sürecin varsayılan erişim grubu ("<takım>.com.yabidi.app"). iOS takım önekini başka yoldan vermez: varsayılan
    /// gruba boş bir yoklama öğesi yazılır, grubu okunur ve öğe silinir. Süreç boyunca bir kez; okunamazsa nil.
    static let defaultAccessGroup: String? = {
        let base: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: "com.yabidi.keychain-probe",
            kSecAttrAccount as String: "probe",
        ]
        SecItemDelete(base as CFDictionary)
        var add = base
        add[kSecValueData as String] = Data()
        add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        add[kSecReturnAttributes as String] = true
        var result: CFTypeRef?
        let status = SecItemAdd(add as CFDictionary, &result)
        defer { SecItemDelete(base as CFDictionary) }
        guard status == errSecSuccess, let attributes = result as? [String: Any] else { return nil }
        return attributes[kSecAttrAccessGroup as String] as? String
    }()

    /// Varsayılan grubun takım önekiyle başka bir grup: "<takım>.com.yabidi.app" → "<takım>.com.yabidi.shared".
    /// Varsayılan grup `ownGroup` ile bitmiyorsa nil (yanlış gruba yazılmasın).
    static func sibling(_ name: String, of ownGroup: String) -> String? {
        guard let group = defaultAccessGroup, group.hasSuffix(ownGroup) else { return nil }
        return String(group.dropLast(ownGroup.count)) + name
    }
}
