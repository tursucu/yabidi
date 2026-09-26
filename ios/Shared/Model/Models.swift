import Foundation

// MARK: - Kategori

enum Category: String, CaseIterable, Identifiable, Hashable, Sendable {
    case market, food, transport, home, bills, health, shopping, entertainment, education, other
    /// Gelir hareketleri için (maaş, iade…).
    case income

    var id: String { rawValue }

    /// Gider kategorileri (seçicide ve bütçede görünenler).
    static var expenseCases: [Category] { [.market, .food, .transport, .home, .bills, .health, .shopping, .entertainment, .education, .other] }

    var title: String {
        switch self {
        case .market: "Market"
        case .food: "Yeme-içme"
        case .transport: "Ulaşım"
        case .home: "Ev ve kira"
        case .bills: "Faturalar"
        case .health: "Sağlık"
        case .shopping: "Alışveriş"
        case .entertainment: "Eğlence"
        case .education: "Eğitim"
        case .other: "Diğer"
        case .income: "Gelir"
        }
    }

    /// SF Symbol adı.
    var symbol: String {
        switch self {
        case .market: "cart"
        case .food: "fork.knife"
        case .transport: "car"
        case .home: "house"
        case .bills: "bolt"
        case .health: "cross.case"
        case .shopping: "bag"
        case .entertainment: "ticket"
        case .education: "book"
        case .other: "ellipsis"
        case .income: "arrow.down.left"
        }
    }

    /// Kategori paleti. Gelir `positive` kullanır (nil).
    var tint: CategoryTint? {
        switch self {
        case .market: .green
        case .food: .orange
        case .transport: .sky
        case .home: .indigo
        case .bills: .ochre
        case .health: .teal
        case .shopping: .pink
        case .entertainment: .plum
        case .education: .brown
        case .other: .gray
        case .income: nil
        }
    }
}

// MARK: - Hesap

enum AccountKind: String, CaseIterable, Identifiable, Hashable, Sendable {
    case bank, cash, investment, creditCard, loan, person

    var id: String { rawValue }

    var title: String {
        switch self {
        case .bank: "Banka hesabı"
        case .cash: "Nakit"
        case .investment: "Yatırım"
        case .creditCard: "Kredi kartı"
        case .loan: "Kredi"
        case .person: "Kişi"
        }
    }

    /// Hesaplar ekranındaki grup başlığı.
    var groupTitle: String {
        switch self {
        case .bank: "Banka"
        case .cash: "Nakit"
        case .investment: "Yatırım"
        case .creditCard, .loan: "Kartlar ve krediler"
        case .person: "Kişiler"
        }
    }

    var symbol: String {
        switch self {
        case .bank: "building.columns"
        case .cash: "banknote"
        case .investment: "chart.line.uptrend.xyaxis"
        case .creditCard: "creditcard"
        case .loan: "building.columns"
        case .person: "person"
        }
    }

    /// Borç türü mü (kart, kredi, kişiye borç)?
    var isLiability: Bool { self == .creditCard || self == .loan || self == .person }
}

struct Account: Identifiable, Hashable, Sendable {
    let id: UUID
    var name: String
    var institution: String
    var lastFour: String? = nil
    var kind: AccountKind
    /// Varlıklarda bakiye; borçlarda kalan borç (pozitif).
    var balance: Decimal
    var currency: String = "TRY"
    /// Satır alt metni için ek bilgi ("Elle güncelleniyor", "Fon ve hisse").
    var note: String? = nil
    /// Yatırım: bu ayki değişim yüzdesi.
    var monthChangePercent: Double? = nil
    var connectionBroken: Bool = false
    var isManual: Bool = false
    /// Arşivlenen hesap listelerden, toplamlardan ve borç planından çıkar; eski hareketlerde adı görünmeye devam eder.
    var isArchived: Bool = false

    // Kredi kartı
    var cardLimit: Decimal? = nil
    var statementDay: Int? = nil

    // Borç bilgileri (kart, kredi, kişi) — borç planı aynı kaydı kullanır.
    /// Aylık faiz oranı yüzdesi (ör. 4.25). Faizsizse nil.
    var monthlyInterestPercent: Decimal? = nil
    /// Kartta asgari tutar; kayıt anında borç × `minimumPaymentPercent` ile hesaplanıp saklanır. Kredide taksit tutarı.
    var minimumPayment: Decimal? = nil
    /// Kredi kartının asgari ödeme oranı (ör. 20). Ülkeye göre değiştiği için kullanıcı girer.
    var minimumPaymentPercent: Decimal? = nil
    var nextPaymentAmount: Decimal? = nil
    var nextPaymentDate: Date? = nil
    var originalBalance: Decimal? = nil
    var installmentsPaid: Int? = nil
    var installmentsTotal: Int? = nil

    var isLiability: Bool { kind.isLiability }

