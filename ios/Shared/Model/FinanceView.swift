import Foundation

// Sunucunun hesapladığı görünüm (GraphQL `financeView`, api/graph/schema/finance_views.graphqls; her işlem mutasyonu da
// bunu döndürür). Ham kayıtlar (hesaplar, hareketler, bütçe, hedefler, tekrarlayanlar, bildirimler, profil) ve ekranların
// gösterdiği bütün hesaplanmış değerler buradadır; telefon bunları yalnızca biçimlendirir, sıralar ve süzer
// (docs/decisions/server-calculations.md). JSON anahtarları uygulamanın sorgu belgesindeki adlardır (`FinanceAPI`);
// örnek veri modu aynı biçimdeki spec/mock-view.json'u okur. Tutarlar ondalık metin; tarihler ISO 8601, gün "YYYY-MM-DD",
// ay "YYYY-MM" (İstanbul takvimiyle günün ya da ayın başı).

struct FinanceView: Codable, Equatable, Sendable {
    /// Hesapların günü ve ayı (sunucu takvimi).
    var today: Date?
    var currentMonth: Date?
    /// Bu ayın bugünden sonra kalan günü.
    var daysLeftInMonth = 0
    var timeZone = "Europe/Istanbul"
    /// Kullanıcının pazarının kuralları (faiz tabanı); sunucu seçer.
    var marketRules = MarketRules()

    var profile = FinanceProfile()
    /// Arşivdekiler dahil, eklenme sırasıyla. Bakiyeleri sunucu hesaplar.
    var accounts: [Account] = []
    var transactions: [Transaction] = []
    /// Taksitli hareketlerin toplam tutarı (düzenleme formu).
    var txExtras: [TransactionExtra] = []
    var budgets: [Budget] = []
    /// Eklenme sırasıyla (en eski önce).
    var goals: [Goal] = []
    var recurring: [RecurringPayment] = []
    var notifications: [AppNotification] = []

    /// Özet ekranı: net değer, bu ay, bu ayın bütçesi, yaklaşan ödemeler, bugün.
    var dashboard = Dashboard()
    /// Bu aydan önceki en çok 6 ay (eskiden yeniye).
    var history: [MonthSummary] = []
    /// Bu ayın gider kategorileri (sabit sırayla) ve geçen ayla karşılaştırma.
    var spending: [CategorySpend] = []
    var goalsOverview = GoalsOverview()
    var debts = DebtsOverview()
    /// Hesap başına bu ayın akışı ve rozetler (arşivdekiler dahil).
    var accountStats: [AccountStat] = []
    /// Hesaplar ekranının grupları ve toplamları.
    var accountGroups: [AccountGroup] = []
    var recurringOverview = RecurringOverview()
    var reportWeek = Report()
    var reportMonth = Report()
    var reportYear = Report()
    /// Hareket olan her günün net toplamı (süzgeçsiz liste başlıkları).
    var dayTotals: [DayTotal] = []
    /// Kurulumun bütçe adımı: geçmiş ayların ortalama gideri, önerilen toplam ve seçenekler.
    var budgetStart = BudgetStart()
    /// Sunucunun saati (tanı için).
    var serverTime: Date?

    init() {}

    /// Eksik blok boş değerini alır (yeni alan henüz gelmiyorsa ekran boş kalır, çözüm bozulmaz).
    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        let empty = FinanceView()
        func value<T: Decodable>(_ key: CodingKeys, _ fallback: T) throws -> T {
            try c.decodeIfPresent(T.self, forKey: key) ?? fallback
        }
        today = try c.decodeIfPresent(Date.self, forKey: .today)
        currentMonth = try c.decodeIfPresent(Date.self, forKey: .currentMonth)
        daysLeftInMonth = try value(.daysLeftInMonth, empty.daysLeftInMonth)
        timeZone = try value(.timeZone, empty.timeZone)
        marketRules = try value(.marketRules, empty.marketRules)
        profile = try value(.profile, empty.profile)
        accounts = try value(.accounts, empty.accounts)
        transactions = try value(.transactions, empty.transactions)
        txExtras = try value(.txExtras, empty.txExtras)
        budgets = try value(.budgets, empty.budgets)
        goals = try value(.goals, empty.goals)
        recurring = try value(.recurring, empty.recurring)
        notifications = try value(.notifications, empty.notifications)
        dashboard = try value(.dashboard, empty.dashboard)
        history = try value(.history, empty.history)
        spending = try value(.spending, empty.spending)
        goalsOverview = try value(.goalsOverview, empty.goalsOverview)
        debts = try value(.debts, empty.debts)
        accountStats = try value(.accountStats, empty.accountStats)
        accountGroups = try value(.accountGroups, empty.accountGroups)
        recurringOverview = try value(.recurringOverview, empty.recurringOverview)
        reportWeek = try value(.reportWeek, empty.reportWeek)
        reportMonth = try value(.reportMonth, empty.reportMonth)
        reportYear = try value(.reportYear, empty.reportYear)
        dayTotals = try value(.dayTotals, empty.dayTotals)
        budgetStart = try value(.budgetStart, empty.budgetStart)
        serverTime = try c.decodeIfPresent(Date.self, forKey: .serverTime)
    }
}

