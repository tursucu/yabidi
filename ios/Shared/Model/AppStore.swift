import Foundation
import Observation

/// Bütçe satırı (Özet'teki en önemli uyarı, Planlar › Bütçe, asistan, widget). Bütün değerler sunucudan gelir.
struct BudgetStatus: Identifiable, Hashable, Sendable {
    var id: Category { category }
    let category: Category
    let limit: Decimal
    let spent: Decimal
    /// Limit − harcama; aşımda eksi.
    let remaining: Decimal
    /// Harcama / limit (tam oran; yüzde biçimi ekranda).
    let progress: Double
    let state: BudgetState
    let isFixed: Bool
    /// Aşılan bütçede asistanın önerdiği yeni limit.
    let suggestedLimit: Decimal?

    init(_ line: BudgetLine) {
        category = line.category
        limit = line.limit
        spent = line.spent
        remaining = line.remaining
        progress = line.progress
        state = line.state
        isFixed = line.isFixed
        suggestedLimit = line.suggestedLimit
    }
}

/// Liste gün başlığı: günün hareketleri ve sunucunun hesapladığı net toplamı (gelir − gider).
struct DaySection: Identifiable, Hashable {
    var id: Date { day }
    let day: Date
    let items: [Transaction]
    /// Toplam henüz gelmediyse nil (süzülmüş liste yüklenirken).
    let total: Decimal?
}

/// Uygulamanın tek veri kaynağı. Telefon hesap yapmaz: sunucunun görünümünü (`FinanceView`) tutar ve ekranlara verir;
/// her kullanıcı eylemi bir sunucu işlemidir (`FinanceOperation`) ve dönen görünüm belleğe yazılır.
/// - Gerçek mod: görünüm girişten sonra sunucudan gelir (`FinanceSync`); telefona yazılmaz.
/// - Örnek mod (geliştirici önizlemeleri ve ekran görüntüleri): sunucunun önceden hesapladığı spec/mock-view.json;
///   değişiklik kaydedilmez.
@Observable
final class AppStore {
    /// Verinin kaynağı: kullanıcının kendi verisi ya da örnek veriler.
    let mode: DataMode
    /// Sunucunun hesapladığı görünüm.
    private(set) var view = FinanceView()

    /// Kaydedilen satır listede 1,5 sn vurgulanır.
    var highlightedTransactionID: UUID?
    /// Premium: gerçek veride sunucunun kararı (`me.plan`), `SubscriptionService` yazar.
    var isPremium = false
    /// Ücretsiz planda aylık asistan mesaj kotası; gerçek veride sunucunun değeri (`me.aiQuota.limit`).
    var aiMessagesLimit = 10
    /// Asistanda aylık sınır yok: sunucunun `me.aiQuota.limit` değeri null (Premium ya da ücretsiz planda kotadan muaf
    /// App Review inceleme hesabı). `SubscriptionService` yazar.
    var aiMessagesUnlimited = false
    /// Bu oturumda yerel asistanla gönderilen mesajlar (sayacı sohbet sunucusu tutacak; o zamana kadar oturumluk).
    private(set) var aiMessagesSentLocally = 0

    /// İşlemleri yapan sunucu bağlantısı (gerçek modda `FinanceSync`); örnek modda yok.
    @ObservationIgnored weak var backend: (any FinanceBackend)?

    /// Gerçek mod boş başlar; veri girişten sonra sunucudan gelir (`apply`).
    init(mode: DataMode = .current) {
        self.mode = mode
        if mode == .demo {
            view = FinanceView.demo ?? FinanceView()
            Fmt.defaultCurrency = view.profile.baseCurrency
            Fmt.amountUnit = view.marketRules.amountUnit ?? Fmt.fallbackAmountUnit(view.profile.baseCurrency)
        }
    }

    // MARK: - Sunucu görünümü

