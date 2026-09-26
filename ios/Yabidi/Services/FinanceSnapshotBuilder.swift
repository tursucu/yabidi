import Foundation

/// `AppStore`'dan `FinanceSnapshot` üretir. Rakamlar AppStore ve DebtPlanner'dan gelir; burada yalnızca seçim, sıralama
/// ve biçim var. Sunucu sınırları da burada karşılanır (liste boyları, dört haneli son dört, boş olmayan ad):
/// sınırı aşan anlık görüntü isteği bütünüyle `invalid_snapshot` ile reddettirir.
enum FinanceSnapshotBuilder {
    /// Son 30 günde en çok harcanan yer sayısı (sunucu sınırı 10).
    static let topMerchantLimit = 8

    static func build(from store: AppStore, currency: String = "TRY") -> FinanceSnapshot {
        let calendar = AppClock.calendar
        let today = AppClock.today
        let f = Format(currency: currency, calendar: calendar)
        // AppStore ile aynı kural: gider = `.expense` hareket, tutar `amount`.
        let expenses = store.transactions.filter { $0.kind == .expense && $0.category != .income }
        let weekStart = calendar.dateInterval(of: .weekOfYear, for: today)?.start ?? today
        func day(_ offset: Int, from date: Date) -> Date { calendar.date(byAdding: .day, value: offset, to: date) ?? date }

        return FinanceSnapshot(
            today: f.day(today),
            month: APIDate.month(store.currentMonth, calendar: calendar),
            currency: currency,
            totals: totals(store, f),
            budgets: budgets(store, f),
            goals: goals(store, f),
            debts: debts(store, f),
            debtPlan: debtPlan(store, f),
            upcomingPayments: upcomingPayments(store, f),
            recurring: nonEmpty(recurring(store, f)),
            accounts: nonEmpty(accounts(store, f)),
            last30Days: window(expenses, from: day(-29, from: today), to: today, merchants: true, f),
            weeks: FinanceSnapshot.Weeks(
                current: window(expenses, from: weekStart, to: day(6, from: weekStart), merchants: false, f),
                previous: window(expenses, from: day(-7, from: weekStart), to: day(-1, from: weekStart), merchants: false, f)))
    }

    // MARK: - Bölümler

    private static func totals(_ store: AppStore, _ f: Format) -> FinanceSnapshot.Totals {
        let lastMonth = lastMonthTotals(store)
        let hasBudgets = !store.budgets.isEmpty
        return FinanceSnapshot.Totals(
            netWorth: f.money(store.netWorth),
            assets: f.money(store.assetsTotal),
            liabilities: f.money(store.liabilitiesTotal),
            monthIncome: f.money(store.monthIncome),
            monthExpense: f.money(store.monthExpense),
            monthNet: f.money(store.monthNet),
            lastMonthIncome: lastMonth.map { f.money($0.income) },
            lastMonthExpense: lastMonth.map { f.money($0.expense) },
            budgetLimit: hasBudgets ? f.money(store.budgetLimitTotal) : nil,
            budgetSpent: hasBudgets ? f.money(store.budgetSpentTotal) : nil,
            budgetRemaining: hasBudgets ? f.money(store.budgetRemaining) : nil,
            daysLeftInMonth: min(31, max(0, store.daysLeftInMonth)))
    }

    /// Geçen ay: önce geçmiş özeti (rapor ekranının kaynağı), yoksa o ayın hareketleri.
    private static func lastMonthTotals(_ store: AppStore) -> (income: Decimal, expense: Decimal)? {
        let lastMonth = AppClock.addMonths(-1, to: store.currentMonth)
        if let summary = store.history.first(where: { AppClock.calendar.isDate($0.month, equalTo: lastMonth, toGranularity: .month) }) {
            return (summary.income, summary.expense)
        }
        guard !store.transactions(in: lastMonth).isEmpty else { return nil }
        return (store.income(in: lastMonth), store.expense(in: lastMonth))
    }

