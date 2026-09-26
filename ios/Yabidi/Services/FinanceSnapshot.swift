import Foundation

/// Her sohbet isteğinde giden özet (api/internal/chat/snapshot.go › Snapshot). Rakamları uygulamanın hesapları üretir;
/// model yeniden hesaplamaz. Tutarlar ondalık metin ("1748.46"), yüzdeler "4.25", tarihler "yyyy-MM-dd".
/// İsteğe bağlı alanlar (Go `omitempty`) nil iken hiç yazılmaz. Örnek: spec/fixtures/snapshot.json.
nonisolated struct FinanceSnapshot: Codable, Sendable, Equatable {
    var v: Int = 1
    /// Uygulama takvimindeki bugün (Europe/Istanbul).
    var today: String
    /// "2026-09"
    var month: String
    /// Tüm tutarların para birimi (ISO 4217).
    var currency: String
    var totals: Totals
    /// En çok 20.
    var budgets: [BudgetLine]
    /// En çok 20.
    var goals: [GoalLine]
    /// En çok 20.
    var debts: [DebtLine]
    var debtPlan: DebtPlan?
    /// Önümüzdeki 30 gün, en çok 20.
    var upcomingPayments: [PaymentLine]
    /// En çok 40.
    var recurring: [Recurring]?
    /// Arşivlenmemiş hesaplar, en çok 30. Kart ve hesap numarasının yalnızca son dört hanesi.
    var accounts: [AccountLine]?
    var last30Days: SpendWindow
    var weeks: Weeks?

    struct Totals: Codable, Sendable, Equatable {
        var netWorth: String
        var assets: String
        var liabilities: String
        var monthIncome: String
        var monthExpense: String
        var monthNet: String
        var lastMonthIncome: String?
        var lastMonthExpense: String?
        var budgetLimit: String?
        var budgetSpent: String?
        var budgetRemaining: String?
        var daysLeftInMonth: Int
    }

    struct BudgetLine: Codable, Sendable, Equatable {
        /// `Category.rawValue` (gider kategorisi).
        var categoryKey: String
        var limit: String
        var spent: String
        /// limit − spent; aşımda negatif.
        var remaining: String
        var usedPercent: Int
        /// normal | warning | over | done
        var state: String
        var isFixed: Bool?
    }

    struct GoalLine: Codable, Sendable, Equatable {
        var name: String
        var target: String
        var saved: String
        var savedThisMonth: String?
        var progressPercent: Int
        var deadline: String?
        var monthlyNeeded: String?
        var isCompleted: Bool?
    }

    struct DebtLine: Codable, Sendable, Equatable {
        var name: String
        /// creditCard | loan | person
        var kind: String
        var balance: String
        var monthlyRatePercent: String?
        var minimumPayment: String?
        var minimumPaymentPercent: String?
        var nextPaymentDate: String?
        var nextPaymentAmount: String?
        var cardLimit: String?
        var lastFour: String?
        var installmentsPaid: Int?
        var installmentsTotal: Int?
    }

    struct DebtPlan: Codable, Sendable, Equatable {
        var monthlyBudget: String
        /// avalanche | snowball
        var strategy: String
        var months: Int
        var debtFreeDate: String
        var totalInterest: String
        var isFeasible: Bool
    }

    struct PaymentLine: Codable, Sendable, Equatable {
        var title: String
        var amount: String
        var date: String
        /// creditCard | loan | bill | subscription | other
        var kind: String
    }

    struct Recurring: Codable, Sendable, Equatable {
        var title: String
        var amount: String
        /// weekly | monthly | yearly
        var frequency: String
        var nextDate: String
        var categoryKey: String
        var isSubscription: Bool?
        var isIncome: Bool?
        var isPaused: Bool?
    }

    struct AccountLine: Codable, Sendable, Equatable {
        var name: String
        /// bank | cash | investment | creditCard | loan | person
        var kind: String
        var balance: String
        var institution: String?
        var lastFour: String?
        /// Yatırım: "2.4"
        var monthChangePercent: String?
    }

    /// Bir tarih aralığındaki harcama (`from` ve `to` dahil).
    struct SpendWindow: Codable, Sendable, Equatable {
        var from: String
        var to: String
        var total: String?
        var spendByCategory: [CategoryAmount]
        /// En çok 10.
        var topMerchants: [Merchant]?
    }

    struct CategoryAmount: Codable, Sendable, Equatable {
        var categoryKey: String
        var amount: String
    }

    struct Merchant: Codable, Sendable, Equatable {
        var name: String
        var amount: String
        var count: Int
    }

    /// Bu hafta ve geçen hafta (Pazartesi başlangıçlı).
    struct Weeks: Codable, Sendable, Equatable {
        var current: SpendWindow
        var previous: SpendWindow
    }
}
