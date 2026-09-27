import Foundation
import Testing
@testable import YabidiModel

/// spec/turkish-suffix.json
struct TurkishSuffixFixture: Decodable, Sendable {
    struct NumberCase: Decodable, Sendable, CustomTestStringConvertible {
        let input: Int
        let expected: String
        var testDescription: String { "\(input)" }
    }

    struct TextCase: Decodable, Sendable, CustomTestStringConvertible {
        let input: String
        let expected: String
        var testDescription: String { input }
    }

    let possessiveNumber: [NumberCase]
    let possessive: [TextCase]
    let locative: [TextCase]
    let ablative: [TextCase]
    let dative: [TextCase]
    let locativeKi: [TextCase]
    let ablativeNoun: [TextCase]
    let conjunction: [TextCase]
}

@Suite("spec/turkish-suffix.json")
struct TurkishSuffixTests {
    @Test("İyelik (sayı)", arguments: try Spec.turkishSuffix().possessiveNumber)
    func possessiveNumber(_ c: TurkishSuffixFixture.NumberCase) {
        #expect(TurkishSuffix.possessive(c.input) == c.expected)
        #expect(Fmt.number(Decimal(c.input), fraction: 0, locale: Locale(identifier: "tr_TR")) + TurkishSuffix.apostrophe
            + TurkishSuffix.possessiveSuffix(c.input) == c.expected)
    }

    @Test("İyelik (metin)", arguments: try Spec.turkishSuffix().possessive)
    func possessive(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.possessive(c.input) == c.expected)
        #expect(c.input + TurkishSuffix.apostrophe + TurkishSuffix.possessiveSuffix(c.input) == c.expected)
    }

    @Test("Bulunma", arguments: try Spec.turkishSuffix().locative)
    func locative(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.locative(c.input) == c.expected)
        #expect(c.input + TurkishSuffix.apostrophe + TurkishSuffix.locativeSuffix(c.input) == c.expected)
    }

    @Test("Ayrılma", arguments: try Spec.turkishSuffix().ablative)
    func ablative(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.ablative(c.input) == c.expected)
        #expect(c.input + TurkishSuffix.apostrophe + TurkishSuffix.ablativeSuffix(c.input) == c.expected)
    }

    @Test("Yönelme", arguments: try Spec.turkishSuffix().dative)
    func dative(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.dative(c.input) == c.expected)
        #expect(c.input + TurkishSuffix.apostrophe + TurkishSuffix.dativeSuffix(c.input) == c.expected)
    }

    @Test("Bulunma + ki", arguments: try Spec.turkishSuffix().locativeKi)
    func locativeKi(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.locativeKi(c.input) == c.expected)
    }

    @Test("Hesap adı ayrılma (kesmesiz)", arguments: try Spec.turkishSuffix().ablativeNoun)
    func ablativeNoun(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.ablativeNoun(c.input) == c.expected)
    }

    @Test("de/da bağlacı", arguments: try Spec.turkishSuffix().conjunction)
    func conjunction(_ c: TurkishSuffixFixture.TextCase) {
        #expect(TurkishSuffix.conjunction(after: c.input) == c.expected)
    }
}
