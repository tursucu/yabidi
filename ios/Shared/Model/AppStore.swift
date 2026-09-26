import Foundation
import Observation

/// Özet'teki "en önemli tek uyarı" ve bütçe satırları için.
struct BudgetStatus: Identifiable, Hashable {
    var id: Category { category }
    let category: Category
    let limit: Decimal
    let spent: Decimal
    let state: BudgetState
    let isFixed: Bool

    var progress: Double { limit > 0 ? (spent / limit).doubleValue : 0 }
    var remaining: Decimal { limit - spent }
}

struct UpcomingPayment: Identifiable, Hashable {
    let id: UUID
    let title: String
    let institution: String
    let amount: Decimal
    let date: Date
    let accountID: UUID
    var daysLeft: Int { AppClock.daysBetween(AppClock.today, date) }
    /// 7 gün ve daha yakınsa uyarı.
    var isSoon: Bool { daysLeft <= 7 }
}

struct DaySection: Identifiable, Hashable {
    var id: Date { day }
    let day: Date
    let items: [Transaction]
    /// Gelir − gider (transferler hariç).
    var total: Decimal { items.reduce(0) { $0 + $1.signedAmount } }
}

/// Uygulamanın tek veri kaynağı. Tüm ekranlar buradan okur ve buraya yazar.
/// Gerçek modda veri yalnızca bellektedir: girişten sonra sunucudan gelir (`apply`), değişiklikler sunucuya gider
/// (`FinanceSync`, `financeState`); telefona yazılmaz. Örnek modda bellekteki örnek verilerle çalışır.
@Observable
final class AppStore {
    /// Verinin kaynağı: kullanıcının kendi verisi ya da örnek veriler.
    let mode: DataMode
    var userName = ""
    /// Kurulum tamamlandı mı (sunucudaki profil). Gerçek modda kurulum, bu kapalı ve hiç hesap yokken açılır.
    var onboarded = false
    var accounts: [Account] = []
    var transactions: [Transaction] = []
    var budgets: [Budget] = []
    var goals: [Goal] = []
    var recurring: [RecurringPayment] = []
    var notifications: [AppNotification] = []
    /// Ay sonlarında kaydedilen net değer ("2026-08" → tutar); gerçek modda geçmiş grafiği için.
    var netWorthSnapshots: [String: Decimal] = [:]

    /// Gizli mod: tüm tutarlar "••••".
    var amountsHidden = false
    var isPremium = false
    var debtStrategy: PayoffStrategy = .avalanche
    var debtMonthlyBudget: Decimal = 0
    /// Ücretsiz planda aylık asistan mesaj kotası.
    var aiMessagesUsed = 0
    var aiMessagesLimit = 10
    /// Kaydedilen satır listede 1,5 sn vurgulanır.
    var highlightedTransactionID: UUID?

    /// Sunucuya giden ay sonu net değeri kaydı sınırı.
    static let netWorthSnapshotLimit = 120

    /// Gerçek mod boş başlar; veri girişten sonra sunucudan gelir (`apply`).
    init(mode: DataMode = .current) {
        self.mode = mode
        guard mode == .demo else { return }
        userName = MockData.userName
        onboarded = true
        accounts = MockData.accounts
        transactions = MockData.transactions
        budgets = MockData.budgets
        goals = MockData.goals
        recurring = MockData.recurring
        notifications = MockData.notifications
        debtMonthlyBudget = 7_500
        aiMessagesUsed = 7
    }

    // MARK: - Sunucu hâli (yalnızca gerçek mod)

    /// Sunucudan gelen hâli belleğe yazar: girişten sonraki yükleme ve sunucu bir değişikliği reddettiğinde.
    /// Sunucu listeleri ilk ekleniş sırasıyla döndürür. Hedefler bellekte yeniden eskiye durur (`addGoal` başa ekler);
    /// bu yüzden sunucu biçiminde ters çevrilir.
    func apply(_ state: FinanceState) {
        let profile = state.profile
        userName = profile.userName
        onboarded = profile.onboarded
        debtStrategy = profile.debtStrategy
        debtMonthlyBudget = profile.debtMonthlyBudget
        aiMessagesUsed = profile.aiMessagesUsed
        amountsHidden = profile.amountsHidden
        netWorthSnapshots = Dictionary(profile.netWorthSnapshots.map { ($0.month, $0.value) }, uniquingKeysWith: { _, last in last })
        accounts = state.accounts
        transactions = state.transactions
        budgets = state.budgets
        goals = state.goals.reversed()
        recurring = state.recurring
        notifications = state.notifications
    }