/// Pazarın kuralları (sunucu, `MarketRules`): ülke profilinden gelen varsayılanlar.
struct MarketRules: Codable, Equatable, Sendable {
    /// Kart ve kredi faizinin sorulduğu ve gösterildiği taban. Yoksa aylık (eski sunucu, Türkiye).
    var interestBasis: InterestBasis = .monthly
    /// Haftanın ilk günü: ABD ve Kanada Pazar, diğerleri Pazartesi. Haftalık özet haftanın son günü 19:00'dadır
    /// (sunucu). Yoksa Pazartesi (eski sunucu, Türkiye).
    var weekStart: Weekday = .monday
    /// Tutar adımlarının birimi (taban para biriminde): TRY 10, USD ve CAD 1. Hazır tutarlar bunun katıdır. Yoksa
    /// (eski sunucu) para biriminden (`Fmt.fallbackAmountUnit`).
    var amountUnit: Decimal?

    init(interestBasis: InterestBasis = .monthly, weekStart: Weekday = .monday, amountUnit: Decimal? = nil) {
        self.interestBasis = interestBasis
        self.weekStart = weekStart
        self.amountUnit = amountUnit
    }

    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        interestBasis = try c.decodeIfPresent(InterestBasis.self, forKey: .interestBasis) ?? .monthly
        weekStart = try c.decodeIfPresent(Weekday.self, forKey: .weekStart) ?? .monday
        amountUnit = try c.decodeIfPresent(Decimal.self, forKey: .amountUnit)
    }

    /// Haftanın son günü (haftalık özetin günü): Pazartesi başlayan haftada Pazar, Pazar başlayan haftada Cumartesi.
    var weekEnd: Weekday { weekStart == .sunday ? .saturday : .sunday }
}

/// Haftanın günü (sunucu `Weekday`). Bilinmeyen değer Pazartesi okunur.
enum Weekday: String, Codable, Equatable, Sendable {
    case monday, tuesday, wednesday, thursday, friday, saturday, sunday

    init(from decoder: any Decoder) throws {
        let raw = try decoder.singleValueContainer().decode(String.self)
        self = Weekday(rawValue: raw) ?? .monday
    }
}

/// Faiz tabanı: Türkiye aylık oran, ABD ve Kanada yıllık oran (APR). Hesapları sunucu aylık oranla yapar.
enum InterestBasis: String, Codable, Equatable, Sendable {
    case monthly, annual

    /// Bilinmeyen değer (sonradan eklenen bir taban, ör. efektif yıllık) yıllık okunur: yıllık bir orandır.
    init(from decoder: any Decoder) throws {
        let raw = try decoder.singleValueContainer().decode(String.self)
        self = InterestBasis(rawValue: raw) ?? .annual
    }
}

/// Kurulumun bütçe adımı (sunucu).
struct BudgetStart: Codable, Equatable, Sendable {
    /// Geçmişin son en çok 3 ayının ortalama gideri, taban para biriminin adımına yuvarlanmış (TRY 100, USD 10); geçmiş
    /// yoksa nil.
    var averageExpense: Decimal?
    /// Ortalamaya giren ay sayısı (en çok 3).
    var averageMonths = 0
    /// Önerilen toplam: kategori bütçelerinin toplamı (tam lira); bütçe yoksa 0.
    var suggestedTotal: Decimal = 0
    /// Seçenekler, küçükten büyüğe (önerinin altındaki iki hazır tutar adımı katı, TRY 5.000 ve USD 500, ve önerinin kendisi).
    var presets: [DecimalText] = []
}

