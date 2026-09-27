import Foundation
import Testing
@testable import YabidiModel

/// spec/ klasöründeki her JSON fikstürünün bir iOS testi olmalı ve dosyalar yazım kuralına uymalı.
@Suite("spec/ kapsamı")
struct SpecCoverageTests {
    /// Bu hedefte testi olan fikstürler.
    static let covered: Set<String> = [
        "format.json", "debt-plan.json", "budget-thresholds.json", "due-badges.json",
        "amount-parse.json", "turkish-suffix.json", "chart-axis.json", "mock-data.json", "mock-view.json",
        // Pazara göre örnek veri ve sohbetler (DemoMarketTests, DemoChatTests).
        "mock-data.us.json", "mock-data.ca.json", "mock-view.us.json", "mock-view.ca.json",
        "demo-chat.us.json", "demo-chat.ca.json", "demo-chat.tr.json",
        "widget-summary.json",
        // Belge maskeleme uygulama hedefindedir (Vision/PDFKit yanında): YabidiTests › DocumentMaskerTests.
        "document-masking.json",
    ]

    /// Kökteki JSON dosyaları. Alt klasörler (fixtures/) ve .jsonl dosyaları API tarafınındır.
    static func rootFixtures() throws -> [String] {
        try FileManager.default.contentsOfDirectory(atPath: Fixture.directory.path).filter { $0.hasSuffix(".json") }.sorted()
    }

    @Test("Her fikstürün testi var")
    func everyFixtureIsCovered() throws {
        let files = Set(try Self.rootFixtures())
        #expect(files.subtracting(Self.covered).isEmpty, "Testi olmayan fikstür: \(files.subtracting(Self.covered).sorted())")
        #expect(Self.covered.subtracting(files).isEmpty, "Eksik fikstür: \(Self.covered.subtracting(files).sorted())")
    }

    @Test("Görünmeyen karakterler kaçışlı (\\u00a0, \\u202f, \\u2212)", arguments: try Self.rootFixtures())
    func invisibleCharactersAreEscaped(_ name: String) throws {
        let text = try String(contentsOf: Fixture.url(name), encoding: .utf8)
        for scalar in ["\u{00A0}", "\u{202F}", "\u{2212}"] {
            #expect(!text.contains(scalar), "\(name) içinde çıplak U+\(String(format: "%04X", scalar.unicodeScalars.first!.value))")
        }
        #expect(try JSONSerialization.jsonObject(with: Data(text.utf8)) is NSDictionary)
    }
}