    private static func budgets(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.BudgetLine] {
        store.budgetStatuses.filter { $0.category != .income }.prefix(20).map { status in
            FinanceSnapshot.BudgetLine(
                categoryKey: status.category.rawValue,
                limit: f.money(status.limit),
                spent: f.money(status.spent),
                remaining: f.money(status.remaining),
                usedPercent: percent(status.spent, of: status.limit, cap: 10_000),
                state: stateKey(status.state),
                isFixed: status.isFixed ? true : nil)
        }
    }

    private static func goals(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.GoalLine] {
        store.goals.prefix(20).map { goal in
            FinanceSnapshot.GoalLine(
                name: clean(goal.name, fallback: String(localized: "Hedef")),
                target: f.money(goal.target),
                saved: f.money(goal.saved),
                savedThisMonth: goal.savedThisMonth != 0 ? f.money(goal.savedThisMonth) : nil,
                progressPercent: goal.target > 0 ? percent(goal.saved, of: goal.target, cap: 100) : (goal.isCompleted ? 100 : 0),
                deadline: goal.deadline.map(f.day),
                monthlyNeeded: goal.monthlyNeeded.map(f.money),
                isCompleted: goal.isCompleted ? true : nil)
        }
    }

    private static func debts(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.DebtLine] {
        store.debtAccounts.prefix(20).map { account in
            FinanceSnapshot.DebtLine(
                name: clean(account.name, fallback: account.kind.title),
                kind: account.kind.rawValue,
                balance: f.money(account.balance),
                monthlyRatePercent: f.percent(account.monthlyInterestPercent),
                minimumPayment: account.minimumPayment.map(f.money),
                minimumPaymentPercent: f.percent(account.minimumPaymentPercent),
                nextPaymentDate: account.nextPaymentDate.map(f.day),
                nextPaymentAmount: account.nextPaymentAmount.map(f.money),
                cardLimit: account.cardLimit.map(f.money),
                lastFour: lastFour(account.lastFour),
                installmentsPaid: account.installmentsPaid,
                installmentsTotal: account.installmentsTotal)
        }
    }

    /// Mevcut plan (`store.debtPlan()`: kayıtlı strateji ve aylık bütçe). Kapanacak borç yoksa yok.
    private static func debtPlan(_ store: AppStore, _ f: Format) -> FinanceSnapshot.DebtPlan? {
        guard !store.debtPlanInputs.isEmpty else { return nil }
        let plan = store.debtPlan()
        return FinanceSnapshot.DebtPlan(
            monthlyBudget: f.money(plan.monthlyBudget),
            strategy: plan.strategy.rawValue,
            months: min(600, max(0, plan.months)),
            debtFreeDate: f.day(plan.debtFreeDate()),
            totalInterest: f.money(plan.totalInterest),
            isFeasible: plan.isFeasible)
    }

    private static func upcomingPayments(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.PaymentLine] {
        store.upcomingPayments.prefix(20).map { payment in
            let kind: String = switch store.account(payment.accountID)?.kind {
            case .creditCard: "creditCard"
            case .loan: "loan"
            default: "other"
            }
            return FinanceSnapshot.PaymentLine(title: clean(payment.title, fallback: String(localized: "Ödeme")),
                                               amount: f.money(payment.amount), date: f.day(payment.date), kind: kind)
        }
    }

    /// Sonraki tarihe göre (eşitlikte kayıt sırası).
    private static func recurring(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.Recurring] {
        store.recurring.enumerated()
            .sorted { ($0.element.nextDate, $0.offset) < ($1.element.nextDate, $1.offset) }
            .prefix(40)
            .map { _, item in
                FinanceSnapshot.Recurring(
                    title: clean(item.title, fallback: item.category.title),
                    amount: f.money(item.amount),
                    frequency: item.frequency.rawValue,
                    nextDate: f.day(item.nextDate),
                    categoryKey: item.category.rawValue,
                    isSubscription: item.isSubscription ? true : nil,
                    isIncome: item.isIncome ? true : nil,
                    isPaused: item.isPaused ? true : nil)
            }
    }

