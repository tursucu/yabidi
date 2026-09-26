import Foundation
import Testing
@testable import YabidiModel

/// spec/due-badges.json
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
    @Test("Pencereler")
    func windows() throws {
        let windows = try Spec.dueBadges().windows
        #expect(DueRule.debtWindow == windows.debt)
        #expect(DueRule.soonWindow == windows.soon)
    }

    @Test("DueRule tone, text, symbol", arguments: try Spec.dueBadges().cases)
    func rule(_ c: DueBadgeFixture.Case) throws {
        #expect(DueRule.tone(daysLeft: c.daysLeft, window: c.window) == (try #require(DueTone(rawValue: c.tone))))
        #expect(DueRule.text(daysLeft: c.daysLeft) == c.text)
        #expect(DueRule.symbol(daysLeft: c.daysLeft) == c.symbol)
    }

    @Test("MockData tarihleri")
    func mockDates() throws {
        let fixture = try Spec.dueBadges()
        #expect(AppClock.today == (try isoDate(fixture.mock.today)))
        let accounts = MockData.accounts
        let recurring = MockData.recurring
        for row in fixture.mock.rows {
            let actual: Date? = switch row.kind {
            case "account": accounts.first { $0.name == row.name }?.nextPaymentDate
            case "recurring": recurring.first { $0.title == row.name }?.nextDate
            default: nil
            }
            let date = try #require(actual, "\(row.name) MockData'da yok")
            #expect(date == (try isoDate(row.date)), "\(row.name) tarih")
            let days = DueRule.daysLeft(until: date)
            #expect(days == row.daysLeft, "\(row.name) kalan gün")
            let window = row.window == "debt" ? fixture.windows.debt : fixture.windows.soon
            #expect(DueRule.tone(daysLeft: days, window: window) == (try #require(DueTone(rawValue: row.tone))), "\(row.name) ton")
        }
    }
}
