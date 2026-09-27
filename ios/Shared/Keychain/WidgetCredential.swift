import Foundation
import Security

/// Widget'ın sunucuya kimliği (docs/decisions/data-on-server.md › Widget'lar). Uygulama yazar ve siler, widget yalnızca
/// okur. Ortak Keychain grubundaki (`<takım>.com.yabidi.shared`) tek öğedir; telefonda widget için tutulan tek şey
/// budur. Finans verisi tutulmaz: özet her seferinde sunucudan gelir.
nonisolated enum WidgetCredential: Codable, Equatable, Sendable {
    /// Salt okunur widget token'ı (`ybw_…`, kapsamı `widget:read`; `POST /v1/auth/widget-token`). Yenileme token'ı
    /// değildir: widget onunla oturumu yenileyemez ve düşüremez. `server` yalnızca DEBUG'da yazılır: uygulama
    /// `-ybAPIBaseURL` ile başka sunucuya bağlıysa widget da token'ı aldığı sunucuya gider.
    case live(token: String, expiresAt: Date, server: URL?)
    /// Uygulama örnek veri modunda açıldı: widget aynı pazarın örnek görünümünü gösterir (`DemoMarket` ham değeri).
    case demo(market: String)

    private static let service = "com.yabidi.widget"
    private static let account = "credential"
    /// Ortak grubun adı (takım öneki olmadan); iki hedefin entitlements'ında aynı.
    static let sharedGroupName = "com.yabidi.shared"

    /// Öğe yoksa, okunamıyor ya da çözülemiyorsa nil. Grup verilmez: öğe yalnızca ortak grupta durur.
    static func load() -> WidgetCredential? {
        guard let data = try? KeychainStore(service: service).read(account: account) else { return nil }
        return try? JSONDecoder().decode(WidgetCredential.self, from: data)
    }

    /// Yalnızca uygulama: ortak gruba yazar. Grup bulunamazsa yazmaz (widget "yabidi’yi aç" der); uygulamanın kendi
    /// grubuna düşmez.
    static func save(_ credential: WidgetCredential) throws {
        guard let group = KeychainStore.sibling(sharedGroupName, of: Bundle.main.bundleIdentifier ?? "com.yabidi.app") else {
            throw KeychainStore.Failure(status: errSecMissingEntitlement)
        }
        try KeychainStore(service: service, accessGroup: group).save(JSONEncoder().encode(credential), account: account)
    }

    /// Yalnızca uygulama. Öğe yoksa hata vermez.
    static func delete() throws {
        try KeychainStore(service: service).delete(account: account)
    }
}
