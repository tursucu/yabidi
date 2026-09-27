import Foundation
import Testing
@testable import YabidiModel

/// Depo kökündeki spec/ klasörü. Yol bu dosyanın yerinden bulunur: ios/Tests/YabidiModelTests/ → kök.
enum Fixture {
    static let directory: URL = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent() // YabidiModelTests
        .deletingLastPathComponent() // Tests
        .deletingLastPathComponent() // ios
        .deletingLastPathComponent() // depo kökü
        .appendingPathComponent("spec", isDirectory: true)

    static func url(_ name: String) -> URL { directory.appendingPathComponent(name) }

    static func load<T: Decodable>(_ name: String, as type: T.Type = T.self) throws -> T {
        try JSONDecoder().decode(T.self, from: Data(contentsOf: url(name)))
    }
}

/// Testlerin okuduğu fikstürler. Yeni bir spec dosyası eklenince buraya ve `SpecCoverageTests.covered` listesine eklenir.
enum Spec {
    static func format() throws -> FormatFixture { try Fixture.load("format.json") }
    static func debtPlan() throws -> DebtPlanFixture { try Fixture.load("debt-plan.json") }
    static func budget() throws -> BudgetFixture { try Fixture.load("budget-thresholds.json") }
    static func dueBadges() throws -> DueBadgeFixture { try Fixture.load("due-badges.json") }
    static func amountParse() throws -> AmountParseFixture { try Fixture.load("amount-parse.json") }
    static func turkishSuffix() throws -> TurkishSuffixFixture { try Fixture.load("turkish-suffix.json") }
    static func chartAxis() throws -> ChartAxisFixture { try Fixture.load("chart-axis.json") }
}

/// Fikstürdeki ondalık metin ("8742.30").
func dec(_ text: String) throws -> Decimal {
    try #require(WireFormat.decimal(from: text), "Geçersiz ondalık metin: \(text)")
}

/// Fikstürdeki ISO 8601 tarih ("2026-09-26T14:32:00+03:00").
func isoDate(_ text: String) throws -> Date {
    try #require(WireFormat.date(from: text), "Geçersiz ISO 8601 tarih: \(text)")
}

/// Bir yerel ayar örneği ("tr", "en", "en_US", "fr_CA"…); `pending` olanlar atlanır.
protocol LocaleCase {
    var locale: String { get }
    var pending: Bool? { get }
}

extension LocaleCase {
    /// Denetlenen durum: bekleyen değil.
    var isEnforced: Bool { pending != true }

    /// Biçimin yerel ayarı (`Fmt` fonksiyonlarına verilir).
    var formatLocale: Locale { Locale(identifier: locale) }
}