    /// Arşivlenmemiş hesaplar. Numaranın yalnızca son dört hanesi gider; nakit ve kişi hesaplarında kurum yoktur.
    private static func accounts(_ store: AppStore, _ f: Format) -> [FinanceSnapshot.AccountLine] {
        store.activeAccounts.prefix(30).map { account in
            let institution = account.kind == .cash || account.kind == .person ? "" : clean(account.institution, fallback: "")
            return FinanceSnapshot.AccountLine(
                name: clean(account.name, fallback: account.kind.title),
                kind: account.kind.rawValue,
                balance: f.money(account.balance),
                institution: institution.isEmpty ? nil : institution,
                lastFour: lastFour(account.lastFour),
                monthChangePercent: f.percent(account.monthChangePercent))
        }
    }

    /// `from` ve `to` günleri dahil harcama dağılımı; kategoriler büyükten küçüğe.
    private static func window(_ expenses: [Transaction], from start: Date, to end: Date, merchants: Bool,
                               _ f: Format) -> FinanceSnapshot.SpendWindow {
        let calendar = f.calendar
        let lower = calendar.startOfDay(for: start)
        let upper = calendar.date(byAdding: .day, value: 1, to: calendar.startOfDay(for: end)) ?? end
        let items = expenses.filter { $0.date >= lower && $0.date < upper }
        var byCategory: [Category: Decimal] = [:]
        for item in items { byCategory[item.category, default: 0] += item.amount }
        let order = Category.allCases
        let categories = byCategory.filter { $0.value != 0 }.sorted { a, b in
            if a.value != b.value { return a.value > b.value }
            return (order.firstIndex(of: a.key) ?? 0) < (order.firstIndex(of: b.key) ?? 0)
        }
        return FinanceSnapshot.SpendWindow(
            from: f.day(lower),
            to: f.day(end),
            total: f.money(items.reduce(0) { $0 + $1.amount }),
            spendByCategory: categories.prefix(11).map { FinanceSnapshot.CategoryAmount(categoryKey: $0.key.rawValue, amount: f.money($0.value)) },
            topMerchants: merchants ? topMerchants(items, f) : nil)
    }

    /// Başlığa göre (büyük/küçük harf duyarsız) toplanır; ad en yeni hareketteki yazımdır.
    private static func topMerchants(_ items: [Transaction], _ f: Format) -> [FinanceSnapshot.Merchant] {
        struct Group {
            var name: String
            var amount: Decimal = 0
            var count = 0
        }
        let locale = Locale(identifier: "tr_TR")
        var groups: [String: Group] = [:]
        for item in items.sorted(by: { $0.date > $1.date }) {
            let name = clean(item.title, fallback: "")
            guard !name.isEmpty else { continue }
            let key = name.lowercased(with: locale)
            groups[key, default: Group(name: name)].amount += item.amount
            groups[key, default: Group(name: name)].count += 1
        }
        return groups.values
            .sorted { a, b in
                if a.amount != b.amount { return a.amount > b.amount }
                if a.count != b.count { return a.count > b.count }
                return a.name < b.name
            }
            .prefix(topMerchantLimit)
            .map { FinanceSnapshot.Merchant(name: $0.name, amount: f.money($0.amount), count: $0.count) }
    }

    // MARK: - Yardımcılar

    /// Tam sayı yüzde, yarım yukarı (72,5 → 73), 0…cap.
    private static func percent(_ part: Decimal, of whole: Decimal, cap: Int) -> Int {
        guard whole > 0 else { return 0 }
        let value = APIDecimal.rounded(part * 100 / whole, scale: 0)
        return NSDecimalNumber(decimal: min(Decimal(cap), max(0, value))).intValue
    }

    private static func stateKey(_ state: BudgetState) -> String {
        switch state {
        case .normal: "normal"
        case .warning: "warning"
        case .over: "over"
        case .done: "done"
        }
    }

    private static func lastFour(_ value: String?) -> String? {
        guard let value, value.utf8.count == 4, value.utf8.allSatisfy({ $0 >= 0x30 && $0 <= 0x39 }) else { return nil }
        return value
    }

