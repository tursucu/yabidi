import Foundation

// ReportView.HomeReportSnapshot ve ekranlardaki satır içi hesapların kopyası (renk ve metin atıldı,
// değerler ondalık tutuldu, anahtar olarak gün/ay eklendi). Mantık iOS'takiyle birebir.

func dayKey(_ d: Date) -> String { String(WireFormat.dateString(AppClock.calendar.startOfDay(for: d)).prefix(10)) }
func monthKeyOf(_ d: Date) -> String { AppStore.monthKey(d) }

struct RBar { let key: String; let income: Decimal; let expense: Decimal; let isCurrent: Bool }
struct RSlice { let id: String; let amount: Decimal }
struct RPoint { let x: Int; let key: String; let value: Decimal }
struct RSeries { let id: String; let points: [RPoint] }
struct RMerchant { let title: String; let category: Category; let count: Int; let total: Decimal; let latestID: UUID }

enum RPeriod { case week, month, year }

struct RSnapshot {
    var income: Decimal = 0
    var expense: Decimal = 0
    var bars: [RBar] = []
    var slices: [RSlice] = []
    var categoryTotal: Decimal = 0
    var series: [RSeries] = []
    var xUpper = 2
    var merchants: [RMerchant] = []
    var net: Decimal { income - expense }
    var savingsRate: Double? { income > 0 ? (net / income).doubleValue : nil }

    init(store: AppStore, period: RPeriod) {
        switch period {
        case .week: buildWeek(store)
        case .month: buildMonth(store)
        case .year: buildYear(store)
        }
    }

    private mutating func buildWeek(_ store: AppStore) {
        let calendar = AppClock.calendar
        let today = AppClock.today
        let start = calendar.date(byAdding: .day, value: -6, to: today) ?? today
        let end = calendar.date(byAdding: .day, value: 1, to: today) ?? today
        let previousStart = calendar.date(byAdding: .day, value: -7, to: start) ?? start
        let inRange = store.transactions.filter { $0.date >= start && $0.date < end }
        let days = (0..<7).map { calendar.date(byAdding: .day, value: $0, to: start) ?? start }
        income = Self.total(inRange, .income)
        expense = Self.total(inRange, .expense)
        bars = days.enumerated().map { index, day in
            let items = inRange.filter { calendar.isDate($0.date, inSameDayAs: day) }
            return RBar(key: dayKey(day), income: Self.total(items, .income), expense: Self.total(items, .expense),
                        isCurrent: index == days.count - 1)
        }
        let expenses = inRange.filter { $0.kind == .expense }
        setCategories(Self.byCategory(expenses))
        series = [
            RSeries(id: "alt", points: Self.cumulative(store.transactions, from: previousStart, days: 7)),
            RSeries(id: "main", points: Self.cumulative(store.transactions, from: start, days: 7)),
        ]
        xUpper = 7
        merchants = Self.merchants(expenses)
    }

    private mutating func buildMonth(_ store: AppStore) {
        let calendar = AppClock.calendar
        let month = store.currentMonth
        let previous = AppClock.addMonths(-1, to: month)
        income = store.monthIncome
        expense = store.monthExpense
        let history = Array(store.history.filter { $0.month < month }.suffix(5))
        bars = history.map { RBar(key: monthKeyOf($0.month), income: $0.income, expense: $0.expense, isCurrent: false) }
        bars.append(RBar(key: monthKeyOf(month), income: income, expense: expense, isCurrent: true))
        let expenses = store.transactions(in: month).filter { $0.kind == .expense }
        setCategories(Self.byCategory(expenses))
        let elapsedDays = calendar.component(.day, from: AppClock.today)
        let lastMonthValues = store.lastMonthCumulative
        let lastMonth = lastMonthValues.contains { $0 > 0 }
            ? lastMonthValues.enumerated().map { RPoint(x: $0.offset + 1, key: dayKey(calendar.date(byAdding: .day, value: $0.offset, to: previous)!), value: $0.element) }
            : []
        series = (lastMonth.isEmpty ? [] : [RSeries(id: "alt", points: lastMonth)])
            + [RSeries(id: "main", points: Self.cumulative(store.transactions, from: month, days: elapsedDays))]
        let daysInMonth = calendar.range(of: .day, in: .month, for: month)?.count ?? 30
        xUpper = max(daysInMonth, lastMonth.count)
        merchants = Self.merchants(expenses)
    }

