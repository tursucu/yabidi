import Foundation

// Kullanıcı eylemleri: her biri sunucuda tek bir işlem mutasyonudur ve sunucunun yeniden hesapladığı görünümü
// (`FinanceView`) döndürür (api/graph/schema/finance_views.graphqls, docs/decisions/server-calculations.md). Girdiler
// yalnızca kullanıcının yazdıklarıdır; bakiye, asgari ödeme, taksit tutarı, döviz karşılığı, tamamlanma gibi türetilen
// değerleri sunucu hesaplar. Yeni kayıt açan işlemler istemcinin ürettiği kimliği taşır: ağ hatasında aynı işlem tekrar
// gönderilebilir (sunucu aynı kimliği ikinci kez yazmaz). "Geri al" da bir işlemdir (silme, geri koyma).

/// Sunucuya giden işlem.
enum FinanceOperation: Sendable, Equatable {
    // Hareketler
    case addTransaction(TransactionForm)
    /// Asistan onay kartı: birden çok hareket tek işlemde.
    case addTransactions([TransactionForm])
    case updateTransaction(TransactionForm)
    case deleteTransaction(UUID)
    case deleteTransactions([UUID])
    /// Silinen ya da değiştirilen hareketi aynen geri koyar ("Geri al").
    case restoreTransaction(Transaction)
    /// İlk parça orijinal hareketi günceller, diğerleri yeni hareket olur.
    case splitTransaction(id: UUID, parts: [SplitPart])
    /// Bölmeyi geri alır: yeni parçalar silinir, hareket eski hâline döner.
    case revertSplit(original: Transaction, partIDs: [UUID])
    /// Bugünün tarihiyle kopya.
    case duplicateTransaction(id: UUID, newID: UUID)
    case setTransactionCategory(id: UUID, category: Category)
    /// "Kontrol et" rozeti kalkar.
    case markTransactionReviewed(UUID)
    /// Asistanın okuduğu fiş kayıtlı harekete bağlanır.
    case setReceiptMatched(id: UUID, matched: Bool)
    /// Tekrarlayan yapar ya da kaldırır; sunucu tekrarlayan ödemeyi `recurringID` ile açar ya da siler.
    case setTransactionRecurring(id: UUID, isRecurring: Bool, recurringID: UUID?)

    // Hesaplar
    case addAccount(AccountForm)
    case updateAccount(AccountForm)
    /// Hesabı düzenlemeden önceki hâline koyar ("Geri al").
    case restoreAccount(Account)
    /// Yalnızca hareketi olmayan hesap (eklemeyi geri alma).
    case deleteAccount(UUID)
    case setAccountArchived(id: UUID, archived: Bool)
    /// Bakiye düzeltme, nakit güncelleme, yatırım değeri; fark hareket olarak eklenmez.
    case adjustBalance(id: UUID, balance: Decimal)
    case reconnectAccount(UUID)

    // Bütçe
    case setBudget(category: Category, limit: Decimal)
    case deleteBudget(Category)
    /// Hiç bütçe yokken toplamı kategorilere böler.
    case createDefaultBudgets(total: Decimal)
    /// Var olan bütçeleri yeni toplama göre yeniden dağıtır (sabitler korunur).
    case rescaleBudgets(total: Decimal)

    // Hedefler
    case addGoal(GoalForm)
    case deleteGoal(UUID)
    case addMoneyToGoal(goalID: UUID, contributionID: UUID, amount: Decimal)
    /// Hedefe eklenen parayı geri alır ("Geri al").
    case removeGoalContribution(goalID: UUID, contributionID: UUID)

    // Borçlar
    case recordDebtPayment(DebtPaymentForm)
    /// Borç planı ayarı: verilen alanlar yazılır.
    case setDebtPlan(strategy: PayoffStrategy?, monthlyBudget: Decimal?)

    // Tekrarlayan ödemeler
    case deleteRecurring(UUID)
    /// Silinen tekrarlayan ödemeyi aynen geri koyar ("Geri al").
    case restoreRecurring(RecurringPayment)

    // Bildirimler ve profil
    case markNotificationRead(UUID)
    case markAllNotificationsRead
    case updateProfile(ProfileChange)

    /// Günlükler için mutasyon adı.
    var name: String {
        switch self {
        case .addTransaction: "addTransaction"
        case .addTransactions: "addTransactions"
        case .updateTransaction: "updateTransaction"
        case .deleteTransaction: "deleteTransaction"
        case .deleteTransactions: "deleteTransactions"
        case .restoreTransaction: "restoreTransaction"
        case .splitTransaction: "splitTransaction"
        case .revertSplit: "revertSplit"
        case .duplicateTransaction: "duplicateTransaction"
        case .setTransactionCategory: "setTransactionCategory"
        case .markTransactionReviewed: "markTransactionReviewed"
        case .setReceiptMatched: "setReceiptMatched"
        case .setTransactionRecurring: "setTransactionRecurring"
        case .addAccount: "addAccount"
        case .updateAccount: "updateAccount"
        case .restoreAccount: "restoreAccount"
        case .deleteAccount: "deleteAccount"
        case .setAccountArchived: "setAccountArchived"
        case .adjustBalance: "adjustBalance"
        case .reconnectAccount: "reconnectAccount"
        case .setBudget: "setBudget"
        case .deleteBudget: "deleteBudget"
        case .createDefaultBudgets: "createDefaultBudgets"
        case .rescaleBudgets: "rescaleBudgets"
        case .addGoal: "addGoal"
        case .deleteGoal: "deleteGoal"
        case .addMoneyToGoal: "addMoneyToGoal"
        case .removeGoalContribution: "removeGoalContribution"
        case .recordDebtPayment: "recordDebtPayment"
        case .setDebtPlan: "setDebtStrategy"
        case .deleteRecurring: "deleteRecurring"
        case .restoreRecurring: "restoreRecurring"
        case .markNotificationRead: "markNotificationRead"
        case .markAllNotificationsRead: "markAllNotificationsRead"
        case .updateProfile: "updateProfile"
        }
    }
}