    /// Bellekteki hâl, sunucu biçiminde (eşitleme bunu tabanla karşılaştırır). Önce bu ayın net değeri kaydedilir;
    /// geçmiş grafiği ay sonu değerlerini buradan okur.
    var financeState: FinanceState {
        let month = Self.monthKey(AppClock.today)
        let worth = netWorth
        if mode == .live, netWorthSnapshots[month] != worth { netWorthSnapshots[month] = worth }
        let snapshots = netWorthSnapshots.sorted { $0.key < $1.key }.suffix(Self.netWorthSnapshotLimit)
        let profile = FinanceProfile(
            userName: userName, onboarded: onboarded, debtStrategy: debtStrategy, debtMonthlyBudget: debtMonthlyBudget,
            aiMessagesUsed: aiMessagesUsed, amountsHidden: amountsHidden,
            netWorthSnapshots: snapshots.map { NetWorthSnapshot(month: $0.key, value: $0.value) })
        // Hedefler sunucu sırasıyla (eskiden yeniye): aynı partide eklenen yeni hedefler de sunucuda doğru sırada durur.
        return FinanceState(profile: profile, accounts: accounts, transactions: transactions, budgets: budgets,
                            goals: goals.reversed(), recurring: recurring, notifications: notifications)
    }

    /// Sunucuya giden alanların hepsini okur (`financeState` ile aynı liste). `withObservationTracking` içinde çağrılınca
    /// bu alanlardan biri değişince haber alınır.
    func accessSyncedFields() {
        _ = (userName, onboarded, debtStrategy, debtMonthlyBudget, aiMessagesUsed, amountsHidden, netWorthSnapshots)
        _ = (accounts, transactions, budgets, goals, recurring, notifications)
    }

    /// Çıkışta belleği boşaltır; telefonda başka kopya yoktur.
    func clearAll() {
        userName = ""
        onboarded = false
        accounts = []
        transactions = []
        budgets = []
        goals = []
        recurring = []
        notifications = []
        netWorthSnapshots = [:]
        amountsHidden = false
        isPremium = false
        debtStrategy = .avalanche
        debtMonthlyBudget = 0
        aiMessagesUsed = 0
        highlightedTransactionID = nil
    }

    static func monthKey(_ date: Date) -> String {
        let c = AppClock.calendar.dateComponents([.year, .month], from: date)
        return String(format: "%04d-%02d", c.year ?? 0, c.month ?? 0)
    }

    // MARK: - Geçmiş aylar

    /// Önceki aylar (en fazla 6). Örnek veride sabit; gerçek veride hareketlerden hesaplanır.
    /// Geçmiş net değer: kayıtlı ay sonu değeri, yoksa bugünkü net değerden o aydan sonraki net akış çıkarılarak.
    var history: [MonthSummary] {
        if mode == .demo { return MockData.history }
        let current = currentMonth
        guard let first = transactions.map(\.date).min() else { return [] }
        let firstMonth = AppClock.startOfMonth(first)
        var result: [MonthSummary] = []
        for back in stride(from: 6, through: 1, by: -1) {
            let month = AppClock.addMonths(-back, to: current)
            guard month >= firstMonth else { continue }
            let end = AppClock.addMonths(1, to: month)
            let flowAfter = transactions.filter { $0.date >= end }.reduce(Decimal(0)) { $0 + $1.signedAmount }
            let worth = netWorthSnapshots[Self.monthKey(month)] ?? (netWorth - flowAfter)
            result.append(MonthSummary(month: month, income: income(in: month), expense: expense(in: month), netWorth: worth))
        }
        return result
    }

    /// Geçen ayın kategori harcamaları (içgörü ve rapor karşılaştırması).
    var lastMonthByCategory: [Category: Decimal] {
        if mode == .demo { return MockData.lastMonthByCategory }
        let last = AppClock.addMonths(-1, to: currentMonth)
        var result: [Category: Decimal] = [:]
        for tx in transactions(in: last) where tx.kind == .expense { result[tx.category, default: 0] += tx.amount }
        return result
    }

    /// Geçen ay günlük birikimli harcama (rapor çizgisi).
    var lastMonthCumulative: [Decimal] {
        if mode == .demo { return MockData.lastMonthCumulative }
        let last = AppClock.addMonths(-1, to: currentMonth)
        let days = AppClock.calendar.range(of: .day, in: .month, for: last)?.count ?? 30
        let expenses = transactions(in: last).filter { $0.kind == .expense }
        var total: Decimal = 0
        return (1...days).map { day in
            total += expenses.filter { AppClock.calendar.component(.day, from: $0.date) == day }.reduce(0) { $0 + $1.amount }
            return total
        }
    }

