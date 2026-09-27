import Foundation
import Testing
@testable import YabidiModel

/// spec/widget-summary.json: sunucunun widget özeti (`GET /v1/widget/summary`, api/internal/widget) örnek veriyle,
/// tutarlar açık ve gizli. Widget bu yanıtı çözer ve yalnızca biçimler; hiçbir rakamı hesaplamaz.
@Suite("spec/widget-summary.json ve widget özeti")
struct WidgetSummaryTests {
    struct File: Decodable {
        let shown: WidgetSummary
        let hidden: WidgetSummary
    }

    static func file() throws -> File { try Fixture.load("widget-summary.json") }

    @Test("Sunucunun özeti widget modeline çözülür")
    func decodesShown() throws {
        let s = try Self.file().shown
        #expect(s.today == AppClock.today)
        #expect(s.currency == "TRY")
        #expect(!s.amountsHidden)
        #expect(s.todayTotal == (try dec("-1732.40")))
        #expect(s.todayCount == 5)
        #expect(s.budget.month == AppClock.startOfMonth(AppClock.today))
        #expect(s.budget.count == 9)
        #expect(s.budget.limit == (try dec("37500.00")))
        #expect(s.budget.spent == (try dec("31860.40")))
        #expect(s.budget.remaining == (try dec("5639.60")))
        #expect(abs(s.budget.progress - 0.8496106666666667) < 1e-12)
        #expect(s.budget.state == .warning)
        #expect(s.budget.daysLeft == 4)
        #expect(s.budget.critical.map(\.category) == [.entertainment, .food])
        #expect(s.budget.critical.map(\.state) == [.over, .warning])
        #expect(s.budget.critical.first?.spent == (try dec("1720.00")))
        #expect(s.budget.critical.first?.limit == (try dec("1500.00")))
        #expect(s.netWorth.value == (try dec("23397.70")))
        #expect(s.netWorth.changeThisMonth == 0)
        let payment = try #require(s.nextPayment)
        #expect(payment.accountId == UUID(uuidString: "0A000000-0000-0000-0000-000000000007"))
        #expect(payment.title == "İhtiyaç kredisi")
        #expect(payment.kind == .loan)
        #expect(payment.currency == "TRY")
        #expect(payment.date == (try isoDate("2026-10-01T12:00:00+03:00")))
        #expect(payment.daysLeft == 5)
        #expect(payment.amount == (try dec("2130.00")))
    }

    @Test("Gizli modda tutarlar gelmez; sayılar, oranlar ve durumlar aynı kalır")
    func hiddenHasNoAmounts() throws {
        let file = try Self.file()
        #expect(file.hidden.amountsHidden)
        #expect(file.hidden.todayTotal == nil)
        #expect(file.hidden.nextPayment?.amount == nil)
        #expect(file.hidden.budget.critical.allSatisfy { $0.spent == nil && $0.limit == nil })
        #expect(file.hidden == file.shown.masked)
    }

    /// Örnek veri modu ve galeri önizlemesi aynı modeli örnek görünümden kurar. Net değerin bu ayki değişimi örnek
    /// modun sabit geçmişinden gelir (1.237,70 ₺); sunucu gerçek kullanıcı için geçmişi hareketlerden hesaplar.
    @Test("Örnek görünümden kurulan özet sunucununkiyle aynı rakamları gösterir")
    func demoMatchesServer() throws {
        let demo = WidgetSummary(view: try #require(FinanceView.demo))
        var server = try Self.file().shown
        #expect(demo.netWorth.changeThisMonth == (try dec("1237.70")))
        server.netWorth.changeThisMonth = demo.netWorth.changeThisMonth
        #expect(demo == server)
    }
}
