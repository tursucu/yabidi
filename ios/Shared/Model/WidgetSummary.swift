import Foundation

/// Ana ekran ve kilit ekranı widget'larının gösterdiği her şey: sunucunun `GET /v1/widget/summary` yanıtı
/// (api/internal/widget; örnek: spec/widget-summary.json). Rakamları sunucu `financeView.dashboard` ile aynı
/// hesaplardan üretir, dikkat isteyen bütçeleri ve sıradaki ödemeyi de o seçer; widget yalnızca biçimler.
/// Kullanıcı tutarları gizlediyse (`amountsHidden`) tutar alanları nil gelir ve widget "••••" gösterir.
/// Günler ve aylar kullanıcının takvimindedir ("2026-09-26", "2026-09").
struct WidgetSummary: Decodable, Equatable, Sendable {
    var today: Date?
    /// Toplamların para birimi.
    var currency = "TRY"
    var amountsHidden = false
    /// Bugünün gelir − gideri (transferler 0).
    var todayTotal: Decimal?
    var todayCount = 0
    var budget = Budget()
    var netWorth = NetWorth()
    /// 30 gün içindeki ilk kart ya da kredi ödemesi.
    var nextPayment: Payment?

    struct Budget: Decodable, Equatable, Sendable {
        var month: Date?
        /// Kategori bütçesi sayısı; 0 ise bütçe kurulmamış.
        var count = 0
        var limit: Decimal?
        var spent: Decimal?
        /// Limit − harcama; aşımda eksi.
        var remaining: Decimal?
        var progress: Double = 0
        var state: BudgetState = .normal
        /// Ay sonuna kalan gün, bugün hariç.
        var daysLeft = 0
        /// Aşılan ya da %80'i geçen bütçeler, doluluğa göre, en çok 2.
        var critical: [BudgetLine] = []
    }

    struct BudgetLine: Decodable, Equatable, Sendable, Identifiable {
        var id: Category { category }
        var category: Category
        var spent: Decimal?
        var limit: Decimal?
        var progress: Double
        var state: BudgetState
    }

    struct NetWorth: Decodable, Equatable, Sendable {
        var value: Decimal?
        /// Geçen ay sonuna göre değişim.
        var changeThisMonth: Decimal?
    }

    struct Payment: Decodable, Equatable, Sendable {
        var accountId: UUID
        var title: String
        var kind: AccountKind
        /// Tutarın para birimi (hesabınki).
        var currency: String
        var date: Date
        /// Bugünden son güne kalan takvim günü (0 = bugün).
        var daysLeft: Int
        var amount: Decimal?
    }
}

extension WidgetSummary {
    /// Örnek veri modu ve widget galerisi: sunucunun önceden hesapladığı örnek görünümden (spec/mock-view*.json).
    /// Değerler görünümden seçilir ve sıralanır, hesaplanmaz; tutarlar setin taban para birimindedir.
    init(view: FinanceView) {
        let dashboard = view.dashboard
        let overview = dashboard.budget
        let critical = overview.lines
            .filter { $0.state == .over || $0.state == .warning }
            .sorted { $0.progress > $1.progress }
            .prefix(2)
            .map { BudgetLine(category: $0.category, spent: $0.spent, limit: $0.limit, progress: $0.progress, state: $0.state) }
        let currency = view.profile.baseCurrency
        self.init(
            today: view.today, currency: currency, amountsHidden: view.profile.amountsHidden,
            todayTotal: dashboard.todayTotal, todayCount: dashboard.todayTransactionIDs.count,
            budget: Budget(month: overview.month ?? view.currentMonth, count: overview.lines.count, limit: overview.limitTotal,
                           spent: overview.spentTotal, remaining: overview.remaining, progress: overview.progress,
                           state: overview.state, daysLeft: view.daysLeftInMonth, critical: Array(critical)),
            netWorth: NetWorth(value: dashboard.netWorth.value, changeThisMonth: dashboard.netWorth.changeThisMonth),
            nextPayment: dashboard.upcomingPayments.first.map {
                Payment(accountId: $0.accountID, title: $0.title, kind: $0.kind, currency: currency, date: $0.date,
                        daysLeft: $0.daysLeft, amount: $0.amount)
            })
        if amountsHidden { self = masked }
    }

    /// Tutarları çıkarılmış kopya (sunucunun gizli moddaki yanıtı gibi).
    var masked: WidgetSummary {
        var copy = self
        copy.amountsHidden = true
        copy.todayTotal = nil
        copy.budget.limit = nil
        copy.budget.spent = nil
        copy.budget.remaining = nil
        copy.budget.critical = copy.budget.critical.map { var line = $0; line.spent = nil; line.limit = nil; return line }
        copy.netWorth = NetWorth()
        copy.nextPayment?.amount = nil
        return copy
    }
}