    // MARK: - Arama

    func account(_ id: UUID?) -> Account? {
        guard let id else { return nil }
        return accounts.first { $0.id == id }
    }

    func transaction(_ id: UUID) -> Transaction? { transactions.first { $0.id == id } }
    func goal(_ id: UUID) -> Goal? { goals.first { $0.id == id } }
    func accountName(_ id: UUID?) -> String { account(id)?.name ?? "—" }

    // MARK: - Net değer

    /// Arşivlenmemiş hesaplar. Listeler, seçiciler, toplamlar ve borç planı bunu kullanır;
    /// `accounts` ise eski hareketlerdeki hesap adları için arşivdekileri de tutar.
    var activeAccounts: [Account] { accounts.filter { !$0.isArchived } }
    var assetAccounts: [Account] { activeAccounts.filter { !$0.isLiability } }
    var debtAccounts: [Account] { activeAccounts.filter(\.isLiability) }
    var assetsTotal: Decimal { assetAccounts.reduce(0) { $0 + $1.balance } }
    var liabilitiesTotal: Decimal { debtAccounts.reduce(0) { $0 + $1.balance } }
    var netWorth: Decimal { assetsTotal - liabilitiesTotal }
    /// Bu ayki net değer değişimi (geçen ay sonuna göre).
    var netWorthChangeThisMonth: Decimal { netWorth - (history.last?.netWorth ?? netWorth) }

    // MARK: - Ay

    var currentMonth: Date { AppClock.startOfMonth(AppClock.today) }

    func transactions(in month: Date) -> [Transaction] {
        let start = AppClock.startOfMonth(month)
        let end = AppClock.addMonths(1, to: start)
        return transactions.filter { $0.date >= start && $0.date < end }
    }

    func income(in month: Date) -> Decimal {
        transactions(in: month).filter { $0.kind == .income }.reduce(0) { $0 + $1.amount }
    }

    func expense(in month: Date) -> Decimal {
        transactions(in: month).filter { $0.kind == .expense }.reduce(0) { $0 + $1.amount }
    }

    var monthIncome: Decimal { income(in: currentMonth) }
    var monthExpense: Decimal { expense(in: currentMonth) }
    var monthNet: Decimal { monthIncome - monthExpense }
    /// Birikim oranı (net / gelir).
    var savingsRate: Double { monthIncome > 0 ? (monthNet / monthIncome).doubleValue : 0 }
    /// Geçen aya göre gider değişimi (negatif = azaldı).
    var expenseChangeVsLastMonth: Double {
        guard let last = history.last, last.expense > 0 else { return 0 }
        return ((monthExpense - last.expense) / last.expense).doubleValue
    }

    func spent(_ category: Category, in month: Date? = nil) -> Decimal {
        transactions(in: month ?? currentMonth).filter { $0.kind == .expense && $0.category == category }.reduce(0) { $0 + $1.amount }
    }

    var daysLeftInMonth: Int {
        let end = AppClock.addMonths(1, to: currentMonth)
        return max(0, AppClock.daysBetween(AppClock.today, end) - 1)
    }

    // MARK: - Bütçe

    var budgetStatuses: [BudgetStatus] {
        budgets.map { b in
            let s = spent(b.category)
            return BudgetStatus(category: b.category, limit: b.limit, spent: s,
                                state: BudgetState.classify(spent: s, limit: b.limit, isFixed: b.isFixed), isFixed: b.isFixed)
        }
    }

    var budgetLimitTotal: Decimal { budgets.reduce(0) { $0 + $1.limit } }
    var budgetSpentTotal: Decimal { budgetStatuses.reduce(0) { $0 + $1.spent } }
    var budgetRemaining: Decimal { budgetLimitTotal - budgetSpentTotal }
    var budgetProgress: Double { budgetLimitTotal > 0 ? (budgetSpentTotal / budgetLimitTotal).doubleValue : 0 }

    /// Özet'teki en önemli tek uyarı: önce aşılan, sonra %80'i geçen bütçe.
    var topBudgetAlert: (over: BudgetStatus?, warning: BudgetStatus?) {
        let over = budgetStatuses.filter { $0.state == .over }.max { $0.progress < $1.progress }
        let warning = budgetStatuses.filter { $0.state == .warning }.max { $0.progress < $1.progress }
        return (over, warning)
    }

