import Foundation
import Testing
@testable import YabidiModel

/// spec/mock-data.json: MockData'nın modellerin Codable biçimiyle dışa aktarımı.
/// Yeniden üretmek için: `cd ios && YB_WRITE_SPEC=1 swift test --filter MockData`
struct MockSnapshot: Codable, Equatable {
    var about: String
    var referenceDay: String
    var timeZone: String
    var userName: String
    /// Profil (borç planı ayarı, asistan sayacı, bildirim tercihleri); sunucu örnek görünümü bununla kurar.
    var profile: FinanceProfile
    var accounts: [Account]
    var transactions: [Transaction]
    var budgets: [Budget]
    var goals: [Goal]
    var recurring: [RecurringPayment]
    var notifications: [AppNotification]
    var history: [MonthSummary]

    static let about = "MockData'nın JSON dışa aktarımı (iOS modellerinin Codable biçimi). Tutarlar ondalık metin, tarihler İstanbul saatiyle ISO 8601. " +
        "MockData'da her açılışta üretilen kimlikler sıraya göre sabitlenir: 0B… hareket, 0D… bütçe, 0E… tekrarlayan ödeme, 0F… bildirim. " +
        "Sunucu örnek görünümü (spec/mock-view.json) bu veriden hesaplar. " +
        "Üretmek için: cd ios && YB_WRITE_SPEC=1 swift test --filter MockData"

    /// MockData'dan kararlı bir görüntü. Sabit kimlikler (MockData.ID, sürüm hanesi 0) korunur;
    /// `UUID()` ile üretilenler (sürüm 4) koleksiyon önekiyle ve sırayla yeniden adlandırılır.
    static func fromMockData() throws -> MockSnapshot {
        MockSnapshot(about: about, referenceDay: String(WireFormat.dateString(AppClock.today).prefix(10)),
                     timeZone: AppClock.calendar.timeZone.identifier, userName: MockData.userName,
                     profile: MockData.profile,
                     accounts: try stable(MockData.accounts, prefix: "0A000000"),
                     transactions: try stable(MockData.transactions, prefix: "0B000000"),
                     budgets: try stable(MockData.budgets, prefix: "0D000000"),
                     goals: try stable(MockData.goals, prefix: "0C000000"),
                     recurring: try stable(MockData.recurring, prefix: "0E000000"),
                     notifications: try stable(MockData.notifications, prefix: "0F000000"),
                     history: MockData.history)
    }

    private static func stable<T: Codable & Identifiable>(_ items: [T], prefix: String) throws -> [T] where T.ID == UUID {
        try items.enumerated().map { index, item in
            guard item.id.uuid.6 >> 4 == 4 else { return item }
            let id = try #require(UUID(uuidString: prefix + String(format: "-0000-0000-0000-%012X", index + 1)))
            // `id` sabit (let); kopyayı JSON üzerinden yeni kimlikle kurar.
            var object = try #require(try JSONSerialization.jsonObject(with: JSONEncoder().encode(item)) as? [String: Any])
            object["id"] = id.uuidString
            return try JSONDecoder().decode(T.self, from: JSONSerialization.data(withJSONObject: object))
        }
    }

    /// spec dosyalarının yazımı: 2 boşluk girinti, sıralı anahtarlar, "anahtar": değer; U+00A0, U+202F ve U+2212 kaçışlı.
    static func specText<T: Encodable>(_ value: T) throws -> String {
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        var text = String(decoding: try encoder.encode(value), as: UTF8.self)
        text = text.replacingOccurrences(of: #"(?m)^(\s*"(?:[^"\\]|\\.)*") : "#, with: "$1: ", options: .regularExpression)
        for (character, escape) in [("\u{00A0}", "\\u00a0"), ("\u{202F}", "\\u202f"), ("\u{2212}", "\\u2212")] {
            text = text.replacingOccurrences(of: character, with: escape)
        }
        return text + "\n"
    }
}

@Suite("spec/mock-data.json")
struct MockDataTests {
    static let fileName = "mock-data.json"

