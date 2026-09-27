import Foundation

/// Örnek veri modunun pazarı: hangi örnek setin gösterileceği (docs/decisions/markets-and-localization.md §4).
/// Her set sunucunun o pazarın örnek verisinden hesapladığı görünümdür (spec/mock-view*.json,
/// api/internal/calc/demoexport); telefon yalnızca seçer ve gösterir.
///
/// Seçim açılışta bir kez, uygulama örnek veri modunda açıldıysa yapılır (`resolve`):
/// 1. `-ybDemoMarket us|ca|tr` argümanı (ekran görüntüleri).
/// 2. Cihazın ilk dili Türkçeyse Türkiye. Geçici kural: arayüz bugün yalnızca Türkçe; TR ekran görüntüsü tabanı
///    (ios/scripts/snap.sh) değişmesin diye. İngilizce arayüz gelince kaldırılır.
/// 3. Cihaz bölgesi: US → ABD, CA → Kanada, TR → Türkiye, diğer her bölge ABD.
/// 4. Bölge yoksa ABD.
///
/// Gerçek modda (SwiftUI önizlemeleri, uygulama içi testler, widget galerisi) örnek görünüm Türkiye setidir; tutar
/// birimi ve saat de gerçek modunkidir (TRY, İstanbul), bölgeden bağımsız.
///
/// App Store ülkesi (StoreKit `Storefront.current`) kullanılmaz: yalnızca async okunur, set ise ilk kareden önce
/// gerekir; senkron `SKPaymentQueue.storefront` iOS 18'den beri kullanımdan kalktı.
nonisolated enum DemoMarket: String, CaseIterable, Sendable {
    case us, ca, tr

    /// Toplamların para birimi (görünümün profile.baseCurrency'si).
    var currency: String {
        switch self {
        case .us: "USD"
        case .ca: "CAD"
        case .tr: "TRY"
        }
    }

    /// Setin saat dilimi (görünümün timeZone'u; AppClock ve WireFormat örnek modda bunu kullanır).
    var timeZoneIdentifier: String {
        switch self {
        case .us: "America/New_York"
        case .ca: "America/Toronto"
        case .tr: "Europe/Istanbul"
        }
    }

    /// Paketteki görünüm dosyasının adı (uzantısız): mock-view, mock-view.us, mock-view.ca.
    var resourceName: String { self == .tr ? "mock-view" : "mock-view.\(rawValue)" }

    /// Açılışta seçilen set.
    static let current: DemoMarket = {
        #if YB_DEMO_DEFAULT
        return .tr   // Model testleri (ios/Package.swift) Türkiye setiyle yazılı.
        #else
        guard DataMode.current == .demo else { return .tr }
        return resolve(argument: UserDefaults.standard.string(forKey: "ybDemoMarket"),
                       languages: Locale.preferredLanguages, region: Locale.current.region?.identifier)
        #endif
    }()

    /// Seçim kuralı (yukarıda): argüman → Türkçe cihaz dili → bölge → ABD.
    static func resolve(argument: String?, languages: [String], region: String?) -> DemoMarket {
        if let argument, let market = DemoMarket(rawValue: argument.lowercased()) { return market }
        if let first = languages.first, Locale.Language(identifier: first).languageCode == .turkish { return .tr }
        switch region?.uppercased() {
        case "CA": return .ca
        case "TR": return .tr
        default: return .us
        }
    }
}
