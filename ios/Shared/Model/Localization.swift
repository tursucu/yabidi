import Foundation

/// Arayüz dili ve yerel ayar. Metinler `Localizable.xcstrings`'ten gelir: anahtarlar i18n/strings.json kimlikleridir,
/// koddan `Strings.generated.swift` erişimcileriyle kullanılır (`Text(.txAddTitle)`); katalog ve erişimciler
/// i18n/tools/to_xcstrings.py ile üretilir. Kaynak dil İngilizcedir; Türkçe ve Fransızca (Kanada) çeviridir.
enum L10n {
    /// Arayüzün dili: uygulamanın, cihazın dil tercihlerine göre seçtiği yerelleştirme ("en", "tr", "fr", "fr-CA").
    /// Desteklenmeyen bir dilde (ör. Almanca) arayüz İngilizcedir.
    nonisolated static let language: String = {
        guard let first = Bundle.main.preferredLocalizations.first, first != "Base" else { return "en" }
        return first
    }()

    /// Metinlerin ve biçimlerin yerel ayarı: cihazın yerel ayarı (bölge, para birimi, 12/24 saat, haftanın ilk günü),
    /// dili arayüzün dili. Böylece Almanca bir cihazda İngilizce açılan arayüzde ay adları da İngilizce yazılır, bölgenin
    /// sayı ve saat biçimi korunur.
    nonisolated static let locale: Locale = {
        let current = Locale.current
        let ui = Locale.Language(identifier: language)
        guard current.language.languageCode != ui.languageCode else { return current }
        var components = Locale.Components(locale: current)
        components.languageComponents = Locale.Language.Components(language: ui)
        return Locale(components: components)
    }()

    /// Arayüz Türkçe mi. Türkçe ek kuralları (`TurkishSuffix`) yalnızca Türkçe metinde çalışır.
    nonisolated static var isTurkish: Bool { isTurkish(locale) }

    /// Yerel ayarın dili Türkçe mi.
    nonisolated static func isTurkish(_ locale: Locale) -> Bool { locale.language.languageCode == .turkish }

    /// BCP 47 dil etiketi (sunucuya giden: bildirim, e-posta ve sohbet dili): arayüz dili ve cihazın bölgesi, "en-US",
    /// "fr-CA", "tr-TR".
    nonisolated static var bcp47: String {
        let code = locale.language.languageCode?.identifier ?? "en"
        guard let region = locale.region?.identifier else { return code }
        return code + "-" + region
    }
}
