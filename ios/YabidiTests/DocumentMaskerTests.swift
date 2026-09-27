import Foundation
import Testing
@testable import Yabidi

/// Belge maskeleme: ortak fikstür (spec/document-masking.json) ve sağlama kuralları.
@Suite nonisolated struct DocumentMaskerTests {
    nonisolated struct Fixture: Decodable, Sendable {
        nonisolated struct Case: Decodable, Sendable, CustomTestStringConvertible {
            let id: String
            let names: [String]?
            let input: String
            let expected: String
            let counts: [String: Int]

            var testDescription: String { id }
        }

        let cases: [Case]
    }

    /// Depo kökündeki spec/ (bu dosyanın yerinden: ios/YabidiTests/ → kök).
    static let fixtureURL = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent() // YabidiTests
        .deletingLastPathComponent() // ios
        .deletingLastPathComponent() // kök
        .appending(path: "spec/document-masking.json")

    static func cases() throws -> [Fixture.Case] {
        try JSONDecoder().decode(Fixture.self, from: Data(contentsOf: fixtureURL)).cases
    }

    @Test("Fikstür", arguments: try cases())
    func fixture(_ item: Fixture.Case) {
        let result = DocumentMasker(fullNames: item.names ?? []).mask(item.input)
        #expect(result.text == item.expected)
        let counts = Dictionary(uniqueKeysWithValues: result.counts.map { ($0.key.rawValue, $0.value) })
        #expect(counts == item.counts)
    }

    @Test func fixtureCoversEveryKind() throws {
        let kinds = Set(try Self.cases().flatMap { $0.counts.keys })
        #expect(kinds == Set(DocumentMasker.Kind.allCases.map(\.rawValue)))
    }

    /// Maskelenmiş metin yeniden maskelenince değişmez (sunucu ya da ikinci okuma bozmaz).
    @Test func maskingIsIdempotent() throws {
        for item in try Self.cases() {
            let masker = DocumentMasker(fullNames: item.names ?? [])
            let once = masker.mask(item.input).text
            #expect(masker.mask(once).text == once, "\(item.id)")
        }
    }

    @Test func checksums() {
        #expect(DocumentMasker.luhn([4, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1]))
        #expect(!DocumentMasker.luhn([4, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2]))
        #expect(DocumentMasker.ibanChecksumValid("TR330006100519786457841326"))
        #expect(!DocumentMasker.ibanChecksumValid("TR330006100519786457841327"))
        #expect(DocumentMasker.ibanChecksumValid("GB82WEST12345698765432"))
        #expect(DocumentMasker.isTCKN("10000000146"))
        #expect(!DocumentMasker.isTCKN("01234567890"))
        #expect(!DocumentMasker.isTCKN("12345678901"))
        #expect(DocumentMasker.isSIN([1, 2, 3, 4, 5, 6, 7, 8, 2]))
        #expect(!DocumentMasker.isSIN([0, 4, 6, 4, 5, 4, 2, 8, 6]))
    }

    /// Profildeki ad ve soyadıyla; tek sözcüklük ad maskelenmez.
    @Test func namesFromProfile() {
        let masker = DocumentMasker(givenName: "Ayşe", familyName: "Yılmaz", displayName: "Ayşe Yılmaz")
        #expect(masker.names == [["ayse", "yilmaz"]])
        #expect(masker.mask("SAYIN AYSE YILMAZ").text == "SAYIN [name]")
        #expect(DocumentMasker(givenName: "Ayşe", familyName: nil).names.isEmpty)
        #expect(DocumentMasker(givenName: nil, familyName: nil).mask("AYŞE").text == "AYŞE")
    }
}
