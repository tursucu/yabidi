import Foundation

// api-calc: iOS model hesaplarından Go testleri için altın değerler üretir.
// Derleme: swiftc -D YB_DEMO_DEFAULT Sources/Model/*.swift Sources/dump/main.swift -o dump

func d(_ v: Decimal) -> String { WireFormat.decimalString(v) }
func dopt(_ v: Decimal?) -> Any { v.map { d($0) } ?? NSNull() }
func f(_ v: Double) -> String { "\(v)" }
func iso(_ v: Date) -> String { WireFormat.dateString(v) }
func dec(_ s: String) -> Decimal { Decimal(string: s, locale: Locale(identifier: "en_US_POSIX"))! }

var out: [String: Any] = [:]

// MARK: - A. Demo AppStore

func planJSON(_ p: DebtPlanResult, names: [UUID: String]) -> [String: Any] {
    [
        "strategy": p.strategy.rawValue,
        "monthlyBudget": d(p.monthlyBudget),
        "order": p.order.map { names[$0] ?? "?" },
        "payoffMonth": Dictionary(uniqueKeysWithValues: p.payoffMonth.map { (names[$0.key] ?? "?", $0.value) }),
        "months": p.months,
        "totalInterest": d(p.totalInterest),
        "cumulativeInterest": p.cumulativeInterest.map(d),
        "totalBalance": p.totalBalance.map(d),
        "firstMonthPayments": Dictionary(uniqueKeysWithValues: p.firstMonthPayments.map { (names[$0.key] ?? "?", d($0.value)) }),
        "isFeasible": p.isFeasible,
        "debtFreeDate": iso(p.debtFreeDate()),
        "payoffDates": Dictionary(uniqueKeysWithValues: p.payoffMonth.keys.map { (names[$0] ?? "?", iso(p.payoffDate($0)!)) }),
    ]
}

func storeJSON(_ s: AppStore) -> [String: Any] {
    let names = Dictionary(uniqueKeysWithValues: s.accounts.map { ($0.id, $0.name) })
    var o: [String: Any] = [:]
    o["today"] = iso(AppClock.today)
    o["netWorth"] = d(s.netWorth)
    o["assetsTotal"] = d(s.assetsTotal)
    o["liabilitiesTotal"] = d(s.liabilitiesTotal)
    o["netWorthChangeThisMonth"] = d(s.netWorthChangeThisMonth)
    o["monthIncome"] = d(s.monthIncome)
    o["monthExpense"] = d(s.monthExpense)
    o["monthNet"] = d(s.monthNet)
    o["savingsRate"] = f(s.savingsRate)
    o["expenseChangeVsLastMonth"] = f(s.expenseChangeVsLastMonth)
    o["daysLeftInMonth"] = s.daysLeftInMonth
    o["budgetStatuses"] = s.budgetStatuses.map { b -> [String: Any] in
        ["category": b.category.rawValue, "limit": d(b.limit), "spent": d(b.spent), "remaining": d(b.remaining),
         "progress": f(b.progress), "state": b.state.rawValue, "isFixed": b.isFixed,
         "percentRounded": Int((b.progress * 100).rounded())]
    }
    o["budgetLimitTotal"] = d(s.budgetLimitTotal)
    o["budgetSpentTotal"] = d(s.budgetSpentTotal)
    o["budgetRemaining"] = d(s.budgetRemaining)
    o["budgetProgress"] = f(s.budgetProgress)
    let alert = s.topBudgetAlert
    o["topAlertOver"] = alert.over?.category.rawValue ?? NSNull()
    o["topAlertWarning"] = alert.warning?.category.rawValue ?? NSNull()
    o["upcomingPayments"] = s.upcomingPayments.map { u -> [String: Any] in
        ["title": u.title, "institution": u.institution, "amount": d(u.amount), "date": iso(u.date), "daysLeft": u.daysLeft,
         "isSoon": u.isSoon]
    }
    o["goals"] = s.goals.map { g -> [String: Any] in
        ["name": g.name, "progress": f(g.progress), "isCompleted": g.isCompleted, "monthlyNeeded": dopt(g.monthlyNeeded)]
    }
    o["activeGoals"] = s.activeGoals.count
    o["totalSaved"] = d(s.totalSaved)
    o["savedThisMonth"] = d(s.savedThisMonth)
    o["debtOriginalTotal"] = d(s.debtOriginalTotal)
    o["debtPaidRatio"] = f(s.debtPaidRatio)
    o["debtPlanInputs"] = s.debtPlanInputs.map { i -> [String: Any] in
        ["name": i.name, "balance": d(i.balance), "monthlyRatePercent": d(i.monthlyRatePercent), "minimumPayment": d(i.minimumPayment)]
    }
    if !s.debtPlanInputs.isEmpty {
        o["debtPlanAvalanche"] = planJSON(s.debtPlan(strategy: .avalanche), names: names)
        o["debtPlanSnowball"] = planJSON(s.debtPlan(strategy: .snowball), names: names)
        o["debtPlanAvalanchePlus1000"] = planJSON(s.debtPlan(strategy: .avalanche, monthlyBudget: s.debtMonthlyBudget + 1000), names: names)
        o["debtPlanSnowball3000"] = planJSON(s.debtPlan(strategy: .snowball, monthlyBudget: 3000), names: names)
    }
    o["recurringMonthlyTotal"] = d(s.recurringMonthlyTotal)
    o["lastMonthByCategory"] = Dictionary(uniqueKeysWithValues: s.lastMonthByCategory.map { ($0.key.rawValue, d($0.value)) })
    o["lastMonthCumulative"] = s.lastMonthCumulative.map(d)
    o["history"] = s.history.map { h -> [String: Any] in
        ["month": iso(h.month), "income": d(h.income), "expense": d(h.expense), "netWorth": d(h.netWorth)]
    }
    o["todaysTransactions"] = s.todaysTransactions.map(\.title)
    o["todaysTotal"] = d(s.todaysTransactions.reduce(Decimal(0)) { $0 + $1.signedAmount })
    o["unreadNotificationCount"] = s.unreadNotificationCount
    o["accounts"] = s.accounts.map { a -> [String: Any] in ["name": a.name, "balance": d(a.balance)] }
    o["marketSpent"] = d(s.spent(.market))
    return o
}

