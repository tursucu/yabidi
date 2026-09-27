import Foundation
import Testing
@testable import YabidiModel

/// spec/amount-parse.json
struct AmountParseFixture: Decodable, Sendable {
    struct Parse: Decodable, Sendable, CustomTestStringConvertible {
        /// Yerel ayar; yoksa "tr".
        let locale: String?
        let input: String
        /// Ondalık metin; geçersiz girişte null.
        let expected: String?
        var testDescription: String { "\(locale ?? "tr") \"\(input)\"" }
    }

    struct Typing: Decodable, Sendable, CustomTestStringConvertible {
        let locale: String?
        let previous: String
        let input: String
        let expected: String
        var testDescription: String { "\(locale ?? "tr") \"\(previous)\" → \"\(input)\"" }
    }

    let parse: [Parse]
    let normalizeTyping: [Typing]
}

@Suite("spec/amount-parse.json")
struct AmountParserTests {
    @Test("AmountParser.parse", arguments: try Spec.amountParse().parse)
    func parse(_ c: AmountParseFixture.Parse) {
        let locale = Locale(identifier: c.locale ?? "tr")
        #expect(AmountParser.parse(c.input, locale: locale).map(WireFormat.decimalString) == c.expected)
    }

    @Test("AmountParser.normalizeTyping", arguments: try Spec.amountParse().normalizeTyping)
    func normalizeTyping(_ c: AmountParseFixture.Typing) {
        let locale = Locale(identifier: c.locale ?? "tr")
        #expect(AmountParser.normalizeTyping(c.input, previous: c.previous, locale: locale) == c.expected)
    }

    @Test("Yazarken üretilen metin aynı tutara çözülür", arguments: ["tr", "en_US", "fr_CA"])
    func typedTextParses(_ identifier: String) {
        let locale = Locale(identifier: identifier)
        for (value, fraction) in [("1250", 0), ("12.5", 1), ("0.5", 1), ("123456789", 0), ("1250.5", 1)] {
            // Ekranın yazdığı biçim (Fmt.number) yazarken de aynı kalır ve aynı tutara çözülür.
            let text = Fmt.number(Decimal(string: value)!, fraction: fraction, locale: locale)
            let typed = AmountParser.normalizeTyping(text, previous: "", locale: locale)
            #expect(typed == text, "\(identifier): \(text) → \(typed)")
            #expect(AmountParser.parse(typed, locale: locale) == Decimal(string: value), "\(identifier): \(typed)")
        }
    }
}