    /// Sunucudan gelen görünümü belleğe yazar: yükleme, yenileme ve her işlemin yanıtı. Para birimi verilmeyen tutarlar
    /// profilin temel para birimiyle yazılır (`Fmt.defaultCurrency`).
    func apply(_ view: FinanceView) {
        if view.profile.aiMessagesUsed != self.view.profile.aiMessagesUsed { aiMessagesSentLocally = 0 }
        Fmt.defaultCurrency = view.profile.baseCurrency
        Fmt.amountUnit = view.marketRules.amountUnit ?? Fmt.fallbackAmountUnit(view.profile.baseCurrency)
        self.view = view
    }

    /// Çıkışta belleği boşaltır; telefonda başka kopya yoktur.
    func clearAll() {
        view = FinanceView()
        highlightedTransactionID = nil
        isPremium = false
        aiMessagesUnlimited = false
        aiMessagesSentLocally = 0
    }

    // MARK: - Kayıtlar

    var profile: FinanceProfile { view.profile }
    var userName: String { view.profile.userName }
    /// Toplamların para birimi (profil; kullanıcı seçmediyse ülkesinin para birimi).
    var baseCurrency: String { view.profile.baseCurrency }
    /// Kullanıcının ülkesi (ISO alfa-2); bilinmiyorsa boş.
    var country: String { view.profile.country }
    var onboarded: Bool { view.profile.onboarded }
    /// Arşivdekiler dahil (eski hareketlerdeki hesap adları için).
    var accounts: [Account] { view.accounts }
    var transactions: [Transaction] { view.transactions }
    var budgets: [Budget] { view.budgets }
    /// Eklenme sırasıyla.
    var goals: [Goal] { view.goals }
    var recurring: [RecurringPayment] { view.recurring }
    var notifications: [AppNotification] { view.notifications }

    func account(_ id: UUID?) -> Account? {
        guard let id else { return nil }
        return view.accounts.first { $0.id == id }
    }

    func transaction(_ id: UUID) -> Transaction? { view.transactions.first { $0.id == id } }
    func goal(_ id: UUID) -> Goal? { view.goals.first { $0.id == id } }
    func recurringPayment(_ id: UUID) -> RecurringPayment? { view.recurring.first { $0.id == id } }
    func accountName(_ id: UUID?) -> String { account(id)?.name ?? "—" }

    /// Taksitli hareketin toplam tutarı (düzenleme formu).
    func installmentTotalAmount(_ id: UUID) -> Decimal? {
        view.txExtras.first { $0.id == id }?.installmentTotalAmount
    }

    /// Arşivlenmemiş hesaplar (listeler ve seçiciler).
    var activeAccounts: [Account] { view.accounts.filter { !$0.isArchived } }
    var assetAccounts: [Account] { activeAccounts.filter { !$0.isLiability } }
    var debtAccounts: [Account] { activeAccounts.filter(\.isLiability) }

    // MARK: - Ayarlar (değişiklik sunucuya gider)

    /// Gizli mod: tüm tutarlar "••••". Değişiklik hemen görünür ve sunucuya işlem olarak gider.
    var amountsHidden: Bool {
        get { view.profile.amountsHidden }
        set {
            guard newValue != view.profile.amountsHidden else { return }
            view.profile.amountsHidden = newValue
            guard backend != nil else { return }
            Task { try? await self.updateProfile(ProfileChange(amountsHidden: newValue)) }
        }
    }

    var debtStrategy: PayoffStrategy { view.profile.debtStrategy }
    var debtMonthlyBudget: Decimal { view.profile.debtMonthlyBudget }

    /// Kotadan düşen asistan mesajı sayısı.
    var aiMessagesUsed: Int { view.profile.aiMessagesUsed + aiMessagesSentLocally }

    /// Yerel asistan bir mesaj gönderdi (ücretsiz kota).
    func countAssistantMessage() {
        guard !isPremium, !aiMessagesUnlimited, aiMessagesUsed < aiMessagesLimit else { return }
        aiMessagesSentLocally += 1
    }