let demo = AppStore(mode: .demo)
out["demo"] = storeJSON(demo)

// MARK: - B. Gerçek mod: aynı veri + sentetik geçmiş

func liveState() -> FinanceState {
    var state = FinanceState()
    state.profile.userName = "Ayşe"
    state.profile.debtStrategy = .snowball
    state.profile.debtMonthlyBudget = 6000
    state.accounts = MockData.accounts
    var txs = MockData.transactions
    // Önceki aylara kaydırılmış kopyalar (Haziran, Temmuz, Ağustos) ve bir döviz hareketi.
    let cal = AppClock.calendar
    for (back, scale) in [(1, "0.9"), (2, "1.1"), (3, "0.75")] {
        for (i, tx) in MockData.transactions.enumerated() where i % (back + 1) == 0 {
            var c = tx
            c = Transaction(id: UUID(), title: tx.title, amount: (tx.amount * dec(scale)).rounded(2), kind: tx.kind,
                            category: tx.category, accountID: tx.accountID, toAccountID: tx.toAccountID,
                            date: cal.date(byAdding: .month, value: -back, to: tx.date)!, note: tx.note, source: tx.source)
            txs.append(c)
        }
    }
    // Ağustos 31'ine düşen bir harcama (ay sonu kırpma) ve Temmuz'da bir transfer.
    txs.append(Transaction(id: UUID(), title: "Ay sonu", amount: dec("123.45"), kind: .expense, category: .food,
                           accountID: MockData.ID.cuzdan, date: AppClock.date(2026, 8, 31, 23, 59)))
    txs.append(Transaction(id: UUID(), title: "Gelecek", amount: dec("50.00"), kind: .income, category: .income,
                           accountID: MockData.ID.maas, date: AppClock.date(2026, 10, 3, 9, 0)))
    state.transactions = txs
    state.budgets = MockData.budgets
    state.goals = MockData.goals.reversed()
    state.recurring = MockData.recurring
    state.notifications = MockData.notifications
    state.profile.netWorthSnapshots = [NetWorthSnapshot(month: "2026-07", value: dec("19999.99")),
                                       NetWorthSnapshot(month: "2026-07", value: dec("20100.10"))]
    return state
}