struct TransactionExtra: Codable, Equatable, Sendable {
    var id: UUID
    /// Taksitli harekette toplam tutar (tutar × taksit sayısı).
    var installmentTotalAmount: Decimal?
}

// MARK: - Özet

struct Dashboard: Codable, Equatable, Sendable {
    var netWorth = NetWorth()
    /// Bu ay.
    var month = MonthOverview()
    /// Bu ayın bütçesi (en önemli uyarı `topAlert`'te).
    var budget = BudgetOverview()
    /// 30 gün içinde ödemesi olan borçlar, tarihe göre.
    var upcomingPayments: [UpcomingPayment] = []
    /// Bugünün hareketleri, yeniden eskiye.
    var todayTransactionIDs: [UUID] = []
    /// Bugünün gelir − gideri (transferler 0).
    var todayTotal: Decimal = 0
    var unreadNotificationCount = 0
}

struct NetWorth: Codable, Equatable, Sendable {
    /// Varlıklar − borçlar.
    var value: Decimal = 0
    var assets: Decimal = 0
    var liabilities: Decimal = 0
    /// Geçen ay sonuna göre değişim.
    var changeThisMonth: Decimal = 0
}

/// Bir ayın gelir ve gideri.
struct MonthOverview: Codable, Equatable, Sendable {
    var month: Date?
    var income: Decimal = 0
    var expense: Decimal = 0
    /// Gelir − gider.
    var net: Decimal = 0
    /// Net / gelir; gelir yoksa nil.
    var savingsRate: Double?
    /// Önceki aya göre gider değişimi (−0,068 = %6,8 az); önceki ay gideri yoksa 0.
    var expenseChange: Double = 0
    var netWorth: Decimal = 0
}

/// Bir gider kategorisinin ay içindeki tutarı.
struct CategorySpend: Codable, Equatable, Sendable {
    var category: Category
    var amount: Decimal
    /// Önceki aydaki gider.
    var previousAmount: Decimal
    /// Önceki aya göre değişim; önceki ay 0 ise nil.
    var change: Double?
    /// Ayın toplam giderindeki payı (0…1).
    var share: Double
}

// MARK: - Bütçe

struct BudgetOverview: Codable, Equatable, Sendable {
    var month: Date?
    /// Bütçe sırasıyla.
    var lines: [BudgetLine] = []
    var limitTotal: Decimal = 0
    /// Yalnızca bütçesi olan kategorilerin gideri.
    var spentTotal: Decimal = 0
    /// Limit − harcama; aşımda eksi.
    var remaining: Decimal = 0
    var progress: Double = 0
    /// Toplam halkanın durumu.
    var state: BudgetState = .normal
    var daysLeft = 0
    var topAlert = BudgetAlert()
    /// Asistan önerisi (son ayların ortalaması bütçenin üstündeyse).
    var suggestion: BudgetSuggestion?
}

struct BudgetLine: Codable, Equatable, Sendable {
    var budgetID: UUID
    var category: Category
    var limit: Decimal
    var spent: Decimal
    /// Limit − harcama; aşımda eksi.
    var remaining: Decimal
    /// Harcama / limit (tam oran).
    var progress: Double
    var usedPercent: Int
    var state: BudgetState
    var isFixed: Bool
    /// Aşılan bütçede önerilen yeni limit (harcama, taban para biriminin aşım adımına yukarı: TRY 250, USD 25).
    var suggestedLimit: Decimal?
}

struct BudgetAlert: Codable, Equatable, Sendable {
    var over: BudgetLine?
    var warning: BudgetLine?
}

struct BudgetSuggestion: Codable, Equatable, Sendable {
    var category: Category
    /// Ortalamaya giren ay sayısı (1–3).
    var months: Int
    var average: Decimal
    var limit: Decimal
    var suggestedLimit: Decimal
}

// MARK: - Yaklaşan ödemeler ve vade

/// Son ödeme rozetinin tonu (sunucunun penceresiyle; spec/due-badges.json).
enum DueTone: String, Codable, Sendable {
    case neutral, warning, negative
}

struct UpcomingPayment: Codable, Equatable, Hashable, Identifiable, Sendable {
    var id: UUID { accountID }
    var accountID: UUID
    var title: String
    var institution: String
    var kind: AccountKind
    var amount: Decimal
    var date: Date
    /// Bugünden son güne kalan takvim günü (0 = bugün).
    var daysLeft: Int
    /// 7 gün ve daha yakın.
    var isSoon: Bool
}

