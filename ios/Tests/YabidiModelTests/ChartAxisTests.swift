import Foundation
import Testing
@testable import YabidiModel

/// spec/chart-axis.json
struct ChartAxisFixture: Decodable, Sendable {
    struct Money: Decodable, Sendable, CustomTestStringConvertible {
        /// Yerel ayar; yoksa "tr".
        let locale: String?
        let value: Double
        let currency: String?
        let expected: String
        var testDescription: String { "\(locale ?? "tr") \(value) \(currency ?? "TRY")" }
    }

    struct Step: Decodable, Sendable, CustomTestStringConvertible {
        let raw: Double
        let expected: Double
        var testDescription: String { "\(raw)" }
    }

    let money: [Money]
    let niceStep: [Step]
}

@Suite("spec/chart-axis.json")
struct ChartAxisTests {
    @Test("ChartAxis.money", arguments: try Spec.chartAxis().money)
    func money(_ c: ChartAxisFixture.Money) {
        #expect(ChartAxis.money(c.value, currency: c.currency ?? "TRY", locale: Locale(identifier: c.locale ?? "tr"))
            == c.expected)
    }

    @Test("ChartAxis.niceStep", arguments: try Spec.chartAxis().niceStep)
    func niceStep(_ c: ChartAxisFixture.Step) {
        let step = ChartAxis.niceStep(c.raw)
        #expect(abs(step - c.expected) <= 1e-9 * max(1, abs(c.expected)), "\(step) ≠ \(c.expected)")
        if c.raw > 0 { #expect(step >= c.raw) }
    }
}
