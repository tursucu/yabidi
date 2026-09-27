import Foundation
import Testing
@testable import YabidiModel

/// ios/Shared/Localizable.xcstrings: SwiftPM paketinde katalog derlenmediği için metinler varsayılan (İngilizce) değerle
/// çözülür. Başka dildeki metni denetleyen testler kaydın değerini dosyadan okur ve bağımsız değişkenleri yerleştirir.
enum CatalogFixture {
    static let url = Fixture.directory.deletingLastPathComponent().appendingPathComponent("ios/Shared/Localizable.xcstrings")

    private static let strings: [String: Any] = {
        guard let data = try? Data(contentsOf: url),
              let root = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else { return [:] }
        return root["strings"] as? [String: Any] ?? [:]
    }()

    /// Kaydın o dildeki biçimi ("Gecikti", "%lld gün"). Çoğul kayıtta sayının kategorisindeki biçim (tek biçimli
    /// çeviri, ör. Türkçe, her kategoride aynı metindir); yer değiştiren çoğul (substitution) kayıtta nil.
    static func format(_ key: String, language: String, count: Int? = nil) -> String? {
        let entry = strings[key] as? [String: Any]
        let localizations = entry?["localizations"] as? [String: Any]
        guard let localization = localizations?[language] as? [String: Any], localization["substitutions"] == nil else {
            return nil
        }
        if let unit = localization["stringUnit"] as? [String: Any] {
            return unit["value"] as? String
        }
        guard let plural = (localization["variations"] as? [String: Any])?["plural"] as? [String: Any] else { return nil }
        let category = count.map { pluralCategory($0, language: language) } ?? "other"
        let form = (plural[category] ?? plural["other"]) as? [String: Any]
        return (form?["stringUnit"] as? [String: Any])?["value"] as? String
    }

    /// Kaydın o dildeki metni, bağımsız değişkenler yerleştirilmiş: `text(.rulesDueDaysLeft(daysLeft: 16), "tr", 16)`.
    /// Çoğul kayıtta ilk tamsayı bağımsız değişken kategoriyi seçer.
    static func text(_ resource: LocalizedStringResource, language: String, _ arguments: any CVarArg...) -> String? {
        let count = arguments.lazy.compactMap { $0 as? Int }.first
        guard let format = format(resource.key, language: language, count: count) else { return nil }
        return String(format: format, locale: Locale(identifier: language), arguments: arguments)
    }

    /// Katalog dillerinin tamsayı çoğul kategorisi (CLDR): Fransızcada 0 ve 1 "one", diğerlerinde yalnızca 1.
    private static func pluralCategory(_ count: Int, language: String) -> String {
        if language.hasPrefix("fr") { return count == 0 || count == 1 ? "one" : "other" }
        return count == 1 ? "one" : "other"
    }
}