// MARK: - Hedefler

struct GoalsOverview: Codable, Equatable, Sendable {
    /// Hedefler sırasıyla.
    var items: [GoalStatus] = []
    /// Tamamlanmamış hedeflerin birikimi.
    var totalSaved: Decimal = 0
    var savedThisMonth: Decimal = 0
    var activeCount = 0
    var completedCount = 0
    /// Tamamlanmamış hedeflerden ilerlemesi en yüksek olan.
    var nextGoalID: UUID?
    /// Yeni hedef açılabilir mi (sunucu): Premium'da her zaman, ücretsiz planda tamamlanmamış hedef sınırın (1) altındaysa.
    /// Eski sunucu göndermez: açık sayılır (`allowsNewGoal`).
    var canAddGoal: Bool?

    /// Yeni hedef açılabilir mi (alan yoksa açık).
    var allowsNewGoal: Bool { canAddGoal != false }
}

struct GoalStatus: Codable, Equatable, Sendable {
    var goalID: UUID
    /// 0…1
    var progress: Double
    var progressPercent: Int
    /// Hedefe kalan (≥ 0).
    var remaining: Decimal
    var savedThisMonth: Decimal
    var isCompleted: Bool
    /// Tarihe kalan tam ay; tarih yoksa ya da tamamlandıysa nil.
    var monthsLeft: Int?
    /// Tarihe kadar ayda gereken; tarih yoksa ya da tamamlandıysa nil.
    var monthlyNeeded: Decimal?
    var deadlinePassed: Bool
}

// MARK: - Borçlar

struct DebtsOverview: Codable, Equatable, Sendable {
    /// Plandaki ödeme sırasıyla açık borçlar, sonra kalan açıklar, kapananlar, en sonda arşivdekiler.
    var items: [DebtStatus] = []
    var liabilitiesTotal: Decimal = 0
    var originalTotal: Decimal = 0
    var paidRatio: Double = 0
    /// Açık borçların asgari ödemeleri toplamı.
    var minimumTotal: Decimal = 0
    /// Aylık borç bütçesi adımlayıcısının sınırları.
    var budgetMin: Decimal = 500
    var budgetMax: Decimal = 100_000
    var budgetStep: Decimal = 500
    var closedCount = 0
    /// Birden çok borcun planı Premium kapısında (sunucu: ücretsiz planda plana 2+ borç giriyor). Kilitliyken plan,
    /// avalanche ve snowball nil, borçlarda plan alanları boş; borç listesi açık. Eski sunucu göndermez: açık sayılır.
    var planLocked: Bool?
    /// Kayıtlı yöntem ve aylık bütçeyle plan; aynı bütçeyle iki yöntem. Plan kilitliyse nil.
    var plan: DebtPlan?
    var avalanche: DebtPlan?
    var snowball: DebtPlan?
    /// Kartopu faizi − çığ faizi.
    var interestDifference: Decimal = 0
    /// Kartopunda çığdan önce kapanan ilk borç ("hızlı kazanım").
    var quickWinAccountID: UUID?

    /// Plan Premium kapısında mı (alan yoksa açık).
    var isPlanLocked: Bool { planLocked == true }
}

struct DebtStatus: Codable, Equatable, Sendable {
    var accountID: UUID
    var isClosed: Bool
    /// max(bakiye, 0)
    var owed: Decimal
    /// Başlangıç borcuna göre ödenen (0…1); başlangıç yoksa nil.
    var paidRatio: Double?
    /// Kart kullanımı (0…1) ve kullanılabilir limit.
    var cardUtilization: Double?
    var cardAvailable: Decimal?
    /// Bu ay işleyecek faiz.
    var monthlyInterest: Decimal
    var installmentsLeft: Int?
    /// Son ödeme tarihine kalan gün ve rozet tonu (30 gün penceresi).
    var dueDaysLeft: Int?
    var dueTone: DueTone?
    /// Kayıtlı plana göre bu ay ödenecek (planın ilk ayı).
    var plannedThisMonth: Decimal
    /// Planda kapanış ayı (1 = önümüzdeki ay) ve tarihi; kapanmıyorsa nil.
    var payoffMonth: Int?
    var payoffDate: Date?
    /// Kayıtlı plandaki kapanış sırası (1'den).
    var order: Int?
    /// Kredi: sıradaki taksitler (en çok 6).
    var nextInstallments: [Installment] = []
    /// Kart: bu ayın ekstresi.
    var statement: CardStatement?
    /// Bu borca yapılan son ödeme ve kapandıysa kapanan tutar.
    var lastPaymentAmount: Decimal?
    var closedAmount: Decimal?
}