    @Test("Dışa aktarım spec dosyasıyla aynı")
    func exportMatchesSpec() throws {
        let text = try MockSnapshot.specText(try MockSnapshot.fromMockData())
        if ProcessInfo.processInfo.environment["YB_WRITE_SPEC"] == "1" {
            try text.write(to: Fixture.url(Self.fileName), atomically: true, encoding: .utf8)
        }
        let current = try Data(contentsOf: Fixture.url(Self.fileName))
        let expected = try JSONSerialization.jsonObject(with: current) as? NSDictionary
        let actual = try JSONSerialization.jsonObject(with: Data(text.utf8)) as? NSDictionary
        #expect(actual == expected, "spec/mock-data.json güncel değil: cd ios && YB_WRITE_SPEC=1 swift test --filter MockData")
    }

    @Test("Spec dosyası modellere geri çözülür (Codable gidiş-dönüş)")
    func specDecodesToMockData() throws {
        let decoded = try Fixture.load(Self.fileName, as: MockSnapshot.self)
        let snapshot = try MockSnapshot.fromMockData()
        #expect(decoded.accounts == snapshot.accounts)
        #expect(decoded.transactions == snapshot.transactions)
        #expect(decoded.budgets == snapshot.budgets)
        #expect(decoded.goals == snapshot.goals)
        #expect(decoded.recurring == snapshot.recurring)
        #expect(decoded.notifications == snapshot.notifications)
        #expect(decoded.history == snapshot.history)
        #expect(decoded == snapshot)
    }

    @Test("Kimlikler benzersiz, hesaplara başvurular geçerli")
    func identifiers() throws {
        let s = try MockSnapshot.fromMockData()
        let all = s.accounts.map(\.id) + s.transactions.map(\.id) + s.budgets.map(\.id) + s.goals.map(\.id) +
            s.recurring.map(\.id) + s.notifications.map(\.id)
        #expect(Set(all).count == all.count)
        #expect(all.allSatisfy { $0.uuid.6 >> 4 == 0 }, "rastgele kimlik kalmamalı")
        let accountIDs = Set(s.accounts.map(\.id))
        let references = s.transactions.flatMap { [$0.accountID, $0.toAccountID] } + s.goals.map(\.accountID) + s.recurring.map(\.accountID)
        #expect(references.compactMap { $0 }.allSatisfy(accountIDs.contains))
        #expect(s.transactions.first?.id == MockData.ID.mahalleMarketToday)
    }

    @Test("JSON biçimi: ondalık metin, İstanbul saatli ISO tarih")
    func wireFormatInExport() throws {
        let text = try MockSnapshot.specText(try MockSnapshot.fromMockData())
        #expect(text.contains(#""balance": "8742.30""#))
        #expect(text.contains(#""amount": "642.50""#))
        #expect(text.contains(#""date": "2026-09-26T14:32:00+03:00""#))
        #expect(text.contains(#""monthlyInterestPercent": "4.25""#))
        #expect(text.contains(#""kind": "creditCard""#))
        #expect(text.contains(#""tone": "warning""#))
        #expect(!text.contains("\u{00A0}") && !text.contains("\u{2212}"))
    }
}

@Suite("WireFormat")
struct WireFormatTests {
    @Test("Ondalık metin")
    func decimalString() throws {
        let cases: [(String, String)] = [("8742.3", "8742.30"), ("17080", "17080.00"), ("0", "0.00"), ("-640", "-640.00"),
                                         ("4.25", "4.25"), ("3.195", "3.195"), ("0.1", "0.10")]
        for (input, expected) in cases {
            #expect(WireFormat.decimalString(try #require(Decimal(string: input))) == expected)
        }
        for valid in ["8742.30", "-640", "0", "20"] { #expect(WireFormat.decimal(from: valid) != nil, "\(valid)") }
        for invalid in ["", "-", "8.742,30", "1,5", ".5", "5.", "1e5", " 5", "+5", "1.2.3"] {
            #expect(WireFormat.decimal(from: invalid) == nil, "\(invalid)")
        }
    }

    @Test("ISO 8601 tarih")
    func dates() throws {
        let date = AppClock.date(2026, 9, 26, 14, 32)
        #expect(WireFormat.dateString(date) == "2026-09-26T14:32:00+03:00")
        #expect(WireFormat.date(from: "2026-09-26T14:32:00+03:00") == date)
        #expect(WireFormat.date(from: "2026-09-26T11:32:00Z") == date)
        #expect(WireFormat.date(from: "2026-09-26T14:32:00+0300") == date)
        let fractional = date.addingTimeInterval(0.25)
        #expect(WireFormat.dateString(fractional) == "2026-09-26T14:32:00.250+03:00")
        #expect(WireFormat.date(from: WireFormat.dateString(fractional)) == fractional)
        #expect(WireFormat.date(from: "2026-09-26") == nil)
    }

    @Test("Ondalık metin en çok 8 ondalık: sunucunun 34 anlamlı basamak sınırı aşılmaz")
    func decimalScale() throws {
        let third = Decimal(1) / Decimal(3)
        #expect(WireFormat.decimalString(third) == "0.33333333")
        #expect(WireFormat.decimalString(Decimal(200) / Decimal(3)) == "66.66666667")
        #expect(WireFormat.decimalString(try #require(Decimal(string: "12345678901234567890.123456789"))) ==
            "12345678901234567890.12345679")
        #expect(WireFormat.decimalString(try #require(Decimal(string: "-0.000000001"))) == "0.00")
        #expect(WireFormat.decimalString(try #require(Decimal(string: "1748.46"))) == "1748.46")
        let digits = WireFormat.decimalString(Decimal(1_000_000) / Decimal(7)).filter(\.isNumber).drop { $0 == "0" }
        #expect(digits.count <= 34)
    }

