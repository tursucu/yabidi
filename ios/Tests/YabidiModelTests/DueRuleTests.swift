import Foundation
import Testing
@testable import YabidiModel

/// spec/due-badges.json. Kalan gün ve rozet tonu (pencereler) sunucudadır (`dueDaysLeft`, `dueTone`); telefon rozetin
/// metnini ve sembolünü seçer (`DueRule`). Örnek görünümün tarihleri fikstürün `mock` satırlarına uymalı.
struct DueBadgeFixture: Decodable, Sendable {
    struct Windows: Decodable, Sendable {
        let debt: Int
        let soon: Int
    }

    struct Case: Decodable, Sendable, CustomTestStringConvertible {
        let daysLeft: Int
        let window: Int
        let tone: String
        let text: String
        let symbol: String
        var testDescription: String { "\(daysLeft) gün, pencere \(window)" }
    }

    struct Mock: Decodable, Sendable {
        struct Row: Decodable, Sendable {
            let name: String
            let kind: String
            let date: String
            let window: String
            let daysLeft: Int
            let tone: String
        }

        let today: String
        let rows: [Row]
    }

    let windows: Windows
    let cases: [Case]
    let mock: Mock
}

@Suite("spec/due-badges.json")
struct DueRuleTests {
    /// Fikstürün metni Türkçedir; uygulamanın Türkçe katalog değeriyle karşılaştırılır (metin dile göre değişir).
    @Test("DueRule metin ve sembol", arguments: try Spec.dueBadges().cases)
    func rule(_ c: DueBadgeFixture.Case) throws {
        let label = DueRule.label(daysLeft: c.daysLeft)
        #expect(CatalogFixture.text(label, language: "tr", c.daysLeft) == c.text)
        #expect(DueRule.symbol(daysLeft: c.daysLeft) == c.symbol)
        #expect(DueTone(rawValue: c.tone) != nil, "\(c.tone) sunucunun ton adı değil")
    }

    @Test("DueRule İngilizce metni (katalogsuz varsayılan)")
    func englishText() {
        #expect(DueRule.text(daysLeft: -3) == "Overdue")
        #expect(DueRule.text(daysLeft: 0) == "Today")
        #expect(DueRule.text(daysLeft: 1) == "Tomorrow")
        #expect(DueRule.text(daysLeft: 16) == "In 16 days")
    }

    @Test("Örnek görünümün kalan günleri ve tonları")
    func mockView() throws {
        let fixture = try Spec.dueBadges()
        let store = AppStore(mode: .demo)
        #expect(AppClock.today == (try isoDate(fixture.mock.today)))
        for row in fixture.mock.rows {
            let expectedTone = try #require(DueTone(rawValue: row.tone))
            switch row.kind {
            case "account":
                let account = try #require(store.accounts.first { $0.name == row.name }, "\(row.name) yok")
                #expect(account.nextPaymentDate == (try isoDate(row.date)), "\(row.name) tarih")
                let status = try #require(store.debtStatus(account.id), "\(row.name) borç durumu yok")
                #expect(status.dueDaysLeft == row.daysLeft, "\(row.name) kalan gün")
                #expect(status.dueTone == expectedTone, "\(row.name) ton")
                #expect(store.accountStat(account.id)?.dueTone == expectedTone, "\(row.name) hesap satırı tonu")
            case "recurring":
                let payment = try #require(store.recurring.first { $0.title == row.name }, "\(row.name) yok")
                #expect(payment.nextDate == (try isoDate(row.date)), "\(row.name) tarih")
                let status = try #require(store.recurringStatus(payment.id), "\(row.name) durum yok")
                #expect(status.daysLeft == row.daysLeft, "\(row.name) kalan gün")
                #expect(status.dueTone == expectedTone, "\(row.name) ton")
            default:
                Issue.record("bilinmeyen tür: \(row.kind)")
            }
        }
    }
}