    /// Bu ay asistana mesaj gönderilebilir mi (yerel sayaç): Premium ya da sınırsız hesapta her zaman.
    var canSendAssistantMessage: Bool {
        isPremium || aiMessagesUnlimited || aiMessagesUsed < aiMessagesLimit
    }

    // MARK: - Ücretsiz planın sınırları (sunucu)

    /// "Yeni hedef" açılabilir mi: sunucunun görünümü (`goalsOverview.canAddGoal`; ücretsiz planda en çok 1 açık hedef).
    /// Bu oturumda Premium açıldıysa görünüm yenilenmeden de açılır; son kararı sunucu verir (`PREMIUM_REQUIRED`).
    var canAddGoal: Bool { isPremium || view.goalsOverview.allowsNewGoal }

    /// Birden çok borcun planı kilitli (sunucu: ücretsiz planda 2+ açık borç). Plan ekranında Premium kartı görünür.
    var isDebtPlanLocked: Bool { view.debts.isPlanLocked }

    // MARK: - Tarih

    /// Uygulama takvimindeki bu ayın başı (tarih etiketleri için).
    var currentMonth: Date { AppClock.startOfMonth(AppClock.today) }

    /// Bu ayın bugünden sonra kalan günü (sunucu).
    var daysLeftInMonth: Int { view.daysLeftInMonth }

    // MARK: - Net değer ve ay

    var netWorth: Decimal { view.dashboard.netWorth.value }
    var assetsTotal: Decimal { view.dashboard.netWorth.assets }
    var liabilitiesTotal: Decimal { view.dashboard.netWorth.liabilities }
    /// Bu ayki net değer değişimi (geçen ay sonuna göre).
    var netWorthChangeThisMonth: Decimal { view.dashboard.netWorth.changeThisMonth }

    /// Önceki aylar (en çok 6, eskiden yeniye).
    var history: [MonthSummary] { view.history }

    var monthIncome: Decimal { view.dashboard.month.income }
    var monthExpense: Decimal { view.dashboard.month.expense }
    var monthNet: Decimal { view.dashboard.month.net }
    /// Geçen aya göre gider değişimi (−0,068 = %6,8 az).
    var expenseChangeVsLastMonth: Double { view.dashboard.month.expenseChange }

    /// Bu ayın gider kategorisi (geçen ayla).
    func categorySpend(_ category: Category) -> CategorySpend? {
        view.spending.first { $0.category == category }
    }

    /// Bu ay bir gider kategorisine harcanan.
    func spent(_ category: Category) -> Decimal { categorySpend(category)?.amount ?? 0 }

    /// Bu ay harcanan kategoriler, büyükten küçüğe (eşitlikte sunucu sırası).
    var spendingCategories: [CategorySpend] {
        view.spending.enumerated()
            .filter { $0.element.amount > 0 }
            .sorted { $0.element.amount == $1.element.amount ? $0.offset < $1.offset : $0.element.amount > $1.element.amount }
            .map(\.element)
    }

    // MARK: - Bütçe

    var budgetStatuses: [BudgetStatus] { view.dashboard.budget.lines.map { BudgetStatus($0) } }
    var budgetLimitTotal: Decimal { view.dashboard.budget.limitTotal }
    var budgetSpentTotal: Decimal { view.dashboard.budget.spentTotal }
    var budgetRemaining: Decimal { view.dashboard.budget.remaining }
    var budgetProgress: Double { view.dashboard.budget.progress }
    /// Toplam halkanın durumu.
    var budgetState: BudgetState { view.dashboard.budget.state }
    /// Kurulumun bütçe adımı (ortalama gider, önerilen toplam, seçenekler).
    var budgetStart: BudgetStart { view.budgetStart }
    /// Pazarın kuralları (faiz tabanı): sunucu seçer.
    var marketRules: MarketRules { view.marketRules }
    var budgetSuggestion: BudgetSuggestion? { view.dashboard.budget.suggestion }