    /// "Ziraat •••• 5530"
    var subtitle: String {
        if let lastFour { return institution + " •••• " + lastFour }
        return note ?? institution
    }
}

// MARK: - Hareket

enum TransactionKind: String, CaseIterable, Hashable, Sendable {
    case expense, income, transfer

    var title: String {
        switch self {
        case .expense: "Gider"
        case .income: "Gelir"
        case .transfer: "Transfer"
        }
    }
}

enum TransactionSource: String, Hashable, Sendable {
    case manual, ai, statement, receipt

    var badgeTitle: String? {
        switch self {
        case .manual: nil
        case .ai: "AI ile eklendi"
        case .statement: "Ekstreden"
        case .receipt: "Fişten"
        }
    }
}

struct Transaction: Identifiable, Hashable, Sendable {
    let id: UUID
    var title: String
    /// Her zaman pozitif büyüklük; yönü `kind` belirler.
    var amount: Decimal
    var kind: TransactionKind
    var category: Category
    var accountID: UUID?
    /// Transferde hedef hesap.
    var toAccountID: UUID? = nil
    var date: Date
    var note: String? = nil
    var source: TransactionSource = .manual
    var isRecurring: Bool = false
    var installmentCurrent: Int? = nil
    var installmentTotal: Int? = nil
    var needsReview: Bool = false
    var receiptMatched: Bool = false
    var currency: String = "TRY"
    /// Döviz hareketlerinde TL karşılığı.
    var approxTRY: Decimal? = nil

    /// Gelir +, gider −, transfer 0 (net değeri değiştirmez).
    var signedAmount: Decimal {
        switch kind {
        case .income: amount
        case .expense: -amount
        case .transfer: 0
        }
    }

    var installmentText: String? {
        guard let c = installmentCurrent, let t = installmentTotal else { return nil }
        return "Taksit \(c)/\(t)"
    }
}

/// Yeni hareket sheet'ini önceden doldurmak için (asistan, fiş, kısayol).
struct TransactionDraft: Hashable, Sendable {
    var title: String = ""
    var amount: Decimal? = nil
    var kind: TransactionKind = .expense
    var category: Category? = nil
    var accountID: UUID? = nil
    var date: Date? = nil
    var note: String = ""
}

// MARK: - Bütçe, hedef, tekrarlayan

struct Budget: Identifiable, Hashable, Sendable {
    let id: UUID
    var category: Category
    var limit: Decimal
    /// Kira gibi sabit gider: dolunca "ödendi" sayılır.
    var isFixed: Bool = false
}

enum BudgetState: Hashable, Sendable {
    case normal, warning, over, done
}

struct Goal: Identifiable, Hashable, Sendable {
    let id: UUID
    var name: String
    var symbol: String
    var target: Decimal
    var saved: Decimal
    var deadline: Date?
    var savedThisMonth: Decimal = 0
    var completedAt: Date? = nil
    var accountID: UUID? = nil

    var progress: Double { target > 0 ? min(1, (saved / target).doubleValue) : 0 }
    var isCompleted: Bool { completedAt != nil || saved >= target }

    /// Hedef tarihe kadar gereken aylık birikim.
    var monthlyNeeded: Decimal? {
        guard let deadline, !isCompleted else { return nil }
        let months = max(1, AppClock.calendar.dateComponents([.month], from: AppClock.today, to: deadline).month ?? 1)
        return ((target - saved) / Decimal(months)).rounded(0)
    }
}

enum RecurrenceFrequency: String, CaseIterable, Hashable, Sendable {
    case weekly, monthly, yearly

    var title: String {
        switch self {
        case .weekly: "Haftalık"
        case .monthly: "Aylık"
        case .yearly: "Yıllık"
        }
    }
}

struct RecurringPayment: Identifiable, Hashable, Sendable {
    let id: UUID
    var title: String
    var amount: Decimal
    var category: Category
    var accountID: UUID?
    var frequency: RecurrenceFrequency
    var nextDate: Date
    var isSubscription: Bool = false
    var isIncome: Bool = false
    var isPaused: Bool = false
}

// MARK: - Bildirim ve geçmiş

enum NotificationKind: String, Hashable, Sendable {
    case budget, payment, assistant, goal, account, income

    var symbol: String {
        switch self {
        case .budget: "exclamationmark.triangle.fill"
        case .payment: "calendar"
        case .assistant: "sparkles"
        case .goal: "target"
        case .account: "wifi.slash"
        case .income: "arrow.down.left"
        }
    }
}

struct AppNotification: Identifiable, Hashable, Sendable {
    let id: UUID
    var title: String
    var body: String
    var date: Date
    var kind: NotificationKind
    var isRead: Bool = false
    var tone: BudgetState = .normal
}

struct MonthSummary: Identifiable, Hashable, Sendable {
    var id: Date { month }
    var month: Date
    var income: Decimal
    var expense: Decimal
    var netWorth: Decimal
}