    /// Hiç kategori bütçesi yokken (yeni kullanıcı) toplamı genel bir başlangıç dağılımıyla kategorilere böler.
    /// Tavsiye değil, başlangıç noktasıdır; kullanıcı Planlar'dan her birini değiştirir. 50'nin katlarına yuvarlanır,
    /// kalan en büyük paya eklenir.
    func createDefaultBudgets(total: Decimal) {
        guard budgets.isEmpty, total > 0 else { return }
        let shares: [(Category, Decimal)] = [
            (.home, 30), (.market, 18), (.food, 10), (.bills, 10), (.transport, 8),
            (.shopping, 8), (.entertainment, 5), (.health, 4), (.other, 4), (.education, 3),
        ]
        var limits = shares.map { category, percent in (category, (total * percent / 100 / 50).rounded(0) * 50) }
        let remainder = total - limits.reduce(Decimal(0)) { $0 + $1.1 }
        limits[0].1 += remainder
        budgets = limits.filter { $0.1 > 0 }.map { Budget(id: UUID(), category: $0.0, limit: $0.1) }
    }

    func setBudget(_ category: Category, limit: Decimal) {
        if let i = budgets.firstIndex(where: { $0.category == category }) {
            budgets[i].limit = limit
        } else {
            budgets.append(Budget(id: UUID(), category: category, limit: limit))
        }
    }

    // MARK: - Hareket listeleri

    func daySections(_ list: [Transaction]) -> [DaySection] {
        let groups = Dictionary(grouping: list) { AppClock.calendar.startOfDay(for: $0.date) }
        return groups.keys.sorted(by: >).map { day in
            DaySection(day: day, items: groups[day]!.sorted { $0.date > $1.date })
        }
    }

    var todaysTransactions: [Transaction] {
        transactions.filter { AppClock.calendar.isDate($0.date, inSameDayAs: AppClock.today) }.sorted { $0.date > $1.date }
    }

    // MARK: - Yaklaşan ödemeler

    /// 30 gün içindeki borç ödemeleri (kart son ödeme, kredi taksiti).
    var upcomingPayments: [UpcomingPayment] {
        debtAccounts.compactMap { a in
            guard let date = a.nextPaymentDate, let amount = a.nextPaymentAmount, a.balance > 0 else { return nil }
            let days = AppClock.daysBetween(AppClock.today, date)
            guard days >= 0 && days <= 30 else { return nil }
            return UpcomingPayment(id: a.id, title: a.name, institution: a.institution, amount: amount, date: date, accountID: a.id)
        }
        .sorted { $0.date < $1.date }
    }

    // MARK: - Hedefler

    var activeGoals: [Goal] { goals.filter { !$0.isCompleted } }
    var totalSaved: Decimal { activeGoals.reduce(0) { $0 + $1.saved } }
    var savedThisMonth: Decimal { activeGoals.reduce(0) { $0 + $1.savedThisMonth } }

    func addGoal(_ goal: Goal) { goals.insert(goal, at: 0) }

    /// Hedefe para ekler; hedef tamamlanırsa true döner.
    @discardableResult
    func addMoney(to goalID: UUID, amount: Decimal) -> Bool {
        guard let i = goals.firstIndex(where: { $0.id == goalID }) else { return false }
        let wasDone = goals[i].isCompleted
        goals[i].saved += amount
        goals[i].savedThisMonth += amount
        if goals[i].saved >= goals[i].target && goals[i].completedAt == nil { goals[i].completedAt = AppClock.now }
        return !wasDone && goals[i].isCompleted
    }

    // MARK: - Borçlar

    var debtOriginalTotal: Decimal { debtAccounts.reduce(0) { $0 + ($1.originalBalance ?? $1.balance) } }
    var debtPaidRatio: Double {
        let orig = debtOriginalTotal
        return orig > 0 ? ((orig - liabilitiesTotal) / orig).doubleValue : 0
    }

    var debtPlanInputs: [DebtPlanInput] {
        debtAccounts.filter { $0.balance > 0 }.map { a in
            DebtPlanInput(id: a.id, name: a.name, balance: a.balance, monthlyRatePercent: a.monthlyInterestPercent ?? 0,
                          minimumPayment: a.minimumPayment ?? 0)
        }
    }

    func debtPlan(strategy: PayoffStrategy? = nil, monthlyBudget: Decimal? = nil) -> DebtPlanResult {
        DebtPlanner.simulate(debtPlanInputs, monthlyBudget: monthlyBudget ?? debtMonthlyBudget, strategy: strategy ?? debtStrategy)
    }

    /// Borca ödeme kaydeder; borç kapanırsa true döner.
    @discardableResult
    func recordPayment(debtID: UUID, amount: Decimal, from sourceID: UUID?, date: Date = AppClock.now) -> Bool {
        guard let debt = account(debtID) else { return false }
        let tx = Transaction(id: UUID(), title: debt.name + " ödemesi", amount: amount, kind: .transfer, category: .other,
                             accountID: sourceID, toAccountID: debtID, date: date)
        add(tx)
        return (account(debtID)?.balance ?? 1) <= 0
    }