    private mutating func buildYear(_ store: AppStore) {
        let calendar = AppClock.calendar
        let month = store.currentMonth
        let year = calendar.component(.year, from: month)
        let history = store.history.filter { calendar.component(.year, from: $0.month) == year && $0.month < month }
        income = history.reduce(Decimal(0)) { $0 + $1.income } + store.monthIncome
        expense = history.reduce(Decimal(0)) { $0 + $1.expense } + store.monthExpense
        bars = history.map { RBar(key: monthKeyOf($0.month), income: $0.income, expense: $0.expense, isCurrent: false) }
        bars.append(RBar(key: monthKeyOf(month), income: store.monthIncome, expense: store.monthExpense, isCurrent: true))
        let previous = AppClock.addMonths(-1, to: month)
        var amounts: [Category: Decimal]
        if store.mode == .live {
            let yearStart = AppClock.date(year, 1, 1)
            amounts = Self.byCategory(store.transactions.filter { $0.kind == .expense && $0.date >= yearStart && $0.date < AppClock.addMonths(1, to: month) })
        } else {
            amounts = Self.byCategory(store.transactions(in: month).filter { $0.kind == .expense })
            if calendar.component(.year, from: previous) == year {
                for (category, value) in store.lastMonthByCategory { amounts[category, default: 0] += value }
            }
        }
        setCategories(amounts)
        var points = history.enumerated().map { RPoint(x: $0.offset + 1, key: monthKeyOf($0.element.month), value: $0.element.netWorth) }
        points.append(RPoint(x: points.count + 1, key: monthKeyOf(month), value: store.netWorth))
        series = [RSeries(id: "main", points: points)]
        xUpper = max(2, points.count)
        let yearExpenses = store.transactions.filter { $0.kind == .expense && calendar.component(.year, from: $0.date) == year }
        merchants = Self.merchants(yearExpenses)
    }

    private mutating func setCategories(_ amounts: [Category: Decimal]) {
        let total = amounts.values.reduce(Decimal(0), +)
        let ranked = amounts
            .filter { $0.key != .other && $0.value > 0 }
            .sorted { $0.value == $1.value ? $0.key.rawValue < $1.key.rawValue : $0.value > $1.value }
        let top = ranked.prefix(4)
        var result = top.map { RSlice(id: $0.key.rawValue, amount: $0.value) }
        let rest = total - top.reduce(Decimal(0)) { $0 + $1.value }
        if rest > 0 { result.append(RSlice(id: "rest", amount: rest)) }
        slices = result
        categoryTotal = total
    }

    private static func total(_ items: [Transaction], _ kind: TransactionKind) -> Decimal {
        items.filter { $0.kind == kind }.reduce(Decimal(0)) { $0 + $1.amount }
    }

    private static func byCategory(_ expenses: [Transaction]) -> [Category: Decimal] {
        expenses.reduce(into: [Category: Decimal]()) { $0[$1.category, default: 0] += $1.amount }
    }

    private static func cumulative(_ all: [Transaction], from start: Date, days: Int) -> [RPoint] {
        let calendar = AppClock.calendar
        var running = Decimal(0)
        return (0..<max(days, 0)).map { offset in
            let day = calendar.date(byAdding: .day, value: offset, to: start) ?? start
            running += all.filter { $0.kind == .expense && calendar.isDate($0.date, inSameDayAs: day) }.reduce(Decimal(0)) { $0 + $1.amount }
            return RPoint(x: offset + 1, key: dayKey(day), value: running)
        }
    }

    private static func merchants(_ expenses: [Transaction]) -> [RMerchant] {
        let grouped = Dictionary(grouping: expenses, by: \.title)
        let merchants: [RMerchant] = grouped.compactMap { title, items in
            guard let latest = items.max(by: { $0.date < $1.date }) else { return nil }
            return RMerchant(title: title, category: latest.category, count: items.count,
                             total: items.reduce(Decimal(0)) { $0 + $1.amount }, latestID: latest.id)
        }
        return Array(merchants.sorted { $0.total == $1.total ? $0.title < $1.title : $0.total > $1.total }.prefix(3))
    }