/// Hareket formu (GraphQL `TransactionFormInput`): kullanıcının yazdıkları. Taksitli kart giderinde `amount` toplam
/// tutardır; taksit tutarını, döviz karşılığını, boş başlığı ve tekrarlayan bağlantısını sunucu kurar.
struct TransactionForm: Codable, Sendable, Equatable {
    var id: UUID
    var title: String
    var amount: Decimal
    var kind: TransactionKind
    /// Giderde zorunlu; gelirde ve transferde sunucu yazar.
    var category: Category?
    var accountID: UUID?
    var toAccountID: UUID?
    var date: Date
    var note: String?
    var source: TransactionSource?
    var isRecurring: Bool?
    /// Açılacak tekrarlayan ödemenin kimliği ("Geri al" onu siler).
    var recurringID: UUID?
    /// Açılacak serinin sıklığı (boşsa aylık); tarihleri sunucu hesaplar.
    var recurrenceFrequency: RecurrenceFrequency?
    /// Taksit sayısı (yalnızca kart gideri).
    var installments: Int?
    /// Ekstre ya da asistan satırındaki taksit (ör. 3/6): verilirse `amount` taksit tutarıdır.
    var installmentCurrent: Int?
    var installmentTotal: Int?
    var currency: String?
}

/// Bölme parçası: ilk parça bölünen hareketin kimliğidir, diğerleri istemcide üretilir.
struct SplitPart: Codable, Sendable, Equatable {
    var id: UUID
    var category: Category
    var amount: Decimal
}

/// Hesap formu (GraphQL `AccountFormInput`): kullanıcının yazdıkları. Kartın asgari tutarı, son ödeme tarihi, başlangıç
/// borcu ve kredinin toplam taksit sayısı sunucuda türetilir.
struct AccountForm: Codable, Sendable, Equatable {
    var id: UUID
    var kind: AccountKind
    var name: String
    var institution: String?
    var lastFour: String?
    /// Varlıkta bakiye, borçta kalan borç (pozitif).
    var balance: Decimal
    var currency: String?
    /// Yatırımda açıklama; kişide ödeme notu.
    var note: String?
    var cardLimit: Decimal?
    var statementDay: Int?
    /// Kart son ödeme günü ya da kredi taksit günü (ayın günü).
    var dueDay: Int?
    var monthlyInterestPercent: Decimal?
    /// Yıllık faiz (APR); verilirse aylık oranı sunucu hesaplar (÷ 12). `monthlyInterestPercent` ile birlikte gönderilmez.
    var annualInterestPercent: Decimal?
    var minimumPaymentPercent: Decimal?
    var remainingInstallments: Int?
    var installmentAmount: Decimal?
}

/// Hedef formu (GraphQL `GoalFormInput`).
struct GoalForm: Codable, Sendable, Equatable {
    var id: UUID
    var name: String
    var symbol: String
    var target: Decimal
    var deadline: Date?
    var accountID: UUID?
}

/// Borca ödeme (GraphQL `DebtPaymentInput`); `id` ödeme hareketinin kimliğidir ("Geri al" onu siler).
struct DebtPaymentForm: Codable, Sendable, Equatable {
    var id: UUID
    var debtID: UUID
    var amount: Decimal
    var fromAccountID: UUID?
    var date: Date?
}

/// Profilde yalnızca verilen alanlar değişir (GraphQL `ProfileUpdateInput`).
struct ProfileChange: Codable, Sendable, Equatable {
    var userName: String?
    var onboarded: Bool?
    var amountsHidden: Bool?
    var baseCurrency: String?
    var notifyPayments: Bool?
    var paymentReminderDays: Int?
    var notifyBudget: Bool?
    var notifyWeekly: Bool?
    var timeZone: String?
    /// ISO 3166-1 alfa-2 ("US").
    var country: String?
    /// BCP 47 ("en-US").
    var locale: String?
}

/// Sunucu işlemlerini yapan taraf: gerçek modda `FinanceSync` (GraphQL). Örnek veri modunda yoktur; görünüm önceden
/// hesaplanmış dosyadan gelir ve değişiklik kaydedilmez (`FinanceOperationError.demoReadOnly`).
@MainActor
protocol FinanceBackend: AnyObject {
    /// Eylemi yapar, yeniden hesaplanan görünümü döndürür.
    func perform(_ operation: FinanceOperation) async throws -> FinanceView
    /// Borç planı simülasyonu; görünümü değiştirmez.
    func debtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan
    /// Form önizlemesi ya da süzülmüş liste toplamı; görünümü değiştirmez.
    func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview
}
