import Foundation
import Testing
@testable import YabidiModel

/// spec/debt-plan.json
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
    @Test("DebtPlanner.simulate", arguments: try Spec.debtPlan().cases)
    func simulate(_ c: DebtPlanFixture.Case) throws {
        let strategy = try #require(PayoffStrategy(rawValue: c.strategy))
        var ids: [String: UUID] = [:]
        var keys: [UUID: String] = [:]
        var inputs: [DebtPlanInput] = []
        for debt in c.debts {
            let id = UUID()
            ids[debt.key] = id
            keys[id] = debt.key
            inputs.append(DebtPlanInput(id: id, name: debt.name, balance: try dec(debt.balance),
                                        monthlyRatePercent: try dec(debt.monthlyRatePercent),
                                        minimumPayment: try dec(debt.minimumPayment)))
        }
        let result = DebtPlanner.simulate(inputs, monthlyBudget: try dec(c.monthlyBudget), strategy: strategy)
        let expected = c.expected

        #expect(result.isFeasible == expected.isFeasible)
        #expect(result.months == expected.months)
        #expect(result.totalInterest == (try dec(expected.totalInterest)))
        #expect(result.order.compactMap { keys[$0] } == expected.order)
        #expect(Dictionary(uniqueKeysWithValues: result.payoffMonth.map { (keys[$0.key] ?? "?", $0.value) }) == expected.payoffMonth)
        let firstMonth = Dictionary(uniqueKeysWithValues: result.firstMonthPayments.map { (keys[$0.key] ?? "?", WireFormat.decimalString($0.value)) })
        #expect(firstMonth == expected.firstMonthPayments)
        if let month = expected.debtFreeMonth {
            let date = result.debtFreeDate(from: AppClock.today)
            let parts = AppClock.calendar.dateComponents([.year, .month], from: date)
            #expect(String(format: "%04d-%02d", parts.year ?? 0, parts.month ?? 0) == month)
        }
    }

    @Test("Mock durumları MockData borçlarıyla ve AppStore.debtPlan ile aynı")
    func mockCasesMatchStore() throws {
        let store = AppStore()
        let inputs = store.debtPlanInputs
        let cases = try Spec.debtPlan().cases.filter(\.isMock)
        #expect(cases.count == PayoffStrategy.allCases.count)
        for c in cases {
            #expect(inputs.map(\.name) == c.debts.map(\.name), "\(c.name): borç sırası")
            #expect(inputs.map(\.balance) == (try c.debts.map { try dec($0.balance) }), "\(c.name): bakiyeler")
            #expect(inputs.map(\.monthlyRatePercent) == (try c.debts.map { try dec($0.monthlyRatePercent) }), "\(c.name): faizler")
            #expect(inputs.map(\.minimumPayment) == (try c.debts.map { try dec($0.minimumPayment) }), "\(c.name): asgariler")
            #expect(store.debtMonthlyBudget == (try dec(c.monthlyBudget)))

            let strategy = try #require(PayoffStrategy(rawValue: c.strategy))
            let plan = store.debtPlan(strategy: strategy)
            let names = Dictionary(uniqueKeysWithValues: inputs.map { ($0.id, $0.name) })
            let keyByName = Dictionary(uniqueKeysWithValues: c.debts.map { ($0.name, $0.key) })
            #expect(plan.order.compactMap { names[$0].flatMap { keyByName[$0] } } == c.expected.order)
            #expect(plan.totalInterest == (try dec(c.expected.totalInterest)))
            #expect(plan.months == c.expected.months)
        }
    }
}