    /// Sunucunun ad temizliğiyle aynı: kontrol karakterleri ve açılı parantezler atılır, boşluklar tekleşir, 60 karakter.
    /// Sonuç boşsa `fallback` (boş ad anlık görüntüyü reddettirir).
    static func clean(_ text: String, fallback: String) -> String {
        let scalars = text.unicodeScalars.filter { $0.properties.generalCategory != .control && $0 != "<" && $0 != ">" }
        let collapsed = String(String.UnicodeScalarView(scalars)).split(whereSeparator: \.isWhitespace).joined(separator: " ")
        let clipped = String(collapsed.prefix(60))
        return clipped.isEmpty ? fallback : clipped
    }

    private static func nonEmpty<T>(_ list: [T]) -> [T]? { list.isEmpty ? nil : list }

    /// Tutar, gün ve yüzde biçimi.
    private struct Format {
        let fractionDigits: Int
        let calendar: Calendar

        init(currency: String, calendar: Calendar) {
            self.fractionDigits = APIDecimal.fractionDigits(for: currency)
            self.calendar = calendar
        }

        func money(_ value: Decimal) -> String { APIDecimal.amount(value, fractionDigits: fractionDigits) }

        func day(_ date: Date) -> String { APIDate.day(date, calendar: calendar) }

        /// Sunucu yüzde biçimi: en çok 6 tam ve 4 ondalık basamak ("4.25", "20").
        func percent(_ value: Decimal?) -> String? {
            guard let value, !value.isNaN, value.magnitude < 1_000_000 else { return nil }
            return APIDecimal.plain(value)
        }

        /// Double yüzde (yatırım değişimi) kısa metninden okunur: 2.4 → "2.4".
        func percent(_ value: Double?) -> String? {
            guard let value, value.isFinite else { return nil }
            return percent(Decimal(string: String(value), locale: Locale(identifier: "en_US_POSIX")))
        }
    }
}

#if DEBUG
extension FinanceSnapshotBuilder {
    /// Mock mağazanın (26 Eylül 2026) anlık görüntüsü, okunur JSON.
    static func mockSnapshotJSON() -> String {
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        guard let data = try? encoder.encode(build(from: AppStore(mode: .demo))) else { return "{}" }
        return String(decoding: data, as: UTF8.self)
    }

    /// Fikstürle (spec/fixtures/snapshot.json) alan alan karşılaştırır. Boş dizi: birebir aynı;
    /// değilse "yol: fikstür ≠ uygulama" satırları.
    static func differences(fromFixture fixture: Data, store: AppStore = AppStore(mode: .demo)) throws -> [String] {
        let expected = try JSONDecoder().decode(JSONValue.self, from: fixture)
        let actual = try JSONValue(encoding: build(from: store))
        var out: [String] = []
        diff(expected, actual, path: "", into: &out)
        return out
    }

    private static func diff(_ expected: JSONValue, _ actual: JSONValue, path: String, into out: inout [String]) {
        switch (expected, actual) {
        case (.object(let a), .object(let b)):
            for key in Set(a.keys).union(b.keys).sorted() {
                let child = path.isEmpty ? key : path + "." + key
                switch (a[key], b[key]) {
                case let (left?, right?): diff(left, right, path: child, into: &out)
                case let (left?, nil): out.append("\(child): \(text(left)) ≠ (yok)")
                case let (nil, right?): out.append("\(child): (yok) ≠ \(text(right))")
                default: break
                }
            }
        case (.array(let a), .array(let b)):
            if a.count != b.count { out.append("\(path): \(a.count) öğe ≠ \(b.count) öğe") }
            for index in 0..<min(a.count, b.count) { diff(a[index], b[index], path: "\(path)[\(index)]", into: &out) }
        default:
            if expected != actual { out.append("\(path): \(text(expected)) ≠ \(text(actual))") }
        }
    }

    private static func text(_ value: JSONValue) -> String {
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.sortedKeys, .withoutEscapingSlashes]
        return (try? encoder.encode(value)).map { String(decoding: $0, as: UTF8.self) } ?? "?"
    }
}
#endif