let liveInput = liveState()
let live = AppStore(mode: .live)
live.apply(liveInput)
out["liveInput"] = try JSONSerialization.jsonObject(with: JSONEncoder().encode(liveInput))
out["live"] = storeJSON(live)
// financeState yan etkisi: bu ayın net değeri kaydı.
let snapshotAfter = live.financeState.profile.netWorthSnapshots.map { ["month": $0.month, "value": d($0.value)] }
out["liveSnapshotsAfterSync"] = snapshotAfter

// MARK: - C. Bakiye etkisi (örnek mağazada)

func balances(_ s: AppStore) -> [String: String] {
    Dictionary(uniqueKeysWithValues: s.accounts.map { ($0.name, d($0.balance)) })
}

var mutations: [[String: Any]] = []
do {
    let s = AppStore(mode: .demo)
    let tx = Transaction(id: UUID(), title: "Test gider", amount: dec("100.10"), kind: .expense, category: .food,
                         accountID: MockData.ID.garanti, date: AppClock.date(2026, 9, 26, 15, 0))
    s.add(tx)
    mutations.append(["op": "add expense card", "balances": balances(s)])
    var edited = tx
    edited.amount = dec("250.00")
    edited.accountID = MockData.ID.maas
    s.update(edited)
    mutations.append(["op": "update to bank 250", "balances": balances(s)])
    _ = s.delete(edited.id)
    mutations.append(["op": "delete", "balances": balances(s)])
    s.restore(edited)
    mutations.append(["op": "restore", "balances": balances(s)])
    let income = Transaction(id: UUID(), title: "İade", amount: dec("75.25"), kind: .income, category: .income,
                             accountID: MockData.ID.yapiKredi, date: AppClock.date(2026, 9, 26, 16, 0))
    s.add(income)
    mutations.append(["op": "income on card", "balances": balances(s)])
    let transfer = Transaction(id: UUID(), title: "Kredi ödemesi", amount: dec("2130.00"), kind: .transfer, category: .other,
                               accountID: MockData.ID.birikim, toAccountID: MockData.ID.akbank, date: AppClock.date(2026, 9, 26, 17, 0))
    s.add(transfer)
    mutations.append(["op": "transfer asset to loan", "balances": balances(s)])
    let t2 = Transaction(id: UUID(), title: "Karttan nakit", amount: dec("300.00"), kind: .transfer, category: .other,
                         accountID: MockData.ID.garanti, toAccountID: MockData.ID.cuzdan, date: AppClock.date(2026, 9, 26, 18, 0))
    s.add(t2)
    mutations.append(["op": "transfer card to cash", "balances": balances(s)])
    s.split(MockData.ID.mahalleMarketToday, parts: [(.market, dec("400.00")), (.home, dec("142.50")), (.food, dec("100.00"))])
    mutations.append(["op": "split market", "balances": balances(s),
                      "transactions": s.transactions.filter { $0.title == "Mahalle Market" && $0.date == AppClock.date(2026, 9, 26, 14, 32) }
                        .map { ["category": $0.category.rawValue, "amount": d($0.amount), "source": $0.source.rawValue,
                                "note": $0.note ?? NSNull(), "receiptMatched": $0.receiptMatched] as [String: Any] }])
    let closed = s.recordPayment(debtID: MockData.ID.ablam, amount: dec("2800.00"), from: MockData.ID.maas,
                                 date: AppClock.date(2026, 9, 26, 19, 0))
    mutations.append(["op": "record payment ablam full", "balances": balances(s), "closed": closed])
    let notClosed = s.recordPayment(debtID: MockData.ID.akbank, amount: dec("1000.00"), from: MockData.ID.maas,
                                    date: AppClock.date(2026, 9, 26, 19, 30))
    mutations.append(["op": "record payment akbank 1000", "balances": balances(s), "closed": notClosed])
    var goalOps: [[String: Any]] = []
    let g1 = s.addMoney(to: MockData.ID.yazTatili, amount: dec("11999.99"))
    goalOps.append(["goal": "Yaz tatili", "amount": "11999.99", "completed": g1, "saved": d(s.goal(MockData.ID.yazTatili)!.saved),
                    "savedThisMonth": d(s.goal(MockData.ID.yazTatili)!.savedThisMonth), "hasCompletedAt": s.goal(MockData.ID.yazTatili)!.completedAt != nil])
    let g2 = s.addMoney(to: MockData.ID.yazTatili, amount: dec("0.01"))
    goalOps.append(["goal": "Yaz tatili", "amount": "0.01", "completed": g2, "saved": d(s.goal(MockData.ID.yazTatili)!.saved),
                    "savedThisMonth": d(s.goal(MockData.ID.yazTatili)!.savedThisMonth), "hasCompletedAt": s.goal(MockData.ID.yazTatili)!.completedAt != nil])
    let g3 = s.addMoney(to: MockData.ID.yazTatili, amount: dec("5"))
    goalOps.append(["goal": "Yaz tatili", "amount": "5", "completed": g3, "saved": d(s.goal(MockData.ID.yazTatili)!.saved),
                    "savedThisMonth": d(s.goal(MockData.ID.yazTatili)!.savedThisMonth), "hasCompletedAt": s.goal(MockData.ID.yazTatili)!.completedAt != nil])
    out["goalOps"] = goalOps
}
out["mutations"] = mutations