    /// Özet'teki en önemli tek uyarı: en dolu aşılan ve en dolu %80'i geçen bütçe.
    var topBudgetAlert: (over: BudgetStatus?, warning: BudgetStatus?) {
        let alert = view.dashboard.budget.topAlert
        return (alert.over.map { BudgetStatus($0) }, alert.warning.map { BudgetStatus($0) })
    }

    // MARK: - Hareket listeleri

    /// Günlere göre gruplar (yeniden eskiye). Gün toplamı verilen sözlükten gelir; verilmezse süzgeçsiz gün toplamı.
    func daySections(_ list: [Transaction], totals: [Date: Decimal]? = nil) -> [DaySection] {
        let lookup = totals ?? dayTotals
        let groups = Dictionary(grouping: list) { AppClock.calendar.startOfDay(for: $0.date) }
        return groups.keys.sorted(by: >).map { day in
            DaySection(day: day, items: groups[day]!.sorted { $0.date > $1.date }, total: lookup[day])
        }
    }

    /// Süzgeçsiz gün toplamları (günün başı → gelir − gider).
    var dayTotals: [Date: Decimal] { Self.dayLookup(view.dayTotals) }

    /// Sunucunun gün toplamları sözlük olarak (günün başı → toplam).
    static func dayLookup(_ days: [DayTotal]) -> [Date: Decimal] {
        Dictionary(days.map { (AppClock.calendar.startOfDay(for: $0.day), $0.total) }, uniquingKeysWith: { first, _ in first })
    }

    /// Bugünün hareketleri, yeniden eskiye (sunucunun listesi).
    var todaysTransactions: [Transaction] {
        view.dashboard.todayTransactionIDs.compactMap { transaction($0) }
    }

    /// Bugünün net toplamı.
    var todayTotal: Decimal { view.dashboard.todayTotal }

    // MARK: - Yaklaşan ödemeler

    /// 30 gün içindeki borç ödemeleri (kart son ödeme, kredi taksiti), tarihe göre.
    var upcomingPayments: [UpcomingPayment] { view.dashboard.upcomingPayments }

    // MARK: - Hedefler

    func goalStatus(_ id: UUID) -> GoalStatus? { view.goalsOverview.items.first { $0.goalID == id } }
    func isCompleted(_ goal: Goal) -> Bool { goalStatus(goal.id)?.isCompleted ?? false }
    var activeGoals: [Goal] { view.goals.filter { !isCompleted($0) } }
    var completedGoals: [Goal] { view.goals.filter { isCompleted($0) } }
    var totalSaved: Decimal { view.goalsOverview.totalSaved }
    var savedThisMonth: Decimal { view.goalsOverview.savedThisMonth }
    var goalsOverview: GoalsOverview { view.goalsOverview }

    // MARK: - Borçlar

    var debts: DebtsOverview { view.debts }
    func debtStatus(_ id: UUID) -> DebtStatus? { view.debts.items.first { $0.accountID == id } }
    var debtOriginalTotal: Decimal { view.debts.originalTotal }
    var debtPaidRatio: Double { view.debts.paidRatio }

    /// Kayıtlı yöntem ve bütçeyle plan.
    var debtPlan: DebtPlan? { view.debts.plan }

    /// Aynı bütçeyle verilen yöntemin planı (karşılaştırma kartı).
    func debtPlan(for strategy: PayoffStrategy) -> DebtPlan? {
        strategy == .avalanche ? view.debts.avalanche : view.debts.snowball
    }

    /// Kapanmamış, arşivsiz borçlar (plan kurulabilir).
    var openDebts: [Account] {
        debtAccounts.filter { !(debtStatus($0.id)?.isClosed ?? ($0.balance <= 0)) }
    }

    // MARK: - Hesaplar

    func accountStat(_ id: UUID) -> AccountStat? { view.accountStats.first { $0.accountID == id } }
    var accountGroups: [AccountGroup] { view.accountGroups }

    // MARK: - Tekrarlayan