    var json: [String: Any] {
        [
            "income": d(income), "expense": d(expense), "net": d(net),
            "savingsRate": savingsRate.map { f($0) } ?? NSNull(),
            "bars": bars.map { ["key": $0.key, "income": d($0.income), "expense": d($0.expense), "isCurrent": $0.isCurrent] },
            "categories": slices.map { s -> [String: Any] in
                ["category": s.id == "rest" ? "" : s.id, "amount": d(s.amount),
                 "share": f(categoryTotal > 0 ? (s.amount / categoryTotal).doubleValue : 0)]
            },
            "categoryTotal": d(categoryTotal),
            "series": series.map { s in ["id": s.id, "points": s.points.map { ["x": $0.x, "key": $0.key, "value": d($0.value)] }] },
            "xMax": xUpper,
            "merchants": merchants.map { ["title": $0.title, "category": $0.category.rawValue, "count": $0.count, "total": d($0.total),
                                          "latestTransactionID": $0.latestID.uuidString] },
        ]
    }
}

func reports(_ s: AppStore) -> [String: Any] {
    ["week": RSnapshot(store: s, period: .week).json, "month": RSnapshot(store: s, period: .month).json,
     "year": RSnapshot(store: s, period: .year).json]
}

// Borç ayrıntısı (DebtDetailView, PlanDebtInfo, PaidOffView, PaymentView) ve hesap (AccountDetailView) satır içi hesapları.
func debtDetails(_ store: AppStore) -> [[String: Any]] {
    let plan = store.debtPlan()
    return store.accounts.filter(\.isLiability).map { account -> [String: Any] in
        var o: [String: Any] = ["name": account.name]
        let owed = max(account.balance, 0)
        if account.kind == .creditCard, let limit = account.cardLimit, limit > 0 {
            o["cardUtilization"] = f(min(1, (owed / limit).doubleValue))
            o["cardAvailable"] = d(max(limit - owed, 0))
        }
        if let original = account.originalBalance, original > 0 {
            o["paidRatio"] = f(max(0, min(1, ((original - owed) / original).doubleValue)))
        }
        o["monthlyInterest"] = d((max(account.balance, 0) * (account.monthlyInterestPercent ?? 0) / 100).rounded(2))
        o["planned"] = plan.firstMonthPayments[account.id].map(d) ?? NSNull()
        o["payoffDate"] = plan.payoffDate(account.id).map(iso) ?? NSNull()
        if account.kind == .loan {
            let paid = account.installmentsPaid ?? 0
            let total = account.installmentsTotal ?? 0
            let left = max(total - paid, 0)
            let amount = account.nextPaymentAmount ?? account.minimumPayment ?? 0
            let start = account.nextPaymentDate ?? AppClock.today
            let count = min(6, left)
            o["installmentsLeft"] = left
            o["installments"] = (count == 0 || account.balance <= 0) ? [] : (0..<count).map { k -> [String: Any] in
                let date = AppClock.addMonths(k, to: start)
                return ["number": paid + 1 + k, "date": dayKey(date), "amount": d(amount), "daysLeft": AppClock.daysBetween(AppClock.today, date)]
            }
        }
        if account.kind == .creditCard, let day = account.statementDay {
            let current = store.currentMonth
            let cut = PlanTextCopy.statementDate(day: day, in: current)
            let isCut = cut < AppClock.today
            o["statement"] = ["cutDate": dayKey(cut), "isCut": isCut,
                              "amount": d(max(isCut ? (account.nextPaymentAmount ?? account.balance) : account.balance, 0))]
        }
        if let due = account.nextPaymentDate { o["dueDaysLeft"] = AppClock.daysBetween(AppClock.today, due) }
        let lastPayment = store.transactions.last { $0.toAccountID == account.id }?.amount
        o["lastPayment"] = lastPayment.map(d) ?? NSNull()
        if account.balance <= 0, let lastPayment { o["closedAmount"] = d(max(account.balance + lastPayment, 0)) }
        // PaymentView.options
        var options: [[String: Any]] = []
        if let planned = plan.firstMonthPayments[account.id], planned > 0, planned < account.balance, planned != account.minimumPayment {
            options.append(["id": "planned", "amount": d(planned)])
        }
        if let minimum = account.minimumPayment, minimum > 0, minimum < account.balance {
            options.append(["id": "minimum", "amount": d(minimum)])
        }
        options.append(["id": "full", "amount": d(account.balance)])
        o["paymentOptions"] = options
        return o
    }
}