    @Test("Tarih milisaniyeye yuvarlanır; çöz-yaz gidiş dönüşü kaymaz")
    func dateMilliseconds() throws {
        let base = AppClock.date(2026, 9, 26, 14, 32)
        #expect(WireFormat.dateString(base.addingTimeInterval(0.1236)) == "2026-09-26T14:32:00.124+03:00")
        #expect(WireFormat.dateString(base.addingTimeInterval(0.0004)) == "2026-09-26T14:32:00+03:00")
        #expect(WireFormat.dateString(base.addingTimeInterval(59.9996)) == "2026-09-26T14:33:00+03:00")
        #expect(WireFormat.dateString(base.addingTimeInterval(0.007)) == "2026-09-26T14:32:00.007+03:00")
        #expect(WireFormat.dateString(base.addingTimeInterval(-0.5)) == "2026-09-26T14:31:59.500+03:00")
        for i in 0..<2_000 {
            let date = base.addingTimeInterval(Double(i) * 0.0137 + 0.000_4)
            let text = WireFormat.dateString(date)
            let parsed = try #require(WireFormat.date(from: text))
            #expect(WireFormat.dateString(parsed) == text, "\(text)")
            #expect(abs(parsed.timeIntervalSince(date)) <= 0.000_5 + 1e-6)
        }
    }

    @Test("Kodlayıcı ayarından bağımsız; çözerken sayı tutar da kabul")
    func encoderIndependent() throws {
        let budget = Budget(id: MockData.ID.maas, category: .market, limit: 6_000)
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .secondsSince1970
        encoder.outputFormatting = .sortedKeys
        #expect(String(decoding: try encoder.encode(budget), as: UTF8.self) ==
            #"{"category":"market","id":"0A000000-0000-0000-0000-000000000001","isFixed":false,"limit":"6000.00"}"#)

        let summary = MonthSummary(month: AppClock.date(2026, 8, 1), income: 42_500, expense: 34_200, netWorth: 22_160)
        #expect(String(decoding: try encoder.encode(summary), as: UTF8.self).contains(#""month":"2026-08-01T12:00:00+03:00""#))

        let numeric = #"{"category":"market","id":"0A000000-0000-0000-0000-000000000001","isFixed":false,"limit":6000.5}"#
        #expect(try JSONDecoder().decode(Budget.self, from: Data(numeric.utf8)).limit == Decimal(string: "6000.5"))
        let broken = #"{"category":"market","id":"0A000000-0000-0000-0000-000000000001","isFixed":false,"limit":"6.000,50"}"#
        #expect(throws: DecodingError.self) { try JSONDecoder().decode(Budget.self, from: Data(broken.utf8)) }
    }
}