    /// Giderler (gelir hariç), sunucu sırasıyla.
    var recurringExpenses: [RecurringPayment] { view.recurring.filter { !$0.isIncome } }
    var recurringOverview: RecurringOverview { view.recurringOverview }
    var recurringMonthlyTotal: Decimal { view.recurringOverview.monthlyTotal }
    func recurringStatus(_ id: UUID) -> RecurringStatus? { view.recurringOverview.items.first { $0.recurringID == id } }

    // MARK: - Rapor

    func report(_ period: ReportPeriod) -> Report {
        switch period {
        case .week: view.reportWeek
        case .month: view.reportMonth
        case .year: view.reportYear
        }
    }

    // MARK: - Bildirimler

    var unreadNotificationCount: Int { view.dashboard.unreadNotificationCount }

    // MARK: - Tutar gösterimi

    /// Hesabın para birimi; hesap yoksa nil (tutar temel para birimiyle yazılır). Hesaba bağlı tutarlar (bakiye,
    /// taksit, asgari ödeme, yaklaşan ödeme, tekrarlayan ödeme) hesabın kendi para biriminde yazılır; toplamlar ve
    /// planlar sunucunun temel para birimine çevirdiği değerlerdir.
    func currency(ofAccount id: UUID?) -> String? {
        guard let id else { return nil }
        return view.accounts.first { $0.id == id }?.currency
    }

    /// Gizli moda saygılı tutar metni. Para birimi verilmezse kullanıcının temel para birimi (`Fmt.defaultCurrency`:
    /// profil gelince onun `baseCurrency`'si, o zamana kadar cihazın bölgesininki).
    func money(_ value: Decimal, currency: String? = nil, sign: SignDisplay = .auto, decimals: Bool = true) -> String {
        amountsHidden ? Fmt.hidden : Fmt.money(value, currency: currency, sign: sign, decimals: decimals)
    }

    // MARK: - İşlemler

    /// Eylemi sunucuda yapar ve dönen görünümü belleğe yazar.
    func perform(_ operation: FinanceOperation) async throws {
        guard let backend else {
            throw mode == .demo ? FinanceOperationError.demoReadOnly : FinanceOperationError.unavailable
        }
        let view = try await backend.perform(operation)
        apply(view)
    }

    /// Borç planı simülasyonu ("ayda X fazla ödesem"); görünümü değiştirmez. Örnek veride yalnızca dosyada kayıtlı
    /// simülasyonlar vardır.
    func simulateDebtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan {
        guard let backend else {
            if mode == .demo, let plan = FinanceView.demoFile?.debtPlan(for: request) { return plan }
            throw mode == .demo ? FinanceOperationError.demoReadOnly : FinanceOperationError.unavailable
        }
        return try await backend.debtPlan(request)
    }

    /// Form önizlemesi ya da süzülmüş liste toplamı; görünümü değiştirmez. Örnek veride yalnızca dosyada kayıtlı
    /// önizlemeler vardır.
    func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview {
        guard let backend else {
            if mode == .demo, let preview = FinanceView.demoFile?.preview(for: request) { return preview }
            throw mode == .demo ? FinanceOperationError.demoReadOnly : FinanceOperationError.unavailable
        }
        return try await backend.preview(request)
    }

    /// Profilde verilen alanları değiştirir.
    func updateProfile(_ change: ProfileChange) async throws {
        try await perform(.updateProfile(change))
    }

    /// Kurulum bitti (profilde işaretlenir).
    func finishOnboarding() async throws {
        try await updateProfile(ProfileChange(onboarded: true))
    }

    // MARK: - Önizleme ve testler

    /// Önizleme ve testlerde görünümü doğrudan değiştirir (ör. boş liste, tamamlanmış hedef). Uygulama akışında
    /// kullanılmaz: gerçek değişiklikler sunucu işlemidir.
    func replaceViewForPreview(_ change: (inout FinanceView) -> Void) {
        change(&view)
    }
}

/// Rapor dönemi (GraphQL `ReportPeriod`).
enum ReportPeriod: String, CaseIterable, Identifiable, Sendable {
    case week, month, year
    var id: Self { self }
}
