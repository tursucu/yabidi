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

    /// Kaydın o dildeki tek biçimli değeri ("Gecikti", "%lld gün"); çoğul varyasyonlu kayıtta nil.
    static func format(_ key: String, language: String) -> String? {
        let entry = strings[key] as? [String: Any]
        let localizations = entry?["localizations"] as? [String: Any]
        let localization = localizations?[language] as? [String: Any]
        let unit = localization?["stringUnit"] as? [String: Any]
        return unit?["value"] as? String
    }

    /// Kaydın o dildeki metni, bağımsız değişkenler yerleştirilmiş: `text(.rulesDueDaysLeft(daysLeft: 16), "tr", 16)`.
    static func text(_ resource: LocalizedStringResource, language: String, _ arguments: any CVarArg...) -> String? {
        guard let format = format(resource.key, language: language) else { return nil }
        return String(format: format, locale: Locale(identifier: language), arguments: arguments)
    }
}
