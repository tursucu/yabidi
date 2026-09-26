import Foundation
import Testing
@testable import YabidiModel

/// spec/budget-thresholds.json
struct BudgetFixture: Decodable, Sendable {
    struct Case: Decodable, Sendable, CustomTestStringConvertible {
        let name: String
        let spent: String
        let limit: String
        let isFixed: Bool?
        let expected: String
        var testDescription: String { "\(name): \(spent) / \(limit)\(isFixed == true ? " sabit" : "")" }
    }

    struct ProgressCase: Decodable, Sendable, CustomTestStringConvertible {
        let progress: Double
        let expected: String
        var testDescription: String { "\(progress)" }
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
    @Test("Uyarı eşiği")
    func threshold() throws {
        #expect(BudgetState.warningPercent == Decimal(try Spec.budget().warningPercent))
    }

    @Test("BudgetState.classify(spent:limit:isFixed:)", arguments: try Spec.budget().cases)
    func classify(_ c: BudgetFixture.Case) throws {
        let expected = try #require(BudgetState(rawValue: c.expected))
        #expect(BudgetState.classify(spent: try dec(c.spent), limit: try dec(c.limit), isFixed: c.isFixed ?? false) == expected)
    }

    @Test("BudgetState.classify(progress:)", arguments: try Spec.budget().progress)
    func classifyProgress(_ c: BudgetFixture.ProgressCase) throws {
        #expect(BudgetState.classify(progress: c.progress) == (try #require(BudgetState(rawValue: c.expected))))
    }

    @Test("MockData: AppStore.budgetStatuses")
    func mockStore() throws {
        let rows = try Spec.budget().mock.rows
        let statuses = AppStore().budgetStatuses
        #expect(statuses.map(\.category.rawValue) == rows.map(\.category))
        for (status, row) in zip(statuses, rows) {
            let expected = try #require(BudgetState(rawValue: row.expected))
            #expect(status.spent == (try dec(row.spent)), "\(row.category) harcama")
            #expect(status.limit == (try dec(row.limit)), "\(row.category) limit")
            #expect(status.isFixed == (row.isFixed ?? false), "\(row.category) sabit")
            #expect(status.state == expected, "\(row.category) durum")
        }
    }
}
