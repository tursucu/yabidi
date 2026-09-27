import Foundation
import StoreKit

/// Kullanıcının ülkesi için ilk tahmin (docs/decisions/markets-and-localization.md §1): App Store ülkesi (uygulamanın
/// indirildiği ülke), yoksa cihazın bölgesi, o da yoksa ABD. Ülke profilde tutulur (sunucu varsayılan para birimini
/// ondan seçer); kullanıcı Ayarlar'dan değiştirir. Dil ülkeden ayrıdır, cihazın dil tercihinden gelir.
enum AppCountry {
    /// ISO 3166-1 alfa-2 ("US", "CA", "TR").
    static func detect() async -> String {
        if let code = await Storefront.current?.countryCode, let alpha2 = alpha2(fromAlpha3: code) { return alpha2 }
        if let region = Locale.current.region?.identifier, isAlpha2(region) { return region }
        return "US"
    }

    /// App Store ülkesi ISO alfa-3 gelir ("USA"); ICU bölge kodunu alfa-2'ye çevirir ("US"). Tanınmazsa nil.
    static func alpha2(fromAlpha3 code: String) -> String? {
        guard let region = Locale(identifier: "und_" + code).region?.identifier.uppercased(), isAlpha2(region) else { return nil }
        return region
    }

    private static func isAlpha2(_ code: String) -> Bool {
        code.count == 2 && code.allSatisfy { $0.isASCII && $0.isLetter }
    }
}
