import Foundation

enum PayoffStrategy: String, CaseIterable, Identifiable, Hashable, Sendable, Codable {
    /// Çığ: önce en yüksek faizli borç.
    case avalanche
    /// Kartopu: önce en küçük borç.
    case snowball

    var id: String { rawValue }

    var title: String {
        switch self {
        case .avalanche: "Çığ"
        case .snowball: "Kartopu"
        }
    }

    var explanation: String {
        switch self {
        case .avalanche: "Önce en yüksek faizli borca ek ödeme yapılır; toplam faiz en azdır."
        case .snowball: "Önce en küçük borç kapanır; hızlı kazanımlar motive eder."
        }
    }
}

struct DebtPlanInput: Identifiable, Hashable, Sendable {
    let id: UUID
    let name: String
    let balance: Decimal
    /// Aylık faiz oranı yüzdesi (4.25 = %4,25). Faizsizse 0.
    let monthlyRatePercent: Decimal
    let minimumPayment: Decimal
}

struct DebtPlanResult: Sendable {
    let strategy: PayoffStrategy
    let monthlyBudget: Decimal
    /// Kapanış sırası (ilk kapanan önce).
    let order: [UUID]
    /// Borcun kapandığı ay (1 = önümüzdeki ay).
    let payoffMonth: [UUID: Int]
    let months: Int
    let totalInterest: Decimal
    /// Ay ay birikimli faiz (0. eleman = başlangıç, 0).
    let cumulativeInterest: [Decimal]
    /// Ay ay kalan toplam borç (0. eleman = başlangıç).
    let totalBalance: [Decimal]
    /// İlk ayda her borca yapılacak ödeme.
    let firstMonthPayments: [UUID: Decimal]
    /// Bütçe asgari ödemelere yetmiyorsa false.
    let isFeasible: Bool

    func payoffDate(_ id: UUID, from start: Date = AppClock.today) -> Date? {
        guard let m = payoffMonth[id] else { return nil }
        return AppClock.addMonths(m, to: start)
    }

    func debtFreeDate(from start: Date = AppClock.today) -> Date {
        AppClock.addMonths(months, to: start)
    }
}

/// Deterministik borç kapatma simülasyonu. AI rakam üretmez; tüm rakamlar buradan gelir.
enum DebtPlanner {
    static func simulate(_ debts: [DebtPlanInput], monthlyBudget: Decimal, strategy: PayoffStrategy, maxMonths: Int = 240) -> DebtPlanResult {
        var balance: [UUID: Decimal] = [:]
        for d in debts { balance[d.id] = d.balance }
        let byID = Dictionary(uniqueKeysWithValues: debts.map { ($0.id, $0) })

        var payoffMonth: [UUID: Int] = [:]
        var order: [UUID] = []
        var cumulative: [Decimal] = [0]
        var totals: [Decimal] = [debts.reduce(0) { $0 + $1.balance }]
        var interestSum: Decimal = 0
        var firstMonth: [UUID: Decimal] = [:]
        var feasible = true
        var month = 0

        func priority(_ ids: [UUID]) -> [UUID] {
            ids.sorted { a, b in
                let da = byID[a]!, db = byID[b]!
                switch strategy {
                case .avalanche:
                    if da.monthlyRatePercent != db.monthlyRatePercent { return da.monthlyRatePercent > db.monthlyRatePercent }
                    return (balance[a] ?? 0) < (balance[b] ?? 0)
                case .snowball:
                    if (balance[a] ?? 0) != (balance[b] ?? 0) { return (balance[a] ?? 0) < (balance[b] ?? 0) }
                    return da.monthlyRatePercent > db.monthlyRatePercent
                }
            }
        }

        while month < maxMonths {
            let active = debts.map(\.id).filter { (balance[$0] ?? 0) > 0 }
            if active.isEmpty { break }
            month += 1

            // 1) Faiz
            for id in active {
                let rate = (byID[id]!.monthlyRatePercent) / 100
                let interest = ((balance[id] ?? 0) * rate).rounded(2)
                balance[id] = (balance[id] ?? 0) + interest
                interestSum += interest
            }

            // 2) Asgari ödemeler
            var budget = monthlyBudget
            var paidThisMonth: [UUID: Decimal] = [:]
            for id in active {
                let due = min(byID[id]!.minimumPayment, balance[id] ?? 0)
                let pay = min(due, budget)
                if pay < due { feasible = false }
                balance[id] = (balance[id] ?? 0) - pay
                paidThisMonth[id, default: 0] += pay
                budget -= pay
            }

            // 3) Kalan bütçe öncelik sırasına göre
            for id in priority(active) where budget > 0 {
                let b = balance[id] ?? 0
                guard b > 0 else { continue }
                let pay = min(b, budget)
                balance[id] = b - pay
                paidThisMonth[id, default: 0] += pay
                budget -= pay
            }

            if month == 1 { firstMonth = paidThisMonth }

            for id in active where (balance[id] ?? 0) <= 0 && payoffMonth[id] == nil {
                payoffMonth[id] = month
                order.append(id)
            }
            cumulative.append(interestSum)
            totals.append(balance.values.reduce(0, +))

            if !feasible && month > 1 && totals[totals.count - 1] >= totals[totals.count - 2] { break }
        }

        return DebtPlanResult(strategy: strategy, monthlyBudget: monthlyBudget, order: order, payoffMonth: payoffMonth,
                              months: month, totalInterest: interestSum.rounded(2), cumulativeInterest: cumulative,
                              totalBalance: totals, firstMonthPayments: firstMonth, isFeasible: feasible)
    }
}