// MARK: - D. Bütçe dağılımı

func applyBudget(_ store: AppStore, _ total: Int) {
    let target = Decimal(total)
    if store.budgets.isEmpty {
        store.createDefaultBudgets(total: target)
        return
    }
    let current = store.budgetLimitTotal
    guard target > 0, current > 0, target != current else { return }
    let fixedTotal = store.budgets.filter(\.isFixed).reduce(Decimal(0)) { $0 + $1.limit }
    let scaleAll = target <= fixedTotal || fixedTotal >= current
    let scaled = store.budgets.filter { scaleAll || !$0.isFixed }
    let base = scaleAll ? current : current - fixedTotal
    let goal = scaleAll ? target : target - fixedTotal
    guard base > 0 else { return }
    var limits = scaled.map { (category: $0.category, limit: ($0.limit * goal / base / 10).rounded(0) * 10) }
    let remainder = goal - limits.reduce(Decimal(0)) { $0 + $1.limit }
    if let i = limits.indices.max(by: { limits[$0].limit < limits[$1].limit }) {
        limits[i].limit += remainder
    }
    for item in limits {
        store.setBudget(item.category, limit: max(0, item.limit))
    }
}

var defaults: [[String: Any]] = []
for total in ["37500", "1000", "12345.67", "50", "25", "0", "-5", "99999", "30001", "7777.77"] {
    let s = AppStore(mode: .live)
    s.createDefaultBudgets(total: dec(total))
    defaults.append(["total": total, "budgets": s.budgets.map { ["category": $0.category.rawValue, "limit": d($0.limit)] }])
}
out["defaultBudgets"] = defaults

var rescales: [[String: Any]] = []
for total in [37500, 30000, 45000, 12500, 10000, 13000, 1, 100000, 37499] {
    let s = AppStore(mode: .demo)
    applyBudget(s, total)
    rescales.append(["total": total, "budgets": s.budgets.map { ["category": $0.category.rawValue, "limit": d($0.limit)] }])
}
// Sabit gider yok, eşit limitler (kalan ilk en büyüğe).
for total in [1000, 999, 1234] {
    let s = AppStore(mode: .live)
    s.budgets = [Budget(id: UUID(), category: .food, limit: 300), Budget(id: UUID(), category: .market, limit: 300),
                 Budget(id: UUID(), category: .bills, limit: 100)]
    applyBudget(s, total)
    rescales.append(["total": total, "input": "food300,market300,bills100",
                     "budgets": s.budgets.map { ["category": $0.category.rawValue, "limit": d($0.limit)] }])
}
out["rescaleBudgets"] = rescales