struct Installment: Codable, Equatable, Sendable {
    var number: Int
    var date: Date
    var amount: Decimal
    var daysLeft: Int
}

struct CardStatement: Codable, Equatable, Sendable {
    /// Bu ayın kesim tarihi.
    var cutDate: Date
    var isCut: Bool
    var amount: Decimal
}

/// Borç planı simülasyonu (sunucu; tavsiye değildir).
struct DebtPlan: Codable, Equatable, Sendable {
    var strategy: PayoffStrategy
    var monthlyBudget: Decimal
    var months: Int
    var debtFreeDate: Date
    var totalInterest: Decimal
    /// Bütçe asgari ödemelere yetmiyorsa false.
    var isFeasible: Bool
    /// Kapanış sırası (ilk kapanan önce).
    var order: [UUID]
    var payoffs: [DebtPayoff]
    var firstMonthPayments: [DebtAmount]
    /// Ay ay birikimli faiz (0. eleman = başlangıç) ve kalan toplam borç.
    var cumulativeInterest: [DecimalText]
    var totalBalance: [DecimalText]
}

struct DebtPayoff: Codable, Equatable, Sendable {
    var accountID: UUID
    /// 1 = önümüzdeki ay.
    var month: Int
    var date: Date
}

struct DebtAmount: Codable, Equatable, Sendable {
    var accountID: UUID
    var amount: Decimal
}

/// Borç planı isteği (`debtPlan` sorgusu): verilmeyen alan kayıtlı değerdir.
struct DebtPlanRequest: Sendable, Equatable {
    var strategy: PayoffStrategy?
    var monthlyBudget: Decimal?
    /// Kayıtlı bütçeye eklenecek aylık tutar.
    var extraMonthly: Decimal?
}

// MARK: - Hesaplar

struct AccountStat: Codable, Equatable, Sendable {
    var accountID: UUID
    /// Bu ay giren (gelir + gelen transfer) ve çıkan (gider + giden transfer).
    var monthIn: Decimal
    var monthOut: Decimal
    /// Yatırım: ay başı değeri ve bu ayki değişim tutarı.
    var monthStartValue: Decimal?
    var monthChange: Decimal?
    /// Borç: son ödemeye kalan gün ve rozet tonu (30 gün penceresi).
    var dueDaysLeft: Int?
    var dueTone: DueTone?
    /// Varlık hesabının varlıklar toplamındaki payı (0…1).
    var assetShare: Double?
}

struct AccountGroup: Codable, Equatable, Sendable {
    /// Grubun ilk türü (kimlik): bank, cash, investment, creditCard (kart ve kredi), person.
    var kind: AccountKind
    var kinds: [AccountKind]
    var accountIDs: [UUID]
    var total: Decimal
    var isLiability: Bool
}

// MARK: - Tekrarlayanlar

struct RecurringOverview: Codable, Equatable, Sendable {
    /// Duraklatılmamış giderlerin aylık toplamı.
    var monthlyTotal: Decimal = 0
    /// Bu ayki gelire yüzdesi; gelir yoksa nil.
    var incomeSharePercent: Int?
    var activeCount = 0
    /// Bu ay ödenenlerin planlanan tutarları.
    var paidTotal: Decimal = 0
    var items: [RecurringStatus] = []
}

enum RecurringState: String, Codable, Sendable {
    case paid, upcoming, paused
}

struct RecurringStatus: Codable, Equatable, Sendable {
    var recurringID: UUID
    var state: RecurringState
    /// Bu ay eşleşen en son hareket.
    var paidTransactionID: UUID?
    var daysLeft: Int
    /// 7 gün penceresiyle ton.
    var dueTone: DueTone
    var priceChange: PriceChange?
}

struct PriceChange: Codable, Equatable, Sendable {
    var previousAmount: Decimal
    var newAmount: Decimal
    var difference: Decimal
    var yearlyDifference: Decimal
}

// MARK: - Rapor

