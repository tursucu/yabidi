import Foundation
import Testing
@testable import YabidiModel

/// spec/budget-thresholds.json. Bütçe durumu kuralı (`cases`, `progress`) sunucudadır ve Go testleri geçer
/// (api/internal/calc); telefon sunucunun verdiği durumu gösterir. Burada örnek görünümün (spec/mock-view.json) aynı
/// fikstürün `mock` satırlarına uyduğu denetlenir.
struct BudgetFixture: Decodable, Sendable {
    struct Case: Decodable, Sendable {
        let name: String
        let spent: String
        let limit: String
        let isFixed: Bool?
        let expected: String
    }

    struct ProgressCase: Decodable, Sendable {
        let progress: Double
        let expected: String
    }

    struct Mock: Decodable, Sendable {
        struct Row: Decodable, Sendable {
            let category: String
            let spent: String
            let limit: String
            let isFixed: Bool?
            let expected: String
        }

        let rows: [Row]
    }

    let warningPercent: Int
    let cases: [Case]
    let progress: [ProgressCase]
    let mock: Mock
}

@Suite("spec/budget-thresholds.json")
struct BudgetTests {
    @Test("Örnek görünümün bütçe satırları fikstürle aynı (harcama, limit, sabit, durum)")
    func mockView() throws {
        let rows = try Spec.budget().mock.rows
        let statuses = AppStore(mode: .demo).budgetStatuses
        #expect(statuses.map(\.category.rawValue) == rows.map(\.category))
        for (status, row) in zip(statuses, rows) {
            let expected = try #require(BudgetState(rawValue: row.expected))
            #expect(status.spent == (try dec(row.spent)), "\(row.category) harcama")
            #expect(status.limit == (try dec(row.limit)), "\(row.category) limit")
            #expect(status.isFixed == (row.isFixed ?? false), "\(row.category) sabit")
            #expect(status.state == expected, "\(row.category) durum")
        }
    }

    @Test("Toplam halka durumu fikstürün oran kuralına uyar")
    func ringState() throws {
        let store = AppStore(mode: .demo)
        let progress = store.budgetProgress
        let expected: BudgetState = progress > 1 ? .over : (progress * 100 >= Double(try Spec.budget().warningPercent) ? .warning : .normal)
        #expect(store.budgetState == expected)
    }

    @Test("Fikstürün durum adları uygulamanın durumlarıdır")
    func stateNames() throws {
        let fixture = try Spec.budget()
        for name in fixture.cases.map(\.expected) + fixture.progress.map(\.expected) {
            #expect(BudgetState(rawValue: name) != nil, "\(name)")
        }
    }
}