enum PlanTextCopy {
    static func statementDate(day: Int, in month: Date) -> Date {
        let cal = AppClock.calendar
        let start = AppClock.startOfMonth(month)
        let days = cal.range(of: .day, in: .month, for: start)?.count ?? 28
        var comps = cal.dateComponents([.year, .month], from: start)
        comps.day = min(max(day, 1), days)
        comps.hour = 12
        return cal.date(from: comps) ?? start
    }
}

func accountDetails(_ store: AppStore) -> [[String: Any]] {
    store.accounts.map { account -> [String: Any] in
        var o: [String: Any] = ["name": account.name]
        let flow = store.transactions(in: store.currentMonth).reduce((Decimal(0), Decimal(0))) { acc, tx in
            var (i, out) = acc
            switch tx.kind {
            case .income: if tx.accountID == account.id { i += tx.amount }
            case .expense: if tx.accountID == account.id { out += tx.amount }
            case .transfer:
                if tx.toAccountID == account.id { i += tx.amount }
                if tx.accountID == account.id { out += tx.amount }
            }
            return (i, out)
        }
        o["monthIn"] = d(flow.0)
        o["monthOut"] = d(flow.1)
        if let pct = account.monthChangePercent, pct > -100 {
            let start = (account.balance / Decimal(1 + pct / 100)).rounded(2)
            o["monthStartValue"] = d(start)
            o["monthChange"] = d(account.balance - start)
            let value = account.balance + dec("1234.56")
            if start > 0 { o["percentAfterUpdate"] = f(((value / start) - 1).doubleValue * 100) }
        }
        return o
    }
}

func recurringDetails(_ store: AppStore) -> [[String: Any]] {
    store.recurring.map { r -> [String: Any] in
        let paid = store.transactions(in: store.currentMonth).filter { matchesCopy(r, $0) }.max { $0.date < $1.date }
        return ["title": r.title, "paidTitle": paid?.title ?? NSNull(), "paidAmount": paid.map { d($0.amount) } ?? NSNull(),
                "daysLeft": AppClock.daysBetween(AppClock.today, r.nextDate)]
    }
}

func matchesCopy(_ r: RecurringPayment, _ tx: Transaction) -> Bool {
    func key(_ s: String) -> String { s.lowercased(with: Locale(identifier: "tr_TR")).trimmingCharacters(in: .whitespacesAndNewlines) }
    guard tx.kind != .transfer, (tx.kind == .income) == r.isIncome else { return false }
    if !r.isIncome && tx.category != r.category { return false }
    let a = key(r.title), b = key(tx.title)
    guard a.count >= 3, b.count >= 3 else { return a == b && !a.isEmpty }
    return b.hasPrefix(a) || a.hasPrefix(b)
}

// Bölme ve Double çevrimi: rastgele tutar çiftleri.
func divisionVectors() -> [[String: Any]] {
    var s: UInt64 = 0x1234_5678_9ABC_DEF1
    func next() -> UInt64 { s = s &* 6364136223846793005 &+ 1442695040888963407; return s >> 17 }
    var out: [[String: Any]] = []
    for i in 0..<400 {
        let scaleA = Int(next() % 9), scaleB = Int(next() % 9)
        let a = Decimal(Int(next() % 1_000_000_000)) / Decimal(sign: .plus, exponent: 0, significand: pow(Decimal(10), scaleA % 4))
            * pow(Decimal(10), scaleA / 4)
        var b = Decimal(Int(next() % 100_000_000) + 1) / Decimal(sign: .plus, exponent: 0, significand: pow(Decimal(10), scaleB % 4))
            * pow(Decimal(10), scaleB / 4)
        if i % 7 == 0 { b = Decimal(Int(next() % 13) + 1) }
        let aText = d(i % 5 == 0 ? -a : a), bText = d(b)
        // Sunucudan gelen değer gibi metinden çözülür (WireFormat.decimal).
        let aa = WireFormat.decimal(from: aText)!, bb = WireFormat.decimal(from: bText)!
        let q = aa / bb
        out.append(["a": aText, "b": bText, "q": q.description,
                    "dbl": String(NSDecimalNumber(decimal: q).doubleValue.bitPattern, radix: 16),
                    "round2": d(q.rounded(2)), "round0": d(q.rounded(0))])
    }
    return out
}