    // MARK: - Tekrarlayan

    var recurringExpenses: [RecurringPayment] { recurring.filter { !$0.isIncome } }
    var recurringMonthlyTotal: Decimal {
        recurringExpenses.filter { !$0.isPaused }.reduce(0) { total, r in
            switch r.frequency {
            case .weekly: total + r.amount * 4
            case .monthly: total + r.amount
            case .yearly: total + (r.amount / 12).rounded(2)
            }
        }
    }

    // MARK: - Hesaplar

    func addAccount(_ account: Account) { accounts.append(account) }

    func updateAccount(_ account: Account) {
        guard let i = accounts.firstIndex(where: { $0.id == account.id }) else { return }
        accounts[i] = account
    }

    /// Hesabı arşivler (silmez). Geri almak için `setArchived(id, false)`.
    func setArchived(_ id: UUID, _ archived: Bool) {
        guard let i = accounts.firstIndex(where: { $0.id == id }) else { return }
        accounts[i].isArchived = archived
    }

    /// Kart asgari ödemesi: borç × oran, kuruşa yuvarlanır.
    static func minimumPayment(balance: Decimal, percent: Decimal) -> Decimal {
        (max(balance, 0) * percent / 100).rounded(2)
    }

    // MARK: - Hareket ekle / düzenle / sil

    func add(_ tx: Transaction) {
        transactions.append(tx)
        applyBalanceEffect(of: tx, sign: 1)
        highlightedTransactionID = tx.id
    }

    func update(_ tx: Transaction) {
        guard let i = transactions.firstIndex(where: { $0.id == tx.id }) else { return }
        applyBalanceEffect(of: transactions[i], sign: -1)
        transactions[i] = tx
        applyBalanceEffect(of: tx, sign: 1)
    }

    /// Siler ve geri alma için silinen hareketi döner.
    @discardableResult
    func delete(_ id: UUID) -> Transaction? {
        guard let i = transactions.firstIndex(where: { $0.id == id }) else { return nil }
        let tx = transactions.remove(at: i)
        applyBalanceEffect(of: tx, sign: -1)
        return tx
    }

    func restore(_ tx: Transaction) {
        guard transaction(tx.id) == nil else { return }
        transactions.append(tx)
        applyBalanceEffect(of: tx, sign: 1)
    }

    /// Hareketi kategorilere böler: ilk parça orijinal kaydı günceller, diğerleri yeni kayıt olur.
    func split(_ id: UUID, parts: [(category: Category, amount: Decimal)]) {
        guard let original = transaction(id), let first = parts.first else { return }
        var updated = original
        updated.category = first.category
        updated.amount = first.amount
        update(updated)
        for part in parts.dropFirst() {
            var copy = original
            copy = Transaction(id: UUID(), title: original.title, amount: part.amount, kind: original.kind, category: part.category,
                               accountID: original.accountID, date: original.date, note: original.note, source: original.source)
            add(copy)
        }
    }

    private func applyBalanceEffect(of tx: Transaction, sign: Decimal) {
        func change(_ id: UUID?, by delta: Decimal) {
            guard let id, let i = accounts.firstIndex(where: { $0.id == id }) else { return }
            accounts[i].balance += delta * sign
        }
        func isLiability(_ id: UUID?) -> Bool { account(id)?.isLiability ?? false }
        switch tx.kind {
        case .expense:
            change(tx.accountID, by: isLiability(tx.accountID) ? tx.amount : -tx.amount)
        case .income:
            change(tx.accountID, by: isLiability(tx.accountID) ? -tx.amount : tx.amount)
        case .transfer:
            change(tx.accountID, by: isLiability(tx.accountID) ? tx.amount : -tx.amount)
            change(tx.toAccountID, by: isLiability(tx.toAccountID) ? -tx.amount : tx.amount)
        }
    }

    // MARK: - Bildirimler

    var unreadNotificationCount: Int { notifications.filter { !$0.isRead }.count }

    func markAllNotificationsRead() {
        for i in notifications.indices { notifications[i].isRead = true }
    }

    // MARK: - Tutar gösterimi

    /// Gizli moda saygılı tutar metni.
    func money(_ value: Decimal, currency: String = "TRY", sign: SignDisplay = .auto, decimals: Bool = true) -> String {
        amountsHidden ? Fmt.hidden : Fmt.money(value, currency: currency, sign: sign, decimals: decimals)
    }
}
