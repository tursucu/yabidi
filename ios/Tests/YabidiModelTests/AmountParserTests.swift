import Foundation
import Testing
@testable import YabidiModel

/// spec/amount-parse.json
struct AmountParseFixture: Decodable, Sendable {
    struct Parse: Decodable, Sendable, CustomTestStringConvertible {
        let input: String
        /// Ondalık metin; geçersiz girişte null.
        let expected: String?
        var testDescription: String { "\"\(input)\"" }
    }

    struct Typing: Decodable, Sendable, CustomTestStringConvertible {
        let previous: String
        let input: String
        let expected: String
        var testDescription: String { "\"\(previous)\" → \"\(input)\"" }
    }

    let parse: [Parse]
    let normalizeTyping: [Typing]
}

@Suite("spec/amount-parse.json")
struct AmountParserTests {
    @Test("AmountParser.parse", arguments: try Spec.amountParse().parse)
    func parse(_ c: AmountParseFixture.Parse) {
        #expect(AmountParser.parse(c.input).map(WireFormat.decimalString) == c.expected)
    }

    @Test("AmountParser.normalizeTyping", arguments: try Spec.amountParse().normalizeTyping)
    func normalizeTyping(_ c: AmountParseFixture.Typing) {
        #expect(AmountParser.normalizeTyping(c.input, previous: c.previous) == c.expected)
    }

    @Test("Yazarken üretilen metin aynı tutara çözülür")
    func typedTextParses() {
        for (text, value) in [("1.250", "1250"), ("12,5", "12.5"), ("0,5", "0.5"), ("123.456.789", "123456789"), ("1.250,50", "1250.5")] {
            #expect(AmountParser.parse(AmountParser.normalizeTyping(text, previous: "")) == Decimal(string: value))
        }
    }
}