// MARK: - E. Küçük kurallar

out["minimumPayment"] = [["8742.30", "20"], ["3180", "20"], ["-50", "20"], ["1234.567", "3.5"], ["0.05", "10"], ["100", "0"],
                         ["999.99", "25"], ["1748.455", "100"]].map { p -> [String: Any] in
    ["balance": p[0], "percent": p[1], "expected": d(AppStore.minimumPayment(balance: dec(p[0]), percent: dec(p[1])))]
}
do {
    let s = AppStore(mode: .live)
    s.recurring = [
        RecurringPayment(id: UUID(), title: "Haftalık", amount: dec("125.35"), category: .market, accountID: nil, frequency: .weekly, nextDate: AppClock.today),
        RecurringPayment(id: UUID(), title: "Yıllık", amount: dec("1000.00"), category: .bills, accountID: nil, frequency: .yearly, nextDate: AppClock.today),
        RecurringPayment(id: UUID(), title: "Yıllık 2", amount: dec("99.99"), category: .bills, accountID: nil, frequency: .yearly, nextDate: AppClock.today),
        RecurringPayment(id: UUID(), title: "Yıllık 3", amount: dec("1.50"), category: .bills, accountID: nil, frequency: .yearly, nextDate: AppClock.today),
        RecurringPayment(id: UUID(), title: "Aylık", amount: dec("59.99"), category: .entertainment, accountID: nil, frequency: .monthly, nextDate: AppClock.today),
        RecurringPayment(id: UUID(), title: "Duraklatılmış", amount: dec("500"), category: .health, accountID: nil, frequency: .monthly, nextDate: AppClock.today, isPaused: true),
        RecurringPayment(id: UUID(), title: "Gelir", amount: dec("40000"), category: .income, accountID: nil, frequency: .monthly, nextDate: AppClock.today, isIncome: true),
    ]
    out["recurringTotal"] = d(s.recurringMonthlyTotal)
}

// Hedef: aylık gereken (çeşitli tarihler).
var goalCases: [[String: Any]] = []
let deadlines: [(Int, Int, Int, Int)] = [(2027, 6, 30, 12), (2026, 10, 26, 0), (2026, 10, 25, 23), (2026, 9, 30, 12), (2026, 8, 1, 12),
                                          (2027, 2, 28, 12), (2027, 9, 26, 0), (2026, 12, 31, 12), (2028, 1, 1, 0)]
for (y, m, dd, h) in deadlines {
    for (target, saved) in [("60000", "25400"), ("1000", "999.5"), ("20000", "8000"), ("100", "0"), ("7", "0")] {
        let g = Goal(id: UUID(), name: "G", symbol: "x", target: dec(target), saved: dec(saved), deadline: AppClock.date(y, m, dd, h, 0))
        goalCases.append(["deadline": iso(g.deadline!), "target": target, "saved": saved, "monthlyNeeded": dopt(g.monthlyNeeded),
                          "progress": f(g.progress), "isCompleted": g.isCompleted])
    }
}
out["goalCases"] = goalCases

// MARK: - F. Decimal(Double), yüzde, sayı

var doubles: [Double] = [82.5, 0.1, 2.4, 2.45, 2.55, 114.7, 1555.2513307019188, 0.825 * 100, 1.0 / 3.0 * 100, 6.842105263157895,
                         -3.5, 99.99999999999999, 12.5, 0.5, 1e-5, 123456789.123, 42500, 0.30000000000000004, 17.949922480620155]
for day in 1...31 { doubles.append(34_200 * pow(Double(day) / 31.0, 0.9)) }
var seed: UInt64 = 0x9E3779B97F4A7C15
func rnd() -> Double {
    seed = seed &* 6364136223846793005 &+ 1442695040888963407
    return Double(seed >> 11) / Double(1 << 53)
}
for _ in 0..<200 { doubles.append((rnd() * 2 - 0.5) * pow(10, Double(Int(rnd() * 12) - 4))) }
out["decimalFromDouble"] = doubles.map { v -> [String: Any] in
    ["value": f(v), "decimal": Decimal(v).description, "percent0": Fmt.percent(v), "percent1": Fmt.percent(v, fraction: 1)]
}
out["mockLastMonthCumulative"] = MockData.lastMonthCumulative.map(d)

