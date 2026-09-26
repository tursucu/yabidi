import Foundation
import Testing
@testable import YabidiModel

/// spec/debt-plan.json. Borç planı simülasyonu sunucudadır ve bütün durumları Go testleri geçer (api/internal/calc);
/// burada örnek görünümün (spec/mock-view.json) çığ ve kartopu planları fikstürün `mock-` durumlarıyla karşılaştırılır.
struct DebtPlanFixture: Decodable, Sendable {
    struct Debt: Decodable, Sendable {
        let key: String
        let name: String
        let balance: String
        let monthlyRatePercent: String
        let minimumPayment: String
    }

    struct Expected: Decodable, Sendable {
        let isFeasible: Bool
        let months: Int
        let debtFreeMonth: String?
        let totalInterest: String
        let order: [String]
        let payoffMonth: [String: Int]
        let firstMonthPayments: [String: String]
    }

    struct Case: Decodable, Sendable, CustomTestStringConvertible {
        let name: String
        let strategy: String
        let monthlyBudget: String
        let debts: [Debt]
        let expected: Expected
        var testDescription: String { name }
        var isMock: Bool { name.hasPrefix("mock-") }
    }

    let referenceDay: String
    let cases: [Case]
}

@Suite("spec/debt-plan.json")
struct DebtPlanTests {
    @Test("Örnek görünümün planları mock durumlarıyla aynı", arguments: try Spec.debtPlan().cases.filter(\.isMock))
    func mockPlans(_ c: DebtPlanFixture.Case) throws {
        let store = AppStore(mode: .demo)
        let strategy = try #require(PayoffStrategy(rawValue: c.strategy))
        let plan = try #require(store.debtPlan(for: strategy))
        let accounts = try c.debts.map { debt in
            try #require(store.accounts.first { $0.name == debt.name }, "\(debt.name) yok")
        }
        for (debt, account) in zip(c.debts, accounts) {
            #expect(account.balance == (try dec(debt.balance)), "\(debt.name) bakiye")
            #expect((account.monthlyInterestPercent ?? 0) == (try dec(debt.monthlyRatePercent)), "\(debt.name) faiz")
            #expect((account.minimumPayment ?? 0) == (try dec(debt.minimumPayment)), "\(debt.name) asgari")
        }
        let keys = Dictionary(uniqueKeysWithValues: zip(accounts.map(\.id), c.debts.map(\.key)))
        let expected = c.expected

        #expect(plan.monthlyBudget == (try dec(c.monthlyBudget)))
        #expect(plan.isFeasible == expected.isFeasible)
        #expect(plan.months == expected.months)
        #expect(plan.totalInterest == (try dec(expected.totalInterest)))
        #expect(plan.order.compactMap { keys[$0] } == expected.order)
        #expect(Dictionary(uniqueKeysWithValues: plan.payoffs.compactMap { p in keys[p.accountID].map { ($0, p.month) } })
            == expected.payoffMonth)
        let first = Dictionary(uniqueKeysWithValues: plan.firstMonthPayments.compactMap { p in
            keys[p.accountID].map { ($0, WireFormat.decimalString(p.amount)) }
        })
        #expect(first == expected.firstMonthPayments)
        if let month = expected.debtFreeMonth {
            let parts = AppClock.calendar.dateComponents([.year, .month], from: plan.debtFreeDate)
            #expect(String(format: "%04d-%02d", parts.year ?? 0, parts.month ?? 0) == month)
        }
        #expect(plan.cumulativeInterest.first?.value == 0)
        #expect(plan.cumulativeInterest.last?.value == plan.totalInterest)
        #expect(plan.totalBalance.count == plan.months + 1)
    }

    @Test("Kayıtlı plan kayıtlı yöntemle aynı")
    func currentPlan() throws {
        let store = AppStore(mode: .demo)
        #expect(store.debtPlan == store.debtPlan(for: store.debtStrategy))
        #expect(store.debts.interestDifference
            == (try #require(store.debtPlan(for: .snowball)).totalInterest - #require(store.debtPlan(for: .avalanche)).totalInterest))
    }
}