/// Rapor dönemi (Hafta = son 7 gün, Ay = bu ay, Yıl = bu yıl).
struct Report: Codable, Equatable, Sendable {
    var from: Date?
    var to: Date?
    var income: Decimal = 0
    var expense: Decimal = 0
    var net: Decimal = 0
    var savingsRate: Double?
    /// Hafta: 7 gün; Ay: önceki en çok 5 ay ve bu ay; Yıl: bu yılın ayları. Sonuncusu `isCurrent`.
    var bars: [ReportBar] = []
    /// "Diğer" hariç en büyük 4 kategori, sonra kalanların toplamı (kategorisi nil).
    var categories: [ReportSlice] = []
    var categoryTotal: Decimal = 0
    /// "main" (bu dönem) ve "alt" (karşılaştırma).
    var series: [ReportSeries] = []
    /// x ekseninin son değeri.
    var xMax = 2
    var merchants: [ReportMerchant] = []

    init() {}
}

struct ReportBar: Codable, Equatable, Sendable {
    /// Gün (hafta) ya da ay başı.
    var key: Date
    var income: Decimal
    var expense: Decimal
    var isCurrent: Bool
}

struct ReportSlice: Codable, Equatable, Sendable {
    /// nil = kalanların toplamı ("Diğer").
    var category: Category?
    var amount: Decimal
    /// amount / categoryTotal
    var share: Double
}

struct ReportSeries: Codable, Equatable, Sendable {
    var id: String
    var points: [ReportPoint]
}

struct ReportPoint: Codable, Equatable, Sendable {
    /// 1'den başlar.
    var x: Int
    var key: Date?
    var value: Decimal
}

struct ReportMerchant: Codable, Equatable, Sendable {
    var title: String
    var category: Category
    var count: Int
    var total: Decimal
    var latestTransactionID: UUID
}

// MARK: - Hareket toplamları

struct DayTotal: Codable, Equatable, Sendable {
    /// Günün başı.
    var day: Date
    /// Gelir − gider (transferler 0).
    var total: Decimal
    var count: Int
}

struct TransactionTotals: Codable, Equatable, Sendable {
    var count: Int
    /// Gelir − gider (transferler 0).
    var total: Decimal
    var income: Decimal
    var expense: Decimal
    /// Günlere göre, yeniden eskiye.
    var days: [DayTotal]
}

// MARK: - Önizlemeler

/// Formlarda yazarken sunucunun hesapladığı önizlemeler ve süzülmüş listelerin toplamı (hiçbir şey yazmaz).
enum FinancePreviewRequest: Sendable, Equatable {
    /// Hareket formu: taksit tutarı, TL karşılığı, kart ekstresinin ayı.
    case transaction(kind: TransactionKind, amount: Decimal, accountID: UUID?, date: Date, installments: Int, currency: String)
    /// Borç ödemesi: kalan borç ve kaynak hesapta kalan.
    case payment(debtID: UUID, amount: Decimal, fromAccountID: UUID?)
    /// Yeni hedef: ay sayısı ve ayda gereken.
    case goal(target: Decimal, deadline: Date?)
    /// Ekrandaki hareketlerin toplamı ve gün toplamları.
    case transactionTotals(ids: [UUID])
}

enum FinancePreview: Sendable, Equatable {
    case transaction(TransactionPreview)
    case payment(PaymentPreview)
    case goal(GoalPreview)
    case transactionTotals(TransactionTotals)
}

struct TransactionPreview: Codable, Equatable, Sendable {
    /// Geçerli taksit sayısı (kart gideri değilse 1).
    var installments: Int
    /// Taksit başına tutar.
    var installmentAmount: Decimal
    /// TRY dışında taksit başına TL karşılığı ve kullanılan kur.
    var approxTRY: Decimal?
    var fxRate: Decimal?
    /// Kart harcamasının gireceği ekstre ayı.
    var statementMonth: Date?
}

struct PaymentPreview: Codable, Equatable, Sendable {
    /// Ödeme sonrası kalan borç.
    var debtRemaining: Decimal
    var closesDebt: Bool
    /// Kaynak hesabın ödeme sonrası bakiyesi.
    var sourceRemaining: Decimal?
    var insufficientFunds: Bool
}

struct GoalPreview: Codable, Equatable, Sendable {
    var months: Int?
    var monthlyNeeded: Decimal?
}

// MARK: - Örnek veri

/// Örnek veri modunun dosyası (spec/mock-view.json): görünüm ve örnek ekranların önizleme sonuçları.
struct DemoFile: Decodable, Sendable {
    struct PaymentCase: Decodable, Sendable {
        var debtID: UUID
        var amount: Decimal
        var fromAccountID: UUID?
        var result: PaymentPreview
    }

