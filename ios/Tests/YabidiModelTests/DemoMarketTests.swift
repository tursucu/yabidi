import Foundation
import Testing
@testable import YabidiModel

/// Pazara göre örnek veri: ABD (spec/mock-data.us.json → mock-view.us.json), Kanada (mock-data.ca.json →
/// mock-view.ca.json) ve Türkiye (mock-data.json → mock-view.json). Görünümleri sunucu üretir
/// (api/internal/calc/demoexport); uygulama `DemoMarket` ile birini seçip gösterir. Paket testleri Türkiye setiyle
/// çalışır (`DemoMarket.current == .tr`); diğer setler dosyadan okunur.
@Suite("Pazara göre örnek veri")
struct DemoMarketTests {
    @Test("Seçim: argüman → Türkçe cihaz dili → bölge → ABD")
    func resolve() {
        let cases: [(String?, [String], String?, DemoMarket)] = [
            ("us", ["tr-TR"], "TR", .us),         // argüman her şeyden önce
            ("CA", ["en-US"], "US", .ca),         // büyük/küçük harf fark etmez
            ("tr", ["en-US"], "US", .tr),
            ("xx", ["en-US"], "CA", .ca),         // tanınmayan argüman yok sayılır
            (nil, ["tr-TR", "en-US"], "US", .tr), // Türkçe arayüz: TR ekran görüntüsü tabanı
            (nil, ["tr"], nil, .tr),
            (nil, ["en-US", "tr-TR"], "TR", .tr), // yabidi-snap simülatörü (en_TR)
            (nil, ["en-US"], "US", .us),
            (nil, ["en-CA"], "CA", .ca),
            (nil, ["fr-CA"], "ca", .ca),
            (nil, ["de-DE"], "DE", .us),          // diğer ülkeler ABD
            (nil, ["en-GB"], nil, .us),
            (nil, [], nil, .us),
        ]
        for (argument, languages, region, expected) in cases {
            #expect(DemoMarket.resolve(argument: argument, languages: languages, region: region) == expected,
                    "\(argument ?? "–") \(languages) \(region ?? "–")")
        }
        #expect(DemoMarket.current == .tr, "paket testleri Türkiye setiyle")
        #expect(Fmt.defaultCurrency == "TRY")
    }

    @Test("Setin para birimi, saat dilimi ve dosyası")
    func properties() {
        #expect(DemoMarket.allCases.map(\.currency) == ["USD", "CAD", "TRY"])
        #expect(DemoMarket.allCases.map(\.timeZoneIdentifier) == ["America/New_York", "America/Toronto", "Europe/Istanbul"])
        #expect(DemoMarket.allCases.map(\.resourceName) == ["mock-view.us", "mock-view.ca", "mock-view"])
        // Biçim yerel ayarındır (L10n.locale); Türkçede tasarımın yazımı, diğer dillerde CLDR.
        let tr = Locale(identifier: "tr_TR")
        #expect(Fmt.symbol(for: "CAD", locale: tr) == "CA$")
        #expect(Fmt.money(1_250.5, currency: "USD", locale: tr) == "1.250,50\u{00A0}$")
        #expect(Fmt.money(1_250.5, currency: "USD", locale: Locale(identifier: "en_US")) == "$1,250.50")
        #expect(Fmt.money(1_250.5, currency: "CAD", locale: Locale(identifier: "en_CA")) == "$1,250.50")
    }

    @Test("Paketteki kopyalar spec dosyalarıyla birebir aynı", arguments: DemoMarket.allCases)
    func bundledCopies(_ market: DemoMarket) throws {
        let name = market.resourceName + ".json"
        let copy = Fixture.directory.deletingLastPathComponent().appendingPathComponent("ios/Shared/Model/DemoData/\(name)")
        #expect(try Data(contentsOf: Fixture.url(name)) == Data(contentsOf: copy), "cp spec/\(name) ios/Shared/Model/DemoData/\(name)")
    }

    @Test("Görünüm setin birimi ve saat dilimiyle çözülür", arguments: DemoMarket.allCases)
    func views(_ market: DemoMarket) throws {
        let file = try #require(FinanceView.demoFile(for: market), "paketteki \(market.resourceName).json okunamadı")
        let view = file.financeView
        #expect(view.profile.baseCurrency == market.currency)
        #expect(view.timeZone == market.timeZoneIdentifier && view.profile.timeZone == market.timeZoneIdentifier)
        #expect(view.daysLeftInMonth == 4)
        #expect(view.accounts.allSatisfy { $0.currency == market.currency })
        #expect(view.transactions.allSatisfy { $0.currency == market.currency })
        #expect(view.transactions.first?.id == MockData.ID.mahalleMarketToday, "0B…01 bugünün market alışverişi")
        #expect(view.accounts.contains { $0.id == MockData.ID.maas && $0.kind == .bank }, "0A…01 ana banka hesabı")
        #expect(view.accounts.contains { $0.id == MockData.ID.garanti && $0.kind == .creditCard }, "0A…05 ödeme sayfasının kartı")
        #expect(view.goals.first?.id == MockData.ID.acilFon, "0C…01 acil durum fonu")
        #expect(view.debts.plan?.isFeasible == true)
        if market != .tr {
            // ABD ve Kanada hikâyesi: tek sorun yeme-içme bütçesinin sınırda olması (TR'de eğlence de aşılmış).
            #expect(view.dashboard.budget.lines.filter { $0.state == .warning }.map(\.category) == [.food])
            #expect(view.dashboard.budget.lines.allSatisfy { $0.state != .over })
            #expect(view.dashboard.budget.state == .normal)
        }
        let previews = try #require(file.previews)
        #expect(previews.payment?.first?.result.closesDebt == true && previews.payment?.first?.result.insufficientFunds == false)
        #expect(previews.transaction?.first?.input.currency == market.currency)
        #expect(previews.debtPlan?.count == 3)
    }

    @Test("ABD ve Kanada verisi modellere çözülür", arguments: [DemoMarket.us, .ca])
    func mockData(_ market: DemoMarket) throws {
        let data = try Fixture.load("mock-data.\(market.rawValue).json", as: MockSnapshot.self)
        #expect(data.referenceDay == "2026-09-26")
        #expect(data.timeZone == market.timeZoneIdentifier && data.profile.timeZone == market.timeZoneIdentifier)
        #expect(data.profile.baseCurrency == market.currency)
        #expect(data.accounts.allSatisfy { $0.currency == market.currency })
        #expect(data.transactions.allSatisfy { $0.currency == market.currency && $0.approxTRY == nil })
        let all = data.accounts.map(\.id) + data.transactions.map(\.id) + data.budgets.map(\.id) + data.goals.map(\.id) +
            data.recurring.map(\.id) + data.notifications.map(\.id)
        #expect(Set(all).count == all.count)
        let accountIDs = Set(data.accounts.map(\.id))
        let references = data.transactions.flatMap { [$0.accountID, $0.toAccountID] } + data.goals.map(\.accountID) +
            data.recurring.map(\.accountID)
        #expect(references.compactMap { $0 }.allSatisfy(accountIDs.contains))
        #expect(data.history.count == 5)
        // Kodlayıp geri çözünce aynı (Codable gidiş-dönüş).
        let again = try JSONDecoder().decode(MockSnapshot.self, from: JSONEncoder().encode(data))
        #expect(again == data)
    }
}