var numbers: [[String: Any]] = []
for s in ["0.125", "0.135", "2.5", "3.5", "-2.5", "-1234.5", "1250.505", "1250.515", "-0.001", "0", "999.995", "1000000.5", "42500.50", "-42500.5"] {
    for frac in [0, 1, 2] {
        numbers.append(["value": s, "fraction": frac, "expected": Fmt.number(dec(s), fraction: frac)])
    }
    numbers.append(["value": s, "money": Fmt.money(dec(s)), "moneyNoDecimals": Fmt.money(dec(s), decimals: false),
                    "moneyAlways": Fmt.money(dec(s), sign: .always), "moneyNever": Fmt.money(dec(s), sign: .never)])
}
out["numbers"] = numbers

// MARK: - G. Takvim

var calendarCases: [[String: Any]] = []
let froms = [AppClock.date(2026, 1, 31, 0, 0), AppClock.date(2026, 9, 26, 0, 0), AppClock.date(2026, 3, 31, 0, 0),
             AppClock.date(2025, 12, 31, 0, 0), AppClock.date(2026, 2, 28, 0, 0), AppClock.date(2024, 2, 29, 0, 0),
             AppClock.date(2026, 8, 31, 0, 0), AppClock.date(2026, 5, 15, 0, 0)]
for from in froms {
    for delta in stride(from: -400, through: 400, by: 11) {
        for hour in [0, 23] {
            let to = AppClock.calendar.date(byAdding: .hour, value: delta * 24 + hour, to: from)!
            let months = AppClock.calendar.dateComponents([.month], from: from, to: to).month!
            calendarCases.append(["from": iso(from), "to": iso(to), "months": months, "days": AppClock.daysBetween(from, to)])
        }
    }
}
out["calendar"] = calendarCases
var addMonthCases: [[String: Any]] = []
for from in froms + [AppClock.date(2026, 1, 31, 14, 32), AppClock.date(2026, 10, 31, 9, 5)] {
    for n in -25...25 {
        addMonthCases.append(["from": iso(from), "n": n, "expected": iso(AppClock.addMonths(n, to: from))])
    }
}
out["addMonths"] = addMonthCases

// MARK: - H. Grafik ekseni

var axis: [[String: Any]] = []
var axisValues: [Double] = [0, 1, 0.4, 0.5, 0.6, 999.4, 999.5, 999.6, 1049.99, 1050, 1149.99, 1150, 99_949, 99_950, 999_949, 999_950,
                            999_960, 1_049_999, 1_050_000, 1e16, 1.5e16, 123456789012, 0.00001, -0.4, -999.5, -1250, 7_777.77, 34_200]
for _ in 0..<200 { axisValues.append((rnd() - 0.2) * pow(10, Double(Int(rnd() * 10)))) }
for v in axisValues {
    axis.append(["value": f(v), "money": ChartAxis.money(v), "usd": ChartAxis.money(v, currency: "USD"), "niceStep": f(ChartAxis.niceStep(v))])
}
out["axis"] = axis

// MARK: - I. Ekran hesapları (rapor, borç ayrıntısı, hesap, tekrarlayan), bölme vektörleri

out["demoReports"] = reports(AppStore(mode: .demo))
out["liveReports"] = reports(live)
out["demoDebts"] = debtDetails(AppStore(mode: .demo))
out["liveDebts"] = debtDetails(live)
out["demoAccounts"] = accountDetails(AppStore(mode: .demo))
out["demoRecurring"] = recurringDetails(AppStore(mode: .demo))
do {
    let s = AppStore(mode: .demo)
    out["demoNextGoal"] = s.activeGoals.max { $0.progress < $1.progress }?.name ?? NSNull()
}
out["division"] = divisionVectors()

// MARK: - Yaz

let data = try JSONSerialization.data(withJSONObject: out, options: [.sortedKeys])
FileManager.default.createFile(atPath: CommandLine.arguments[1], contents: data)
print("yazıldı:", CommandLine.arguments[1])
