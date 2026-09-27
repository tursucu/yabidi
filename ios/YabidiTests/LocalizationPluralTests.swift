import Foundation
import Testing
@testable import Yabidi

/// Çoğul metinler her dilde kendi dilinde görünür. 27 Eylül 2026: İngilizcesi stringsdict'te (yer değiştiren sayılı
/// çoğul) olan ama Türkçesi düz metin olan anahtarlar, uygulama açılışında SwiftUI'nin Text'inde İngilizce göründü
/// (Özet'teki bütçe kartı, bütçe önerisi); String(localized:) etkilenmedi. Katalogu üreten i18n/tools/to_xcstrings.py
/// artık tek biçimli çeviriyi de İngilizcenin çoğul yapısıyla yazar. İlk test bu yapıyı korur (eski katalogda kırılır);
/// diğerleri her çoğul anahtarın Türkçede Türkçe, İngilizcede İngilizce çıktığını. Uygulama içi test ortamı Türkçedir
/// (şemanın test dili tr, bölgesi TR).
struct LocalizationPluralTests {
    /// İngilizcede çoğul olan her anahtar o dilin stringsdict'inde de var (düz metin olarak kalmadı).
    @Test(arguments: ["tr", "fr", "fr-CA"])
    func pluralKeysAreInEveryLanguagesStringsdict(language: String) throws {
        let english = try Self.stringsdict("en")
        let translated = try Self.stringsdict(language)
        let missing = english.keys.filter { translated[$0] == nil }.sorted()
        #expect(english.count >= L10nSamples.plural.count)
        #expect(missing.isEmpty, "\(language) stringsdict'inde olmayan çoğul anahtarlar: \(missing)")
    }

    /// Türkçe arayüzde her çoğul anahtar Türkçe çıkar: katalogsuz çözülen İngilizce varsayılanla aynı değil.
    @Test func pluralKeysRenderInTurkish() {
        #expect(L10n.isTurkish, "uygulama içi testler Türkçe çalışır (şema: tr, TR)")
        for sample in L10nSamples.plural {
            let turkish = String(localized: sample.resource)
            #expect(turkish != Self.englishDefault(sample.resource), "\(sample.key) Türkçe arayüzde İngilizce: \(turkish)")
        }
    }

    /// İngilizce yerel ayarla aynı anahtarlar İngilizce çıkar (katalogdaki İngilizce, varsayılanla aynı).
    @Test func pluralKeysRenderInEnglish() {
        for sample in L10nSamples.plural {
            var resource = sample.resource
            resource.locale = Locale(identifier: "en_US")
            let english = String(localized: resource)
            let fallback = Self.englishDefault(resource)
            #expect(english == fallback, "\(sample.key) İngilizcede: \(english), beklenen: \(fallback)")
        }
    }

    /// Bu anahtarların Türkçesi (bütçe kartı ve bütçe önerisi): sayı ve metin argümanları yerinde.
    @Test func substitutionSentencesInTurkish() {
        #expect(String(localized: .homeBudgetRemainingFootnote(remaining: "5.639,60 ₺", daysLeft: 4)) == "Kalan 5.639,60 ₺ · 4 gün")
        #expect(String(localized: .widgetBudgetRemaining(remaining: "5.639 ₺", daysLeft: 1)).contains("1 gün"))
        let suggestion = String(localized: .budgetSuggestionMessageMonths(months: 3, averageSpent: "3.240 ₺", categoryName: "yeme-içmeye",
                                                                          currentLimit: "3.000 ₺", nextMonth: "Ekim", suggestedLimit: "3.500 ₺"))
        #expect(suggestion.hasPrefix("Son 3 ayda yeme-içmeye ortalama 3.240 ₺ harcadın"))
    }

    // MARK: - Yardımcılar

    /// Erişimcinin İngilizce varsayılanı: aynı değer, tablosu olmayan test paketinde çözülür.
    private static func englishDefault(_ resource: LocalizedStringResource) -> String {
        String(localized: resource.defaultValue, bundle: Bundle(for: BundleMarker.self), locale: resource.locale)
    }

    private static func stringsdict(_ localization: String) throws -> [String: Any] {
        let url = try #require(Bundle.main.url(forResource: "Localizable", withExtension: "stringsdict", subdirectory: nil,
                                               localization: localization),
                               "\(localization).lproj/Localizable.stringsdict yok")
        let data = try Data(contentsOf: url)
        return try #require(PropertyListSerialization.propertyList(from: data, format: nil) as? [String: Any])
    }
}

/// Test paketini bulmak için (içinde yerelleştirme tablosu yok).
private final class BundleMarker {}