    struct TransactionInputCase: Decodable, Sendable {
        var kind: TransactionKind
        var amount: Decimal
        var accountID: UUID?
        var date: Date
        var installments: Int?
        var currency: String?
    }

    struct TransactionCase: Decodable, Sendable {
        var input: TransactionInputCase
        var result: TransactionPreview
    }

    /// Borç planı simülasyonu (asistanın "ayda X fazla" kartı); verilmeyen girdi kayıtlı plandakidir.
    struct DebtPlanCase: Decodable, Sendable {
        var strategy: PayoffStrategy?
        var monthlyBudget: Decimal?
        var extraMonthly: Decimal?
        var result: DebtPlan
    }

    struct Previews: Decodable, Sendable {
        var payment: [PaymentCase]?
        var transaction: [TransactionCase]?
        var debtPlan: [DebtPlanCase]?
    }

    var financeView: FinanceView
    var previews: Previews?
}

extension FinanceView {
    /// Örnek veri modunun dosyası: sunucunun setin verisinden 26 Eylül 2026 için hesapladığı görünüm (`DemoMarket`:
    /// spec/mock-view.json, mock-view.us.json, mock-view.ca.json; paketteki kopyaları `DemoData/`). Telefonda hiçbir
    /// değer hesaplanmaz; dosya okunamazsa nil.
    static let demoFile: DemoFile? = demoFile(for: .current)

    /// Verilen pazarın örnek dosyası (testler ve önizlemeler için; uygulama `demoFile`'ı kullanır).
    static func demoFile(for market: DemoMarket) -> DemoFile? {
        #if SWIFT_PACKAGE
        let bundle = Bundle.module
        #else
        let bundle = Bundle.main
        #endif
        guard let url = bundle.url(forResource: market.resourceName, withExtension: "json"),
              let data = try? Data(contentsOf: url) else { return nil }
        return try? JSONDecoder().decode(DemoFile.self, from: data)
    }

    /// Örnek veri modunun görünümü.
    static var demo: FinanceView? { demoFile?.financeView }
}

extension DemoFile {
    /// Örnek ekranın önizlemesi (dosyada kayıtlıysa). Hareket önizlemesi aynı gün için eşleşir (saat fark etmez).
    func preview(for request: FinancePreviewRequest) -> FinancePreview? {
        switch request {
        case let .payment(debtID, amount, fromAccountID):
            return previews?.payment?
                .first { $0.debtID == debtID && $0.amount == amount && $0.fromAccountID == fromAccountID }
                .map { .payment($0.result) }
        case let .transaction(kind, amount, accountID, date, installments, currency):
            return previews?.transaction?
                .first {
                    $0.input.kind == kind && $0.input.amount == amount && $0.input.accountID == accountID
                        && ($0.input.installments ?? 1) == installments && ($0.input.currency ?? Fmt.defaultCurrency) == currency
                        && AppClock.calendar.isDate($0.input.date, inSameDayAs: date)
                }
                .map { .transaction($0.result) }
        case .goal, .transactionTotals:
            return nil
        }
    }

    /// Örnek ekranın borç planı simülasyonu (dosyada kayıtlıysa).
    func debtPlan(for request: DebtPlanRequest) -> DebtPlan? {
        previews?.debtPlan?.first {
            $0.strategy == request.strategy && $0.monthlyBudget == request.monthlyBudget
                && $0.extraMonthly == request.extraMonthly
        }?.result
    }
}

// MARK: - Kablo yardımcıları

/// Dizideki tutar: ondalık metin ("12.50"). Dizilerde modülün Decimal çözümü devreye girmediği için ayrı tür.
struct DecimalText: Codable, Equatable, Hashable, Sendable {
    var value: Decimal

    init(_ value: Decimal) { self.value = value }

    init(from decoder: any Decoder) throws {
        let container = try decoder.singleValueContainer()
        if let text = try? container.decode(String.self) {
            guard let value = WireFormat.decimal(from: text) else {
                throw DecodingError.dataCorruptedError(in: container, debugDescription: "Ondalık metin bekleniyordu: \(text)")
            }
            self.value = value
        } else {
            value = try container.decode(Decimal.self)
        }
    }

    func encode(to encoder: any Encoder) throws {
        var container = encoder.singleValueContainer()
        try container.encode(WireFormat.decimalString(value))
    }
}