/// spec/demo-chat.*.json: ekran görüntüleri için örnek sohbetler. Her rakam (facts) setin görünümünde aynıdır ve
/// sohbet metninde geçer; araç girdileri api/internal/calc/demoexport testinde ayrıca denetlenir.
@Suite("spec/demo-chat.*.json")
struct DemoChatTests {
    static func json(_ name: String) throws -> [String: Any] {
        try #require(try JSONSerialization.jsonObject(with: Data(contentsOf: Fixture.url(name))) as? [String: Any])
    }

    /// "financeView.spending[category=food].amount": nokta alanları ayırır, [alan=değer] dizide ilk eşleşeni, [n] sırayı seçer.
    static func lookup(_ root: Any, _ path: String) -> Any? {
        var value: Any? = root
        var rest = Substring(path)
        while !rest.isEmpty {
            let end = rest.firstIndex { $0 == "." || $0 == "[" } ?? rest.endIndex
            let key = rest[..<end]
            if !key.isEmpty { value = (value as? [String: Any])?[String(key)] }
            rest = rest[end...]
            if rest.first == "." { rest = rest.dropFirst(); continue }
            guard rest.first == "[", let close = rest.firstIndex(of: "]") else { continue }
            let selector = rest[rest.index(after: rest.startIndex)..<close]
            rest = rest[rest.index(after: close)...]
            if rest.first == "." { rest = rest.dropFirst() }
            let list = value as? [Any] ?? []
            if let index = Int(selector) {
                value = list.indices.contains(index) ? list[index] : nil
            } else {
                let parts = selector.split(separator: "=", maxSplits: 1).map(String.init)
                guard parts.count == 2 else { return nil }
                value = list.first { item in
                    guard let field = (item as? [String: Any])?[parts[0]] else { return false }
                    return "\(field)" == parts[1]
                }
            }
            if value == nil { return nil }
        }
        return value
    }

    @Test("Rakamlar görünümle aynı ve metinde geçiyor", arguments: DemoMarket.allCases)
    func facts(_ market: DemoMarket) throws {
        let chat = try Self.json("demo-chat.\(market.rawValue).json")
        #expect(chat["market"] as? String == market.rawValue)
        let viewName = try #require(chat["view"] as? String)
        #expect(viewName == market.resourceName + ".json")
        let view = try Self.json(viewName)
        let turns = try #require(chat["turns"] as? [[String: Any]])
        #expect((3...5).contains(turns.count))
        let text = turns.flatMap { [$0["user"] as? String ?? "", $0["assistant"] as? String ?? ""] }.joined(separator: "\n")
        #expect(turns.allSatisfy { !($0["user"] as? String ?? "").isEmpty && !($0["assistant"] as? String ?? "").isEmpty })
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = try #require(TimeZone(identifier: market.timeZoneIdentifier))
        let facts = try #require(chat["facts"] as? [[String: Any]])
        #expect(!facts.isEmpty)
        for fact in facts {
            let path = try #require(fact["path"] as? String)
            let got = Self.lookup(view, path)
            let want = fact["value"]
            switch fact["kind"] as? String {
            case "percent":
                let ratio = try #require((got as? NSNumber)?.doubleValue, "\(path)")
                #expect((abs(ratio) * 100).rounded() == (want as? NSNumber)?.doubleValue, "\(path)")
            case "day":
                let date = try #require((got as? String).flatMap(WireFormat.date(from:)), "\(path)")
                let c = calendar.dateComponents([.year, .month, .day], from: date)
                #expect(String(format: "%04d-%02d-%02d", c.year ?? 0, c.month ?? 0, c.day ?? 0) == want as? String, "\(path)")
            default:
                #expect(got.map { "\($0)" } == want.map { "\($0)" }, "\(path): \(String(describing: got))")
            }
            if let display = fact["text"] as? String {
                #expect(text.contains(display), "\(path): \(display) sohbette yok")
            }
        }
    }
}
