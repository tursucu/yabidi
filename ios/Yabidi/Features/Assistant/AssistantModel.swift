import SwiftUI
import Observation
import UIKit

// MARK: - Sohbet öğeleri

/// Sohbetteki tek öğe (balon, çip satırı ya da AI kartı). Sohbet yalnızca bellektedir; telefona yazılmaz.
struct AsstMessage: Identifiable {
    let id = UUID()
    var date: Date = AppClock.now
    var body: AsstBody
    /// Cevap metni akarken: yarım tutar belirteci gösterilmez, açık kalan kalın işaret kapatılır.
    var streaming = false
    /// Sunucunun bu cevabı kaydettiği sohbet ve mesaj ("Bildir" için); yerel cevaplarda nil.
    var reference: AsstReference?
}

struct AsstReference: Equatable {
    var conversationID: String?
    var messageID: String?
}

enum AsstBody {
    /// "Merhaba Ayşe. Bugün ne yapmak istersin?" — ad mağazadan canlı okunur.
    case greeting
    /// Sohbetin başındaki tek seferlik yasal not.
    case legal
    /// "Simülasyondur, tavsiye değildir." (borç ve hedef projeksiyonlarının yanında).
    case simulationNote
    case userText(String)
    case userPhoto(AsstPhoto)
    case userFile(AsstFile)
    /// Asistan balonu. `**kalın**` ve `- madde` destekler; tutarlar `AsstText.money` belirteciyle gelir.
    case text(String)
    case chips(AsstChipSet)
    case limit(AsstLimit)
    case card(AsstCard)
    /// Kısa bilgi satırı (ör. sunucuya ulaşılamadı, cevabı cihazdaki asistan verdi).
    case notice(String)
    /// Cevap alınamadı ya da yarıda kesildi; "Tekrar dene" aynı mesajı yeniden gönderir.
    case failure(AsstFailure)
}

struct AsstPhoto {
    enum Kind { case receipt, document }
    var image: UIImage?
    var kind: Kind = .receipt
    var isBlurry = false
}

struct AsstFile {
    var name: String
    var detail: String
}

struct AsstFailure {
    var message: String
    /// Yeniden gönderilecek kullanıcı mesajı; nil ise tekrar denenemez.
    var retryText: String?
    var retried = false
}

struct AsstChipSet {
    var chips: [AsstChip]
    /// Açılış çipleri kalıcıdır; soru çipleri kullanılınca kaybolur.
    var persistent = false
    var used = false
}

struct AsstChip: Identifiable, Hashable {
    let id = UUID()
    var title: String
    var systemImage: String? = "sparkles"
    var action: AsstChipAction = .send(nil)
}

enum AsstChipAction: Hashable {
    /// Metni (yoksa çip başlığını) kullanıcı mesajı olarak gönderir.
    case send(String?)
    /// Hazır soru: metni kullanıcı mesajı olarak gider, cihazdaki asistan niyetinden cevaplar (dilden bağımsız).
    case ask(AsstQuestion)
    case addTransaction
    case camera
    case statementDemo
    case updateBalance(account: UUID, amount: Decimal)
    case keepBalance
    case openPayment(UUID)
    case openAddMoney(UUID)
    case openDebtDetail(UUID)
    case openDebts
    case openGoals
    case openAccounts
    /// Asistanın önerdiği ekran (`open_screen`).
    case openScreen(AsstScreen)

    /// Asistana iş gönderen (kotadan düşen) eylemler.
    var needsQuota: Bool {
        switch self {
        case .send, .ask, .camera, .statementDemo: true
        default: false
        }
    }

    /// Kullanıcı adına cevap yazan (bir kez kullanılan) eylemler.
    var answers: Bool {
        switch self {
        case .send, .ask, .updateBalance, .keepBalance: true
        default: false
        }
    }
}

/// Asistanın hazır soruları (çipler). Metin arayüz dilindedir ve kullanıcı mesajı olarak gider (sunucudaki Claude
/// metni okur); niyet dilden bağımsızdır, böylece cihazdaki Türkçe asistan İngilizce arayüzde de çipi doğru cevaplar.
enum AsstQuestion: Hashable {
    case whereSpent
    case budget
    case debts
    case portfolio
    case goals
    /// "Borçlarıma 1.000 ₺ fazla ayırsam?" (tutar kullanıcının para biriminde: `AsstDebtExtras`)
    case extraForDebts(Decimal, currency: String)
    /// "Borçlarıma ayda 500 ₺ fazla ayırsam?" (simülasyon kartındaki "Başka tutar dene")
    case extraMonthlyForDebts(Decimal, currency: String)
    /// İlk çalıştırma çipi: asistanla hareket eklemeyi gösterir ("Kahve 85 ₺ ekle"; tutar kullanıcının para
    /// biriminde). Kurulumdaki örnek mesajdır: sunucu bir kez kotadan düşürmez (`intro`).
    case addCoffee(currency: String)

    /// İlk çalıştırma çipinin tutarı: para biriminde bir kahvenin yaklaşık fiyatı.
    static func coffeePrice(_ currency: String) -> Decimal {
        switch currency.uppercased() {
        case "TRY": 85
        case "USD", "CAD", "AUD": Decimal(string: "4.50") ?? 4
        case "EUR": Decimal(string: "3.50") ?? 3
        case "GBP": Decimal(string: "3.20") ?? 3
        default: 5
        }
    }

    /// Kurulumdaki örnek mesaj mı (kotadan bir kez düşmez).
    var isIntro: Bool {
        if case .addCoffee = self { return true }
        return false
    }

    var text: String {
        switch self {
        case .whereSpent: String(localized: .assistantChipWhereDidMyMoneyGo)
        case .budget: String(localized: .assistantChipHowIsMyBudget)
        case .debts: String(localized: .assistantChipHowAreMyDebts)
        case .portfolio: String(localized: .assistantChipPortfolioBreakdown)
        case .goals: String(localized: .assistantChipSavingsGoals)
        case .extraForDebts(let amount, let currency):
            String(localized: .assistantChipSimulateExtra(amount: Fmt.money(amount, currency: currency, decimals: false)))
        case .extraMonthlyForDebts(let amount, let currency):
            String(localized: .assistantChipExtraPerMonthMessage(amount: Fmt.money(amount, currency: currency, decimals: false)))
        case .addCoffee(let currency):
            String(localized: .assistantChipAddCoffee(amount: Self.coffeeAmountText(currency)))
        }
    }

    private static func coffeeAmountText(_ currency: String) -> String {
        let price = coffeePrice(currency)
        return Fmt.money(price, currency: currency.uppercased(), sign: .never, decimals: price != price.rounded(0))
    }

    var intent: AsstIntent {
        switch self {
        case .whereSpent: .summary
        case .budget: .budget
        case .debts: .debts
        case .portfolio: .portfolio
        case .goals: .goals
        case .extraForDebts(let amount, _), .extraMonthlyForDebts(let amount, _): .simulation(amount)
        case .addCoffee(let currency):
            .expenses([AsstParsedItem(title: String(localized: .launchIntroChatSampleTitle), amount: Self.coffeePrice(currency), kind: .expense,
                                      category: .food)], dayOffset: 0, hint: nil)
        }
    }

    /// Soru çipi; başlık verilmezse sorunun metni.
    func chip(title: String? = nil, systemImage: String? = "sparkles") -> AsstChip {
        AsstChip(title: title ?? text, systemImage: systemImage, action: .ask(self))
    }
}

/// `open_screen` aracının açabildiği ekranlar.
enum AsstScreen: Hashable {
    case home, transactions, addTransaction, scanReceipt, budget, goals, debts, accounts, report, recurring
    case notifications, settings, search
    case debtDetail(UUID), accountDetail(UUID)

    func title(store: AppStore) -> String {
        switch self {
        case .home: String(localized: .assistantScreenHome)
        case .transactions: String(localized: .assistantScreenTransactions)
        case .addTransaction: String(localized: .accountAddTransaction)
        case .scanReceipt: String(localized: .assistantChipScanReceipt)
        case .budget: String(localized: .assistantScreenBudget)
        case .goals: String(localized: .assistantChipGoToGoals)
        case .debts: String(localized: .assistantActionOpenPayoffPlan)
        case .accounts: String(localized: .assistantChipMyAccounts)
        case .report: String(localized: .assistantCardOpenReport)
        case .recurring: String(localized: .assistantScreenRecurring)
        case .notifications: String(localized: .assistantScreenNotifications)
        case .settings: String(localized: .assistantScreenSettings)
        case .search: String(localized: .assistantScreenSearch)
        case .debtDetail(let id), .accountDetail(let id): store.account(id)?.name ?? String(localized: .assistantChipMyAccounts)
        }
    }

    var systemImage: String {
        switch self {
        case .home: "chart.pie"
        case .transactions: "list.bullet.rectangle"
        case .addTransaction: "plus"
        case .scanReceipt: "camera"
        case .budget: "chart.bar"
        case .goals: "target"
        case .debts: "list.bullet"
        case .accounts: "wallet.bifold"
        case .report: "chart.bar"
        case .recurring: "arrow.triangle.2.circlepath"
        case .notifications: "bell"
        case .settings: "gearshape"
        case .search: "magnifyingglass"
        case .debtDetail: "creditcard"
        case .accountDetail: "building.columns"
        }
    }
}

/// "Yatırım tavsiyesi veremem" türü sınır mesajı.
struct AsstLimit {
    /// Sunucunun `limit` aracındaki konular.
    enum Topic: String { case stock, investment, loan, health, legal, tax, politics, other }
    var topic: Topic
    var chips: AsstChipSet
}

extension AsstLimit.Topic {
    /// Kartın başlığı (ne yapılamadığı).
    var title: String {
        switch self {
        case .stock, .investment: String(localized: .assistantLimitInvestmentTitle)
        case .loan: String(localized: .assistantLimitLoanTitle)
        case .health: String(localized: .assistantLimitHealthTitle)
        case .legal: String(localized: .assistantLimitLegalTitle)
        case .tax: String(localized: .assistantLimitTaxTitle)
        case .politics: String(localized: .assistantLimitPoliticsTitle)
        case .other: String(localized: .assistantLimitOtherTitle)
        }
    }

    var message: String {
        switch self {
        case .stock:
            String(localized: .assistantLimitStockMessage)
        case .investment:
            String(localized: .assistantLimitInvestmentMessage)
        case .loan:
            String(localized: .assistantLimitLoanMessage)
        case .health:
            String(localized: .assistantLimitHealthMessage)
        case .legal:
            String(localized: .assistantLimitLegalMessage)
        case .tax:
            String(localized: .assistantLimitTaxMessage)
        case .politics:
            String(localized: .assistantLimitPoliticsMessage)
        case .other:
            String(localized: .assistantLimitOtherMessage)
        }
    }
}

// MARK: - AI kartları

struct AsstCard {
    var kind: AsstCardKind
    var status: AsstCardStatus = .pending
    /// Sunucudaki araç çağrısı: kartla yapılan işlem (onay, vazgeç, geri al) bu kimlikle bildirilir. Yerel kartta nil.
    var toolUseID: String? = nil
}

enum AsstCardStatus: Equatable {
    case pending
    case saved([UUID])
    case matched(UUID)
    case cancelled
    case applied
    case dismissed
}

enum AsstCardKind {
    /// Açılıştaki "Eylül özeti" (rakamlar mağazadan canlı).
    case monthOverview
    /// "Bu ay nereye harcadım?" özeti (dört rakam, en büyük kategoriler, en fazla üç madde).
    case spendingSummary
    /// İskeletli "Fiş okunuyor" / "Ekstre okunuyor".
    case reading(AsstReading)
    case receiptError
    case confirm(AsstConfirm)
    case simulation(AsstSimulation)
    case suggestion(AsstSuggestion)
    /// Hedefe para ekleme onayı (`goal_deposit`).
    case goalDeposit(AsstGoalDeposit)
    /// Borç ödemesi onayı (`debt_payment`).
    case debtPayment(AsstDebtPayment)
    /// Kart ya da hesap bilgisi güncelleme onayı (`propose_account_update`).
    case accountUpdate(AsstAccountUpdate)
    /// Bütçe durumu (`show_budget`); kategori verilirse yalnızca o.
    case budgetOverview(Category?)
    /// Borçlar ve borç planı (`show_debts`).
    case debtsOverview
    /// Birikim hedefleri (`show_goals`); hedef verilirse o öne çıkar.
    case goalsOverview(UUID?)
    /// Varlık dağılımı (`show_portfolio`).
    case portfolio
    /// Kriz anında destek kaynakları (`show_support_resources`).
    case support(AsstSupportKind)
}

enum AsstReading { case receipt, statement }

/// Kaydedilmeyi bekleyen hareket önerisi.
struct AsstItem: Identifiable, Hashable {
    let id = UUID()
    var title: String
    var amount: Decimal
    var kind: TransactionKind = .expense
    var category: Category
    var accountID: UUID?
    var date: Date
    var installmentCurrent: Int?
    var installmentTotal: Int?
    /// Emin olunmayan satır: "Kontrol et" rozetiyle, seçilmemiş gelir.
    var needsReview = false
    var note: String?
    /// Tutarın para birimi (varsayılan: görünümün birimi; asistan kullanıcının taban para birimini verir).
    var currency = Fmt.defaultCurrency
    /// Taksitli kart alışverişi: `amount` toplamdır, taksit tutarını sunucu hesaplar.
    var installments: Int?

    var signedAmount: Decimal { kind == .income ? amount : -amount }
    var installmentText: String? {
        if let c = installmentCurrent, let t = installmentTotal { return String(localized: .assistantItemInstallment(installmentCurrent: c, installmentTotal: t)) }
        if let installments { return String(localized: .txAddInstallmentCountA11y(installments: installments)) }
        return nil
    }
}

struct AsstConfirm {
    enum Origin { case typed, receipt, statement }
    var origin: Origin
    var items: [AsstItem]
    var selected: Set<UUID>
    /// Çoklu onay (onay kutulu satırlar).
    var isMulti: Bool
    /// Fiş kayıtlı bir hareketle eşleşti ("Fiş eşleşti"): onayda yeni kayıt açılmaz.
    var matchedTransactionID: UUID?
    /// Seçilmeyen satırın nedeni (kartın altında).
    var reviewNote: String?
    /// Ekstredeki dönem borcu (onaydan sonra bakiye sorusu için).
    var statementDebt: Decimal?
    var statementAccountID: UUID?

    var selectedItems: [AsstItem] { items.filter { selected.contains($0.id) } }
}

/// "Ayda X fazla ödersen": kayıtlı plan ve ek ödemeli plan (ikisi de sunucunun borç planı).
struct AsstSimulation {
    var extra: Decimal
    var current: DebtPlan
    var proposed: DebtPlan
    var askedOther = false
}

/// Bütçe önerisi: kategorinin bu ayki durumu (sunucu) ve önerilen limit (aşımda sunucunun önerisi, istekte yazılan).
struct AsstSuggestion {
    enum Reason { case over, requested }
    var reason: Reason
    var category: Category
    var limit: Decimal
    var spent: Decimal
    /// Harcama / limit ve durum (sunucu); bütçe yoksa 0 ve normal.
    var progress: Double = 0
    var state: BudgetState = .normal
    var newLimit: Decimal
}

/// Hedefe para ekleme önerisi. `contributionID` "Geri al" için; geri alınınca yenisi üretilir.
struct AsstGoalDeposit {
    var goalID: UUID
    var amount: Decimal
    var contributionID = UUID()
}

/// Borç ödemesi önerisi. Tutar söylenmediyse ödeme ekranı açılır; `paymentID` ödeme hareketinin kimliğidir.
struct AsstDebtPayment {
    var debtID: UUID
    var amount: Decimal?
    var paymentID = UUID()
}

/// Kart ya da hesap bilgisi güncellemesi: yalnızca kullanıcının söylediği alanlar.
struct AsstAccountUpdate {
    var accountID: UUID
    var lastFour: String?
    var cardLimit: Decimal?
    var minimumPaymentPercent: Decimal?

    var hasChanges: Bool { lastFour != nil || cardLimit != nil || minimumPaymentPercent != nil }
}

/// Destek kaynağı türü (`show_support_resources`).
enum AsstSupportKind: String { case debt, gambling, selfharm }

// MARK: - Alt sayfalar ve tur özeti

/// Asistan ekranının alttan açılan sayfaları.
enum AsstSheet: Identifiable, Equatable {
    /// Yapay zeka onayı (ilk mesajdan önce).
    case consent
    /// Mikrofon ve konuşma tanıma izni ön ekranı; `voiceMode` sesli sohbetten geldi.
    case microphone(voiceMode: Bool)
    /// İzin kapalı: Ayarlar'a yönlendirme.
    case microphoneDenied
    /// Asistan dilinde telefondaki konuşma tanıma hazır değil: model indirme ya da dil değiştirme.
    case speechLanguage(AsstSpeechIssue)
    /// Asistan cevabını bildirme.
    case report(UUID)

    var id: String {
        switch self {
        case .consent: "consent"
        case .microphone(let voiceMode): "microphone-\(voiceMode)"
        case .microphoneDenied: "microphoneDenied"
        case .speechLanguage(let issue): "speechLanguage-\(issue.kind.rawValue)-\(issue.voiceMode)"
        case .report(let id): "report-\(id)"
        }
    }
}

/// Konuşma tanımanın asistan dilinde hazır olmaması: dil modeli bir kez indirilecek ya da bu telefonda o dilde tanıma
/// yok. Sayfa sonraki adımı söyler (indir ya da dili değiştir); kapanınca dinleme başlamaz, yazarak devam edilir.
struct AsstSpeechIssue: Equatable, Sendable {
    enum Kind: String, Sendable { case needsDownload, unsupported }

    var kind: Kind
    /// Sesli sohbetten mi (değilse dikte).
    var voiceMode: Bool
}

extension AsstSpeechIssue {
    /// Hazırsa nil.
    init?(_ availability: SpeechAvailability, voiceMode: Bool) {
        switch availability {
        case .ready: return nil
        case .needsDownload: kind = .needsDownload
        case .unsupported: kind = .unsupported
        }
        self.voiceMode = voiceMode
    }
}

/// Bir motor turunun sesli sohbete özeti.
struct AsstTurnSummary {
    /// Metin dışında söylenecek kısa notlar (sınır kartı, destek kaynağı, hata, yedek asistan, kota).
    var notes: [String]
    /// Bu turda onay bekleyen öneri kartları.
    var pendingProposals: [UUID]
    var quotaExceeded: Bool
    var failed: Bool
    /// Sunucu onayı bilmiyordu: onay sayfası açıldı (sesli sohbet duraklar).
    var consentRequired = false
}

/// Sohbetin turlarını izleyen (sesli sohbet): akan metin ve tur sonu.
protocol AssistantTurnObserver: AnyObject {
    /// Asistan balonunun metni değişti (akış seyreltilmiş parçalarla gelir); `messageID` balonun kimliği.
    func assistantDidUpdate(text: String, in messageID: UUID)
    func assistantDidFinishTurn(_ summary: AsstTurnSummary)
}

// MARK: - Model

/// Asistan sekmesinin sohbet durumu. Kabuk tek örnek oluşturur ve her ekrana ortamdan verir; böylece sohbet sekme
/// değişince kaybolmaz. Cevabı bir motor üretir (`AssistantEngine`): gerçek veride sunucudaki Claude, örnek veride ve
/// sunucuya ulaşılamayınca cihazdaki kural tabanlı asistan. Hiçbir kayıt "Onayla" olmadan yazılmaz; onaylanan öneri
/// var olan sunucu işlemleriyle yazılır ve "Geri al" ile döner. Rakamlar sunucudan gelir.
@Observable
final class AssistantModel {
    private(set) var messages: [AsstMessage]
    /// Giriş çubuğundaki taslak (sekme değişince korunur).
    var draft = ""
    /// Bekleyen yerel senaryolu cevap sayısı (çip ve kart eylemleri).
    private(set) var pendingReplies = 0
    /// Sırada ya da sürmekte olan motor turu var.
    private(set) var isResponding = false
    /// Akmakta olan asistan balonu.
    private(set) var streamingID: UUID?
    /// Her değişiklikte artar (otomatik kaydırma ve animasyon için; akan metin artırmaz).
    private(set) var revision = 0
    /// Başarılı kayıtta artar (`.success` haptiği).
    private(set) var successTick = 0
    /// Sohbete yeni öğe eklendiğinde artar (en alta kaydırma; kart içi değişikliklerde artmaz).
    private(set) var scrollTick = 0
    /// İşlemi sunucuda süren kartlar (düğmede bekleme göstergesi).
    private(set) var busyCards: Set<UUID> = []
    /// Sunucunun 402 cevabı: bu ayki ücretsiz mesaj hakkı doldu (bant sunucunun metnini gösterir).
    private(set) var quota: ChatQuotaExceeded?
    /// 402 geldikçe artar: ödeme ekranı açılır (sesli sohbette açılmaz).
    private(set) var paywallTick = 0
    /// Her motor turu bitince artar.
    private(set) var turnTick = 0
    /// Açık alt sayfa (yapay zeka onayı, mikrofon izni, bildirim).
    var sheet: AsstSheet?
    /// Yapay zeka onayı sunucuya yazılıyor (onay sayfasında bekleme).
    private(set) var consentBusy = false
    /// Onay sunucuya yazılamadı (onay sayfasında gösterilir).
    private(set) var consentError: String?

    func isBusy(_ messageID: UUID) -> Bool { busyCards.contains(messageID) }

    /// Cevabı üreten motor ve sunucuya ulaşılamayınca yedeği.
    @ObservationIgnored let engine: any AssistantEngine
    @ObservationIgnored let fallback: any AssistantEngine
    /// Akan metnin ekrana yazılma aralığı: liste her parçada yeniden çizilmez.
    @ObservationIgnored var textThrottle: Duration = .milliseconds(60)
    /// Ekrana yazılan metin güncellemesi sayısı (testler).
    @ObservationIgnored private(set) var textFlushCount = 0
    /// Sesli sohbet: akan metni ve tur sonunu izler.
    @ObservationIgnored weak var turnObserver: (any AssistantTurnObserver)?
    /// Sesli sohbet cevabı okurken VoiceOver duyurusu yapılmaz.
    @ObservationIgnored var suppressAnnouncements = false
    /// Sunucuya ulaşılamayınca cihazdaki asistan cevaplar mı: yalnızca asistan dili Türkçeyken (kural tabanlı asistan
    /// Türkçe anlar); diğer dillerde hata satırı ve "Tekrar dene". Testler sabitler.
    @ObservationIgnored var allowsLocalFallbackOverride: Bool?
    var allowsLocalFallback: Bool {
        get { allowsLocalFallbackOverride ?? AsstLanguage.supportsLocalEngine }
        set { allowsLocalFallbackOverride = newValue }
    }

    /// Onayın sunucu tarafı (`/v1/me/ai-consent`); testlerde sahte.
    @ObservationIgnored lazy var consentService: any AIConsentServicing = AIConsentService.shared
    /// Onayın cihazdaki son bilinen durumu; testlerde bellekte.
    @ObservationIgnored var consent = AIConsentCache.standard
    /// Açılış çiplerinin para birimi (ilk çalıştırma çipinin tutarı); ekran açılınca profilden (`prepare`).
    @ObservationIgnored private var openingCurrency = Fmt.defaultCurrency

    /// Sunucuya ulaşılamadı ve cihazdaki asistan bu dili anlamıyor.
    static var unavailableMessage: String { String(localized: .assistantErrorUnavailable) }

    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var replyChain: Task<Void, Never>?
    @ObservationIgnored private var receiptReads = 0
    @ObservationIgnored private var editing: Editing?
    /// Duyurularda gizli modu bilmek için son kullanılan mağaza.
    @ObservationIgnored private weak var lastStore: AppStore?
    @ObservationIgnored private var queue: [Queued] = []
    @ObservationIgnored private var turnTask: Task<Void, Never>?
    @ObservationIgnored private var turn: TurnState?
    @ObservationIgnored private var pendingText = ""
    @ObservationIgnored private var flushTask: Task<Void, Never>?
    @ObservationIgnored private var pendingConsent: (() -> Void)?
    @ObservationIgnored private var consentAccepted = false

    private struct Editing {
        let messageID: UUID
        let itemID: UUID
        let knownTransactions: Set<UUID>
    }

    private struct Queued {
        let text: String
        /// Hazır sorunun niyeti (çip); cihazdaki asistan metni çözmeden bunu cevaplar.
        var intent: AsstIntent? = nil
        /// Kurulumdaki örnek mesaj (sunucu bir kez kotadan düşürmez).
        var intro = false
        /// Kullanıcı balonu (402'de kaldırılır); "Tekrar dene"de nil.
        let userMessageID: UUID?

        var prompt: AssistantPrompt { AssistantPrompt(text: text, intent: intent, intro: intro) }
    }

    /// Bir motor turunun durumu.
    private final class TurnState {
        let text: String
        let userMessageID: UUID?
        var remote: Bool
        var started = false
        var items: [UUID] = []
        var notes: [String] = []
        var reference: AsstReference?
        var quotaExceeded = false
        var consentRequired = false
        var failed = false
        /// Kurulumdaki örnek mesaj: yerel sayaç artmaz.
        var intro = false

        init(text: String, userMessageID: UUID?, remote: Bool) {
            self.text = text
            self.userMessageID = userMessageID
            self.remote = remote
        }
    }

    /// Yerel senaryolu cevap ya da motor turu sürüyor ve henüz akan metin yok ("yazıyor" balonu).
    var isTyping: Bool { pendingReplies > 0 || (isResponding && streamingID == nil) }

    /// `engine` verilmezse gerçek veride sunucu (Claude), örnek veride cihazdaki asistan.
    init(engine: (any AssistantEngine)? = nil, fallback: (any AssistantEngine)? = nil) {
        self.engine = engine ?? (DataMode.current == .live ? RemoteAssistantEngine() : LocalAssistantEngine())
        self.fallback = fallback ?? LocalAssistantEngine()
        messages = Self.openingMessages(currency: openingCurrency)
    }

    /// Asistan ekranı açılınca: açılış çiplerini kullanıcının para birimiyle kurar (ilk çalıştırma ve borç çiplerinin
    /// tutarları).
    func prepare(store: AppStore) {
        lastStore = store
        let currency = store.assistantCurrency
        guard currency != openingCurrency else { return }
        openingCurrency = currency
        guard let index = messages.firstIndex(where: { message in
            if case .chips(let set) = message.body { set.persistent } else { false }
        }), case .chips(var set) = messages[index].body else { return }
        set.chips = Self.openingChips(currency: currency)
        messages[index].body = .chips(set)
    }

    // MARK: Sohbet

    /// Pusula düğmesi: yeni sohbet. Sunucudaki sohbet bırakılır (geçmiş sunucuda kalır).
    func newConversation() {
        generation += 1
        replyChain?.cancel()
        replyChain = nil
        turnTask?.cancel()
        turnTask = nil
        flushTask?.cancel()
        flushTask = nil
        queue = []
        turn = nil
        pendingText = ""
        streamingID = nil
        pendingReplies = 0
        isResponding = false
        editing = nil
        draft = ""
        engine.reset()
        fallback.reset()
        messages = Self.openingMessages(currency: openingCurrency)
        bump()
        scrollTick &+= 1
    }

    /// Mesaj gönderilebilir mi: sunucu kotayı doldu demediyse ve (ücretsiz planda) aylık hak bitmediyse.
    func canSend(_ store: AppStore) -> Bool {
        if let quota, !store.isPremium, quota.resetsAt.map({ Date() < $0 }) ?? true { return false }
        return store.isPremium || store.aiMessagesUsed < store.aiMessagesLimit
    }

    /// Kota bandının metni: sunucunun 402 metni ("… Hakların 1 Eki’de yenilenir.") ya da yerel sayaç.
    func quotaMessage(_ store: AppStore) -> String {
        if let message = quota?.message, !message.isEmpty {
            return message + " " + String(localized: .assistantQuotaPremiumSuffix)
        }
        return String(localized: .assistantQuotaBanner(freeMessageLimit: store.aiMessagesLimit))
    }

    /// Kullanıcı mesajı gönderir (`text` nil ise taslak). `intent` hazır sorudan gelir (çip); `intro` kurulumdaki örnek
    /// mesajdır (kotadan bir kez düşmez). Gönderildiyse true.
    @discardableResult
    func send(_ text: String? = nil, intent: AsstIntent? = nil, intro: Bool = false, store: AppStore) -> Bool {
        let raw = text ?? draft
        let message = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        if quota != nil, canSend(store) { quota = nil }   // yeni ay ya da ücretli plan
        guard !message.isEmpty, intro || canSend(store) else { return false }
        if needsConsent {
            withConsent { [weak self] in self?.send(text, intent: intent, intro: intro, store: store) }
            return false
        }
        if text == nil { draft = "" }
        lastStore = store
        let userID = append(.userText(message))
        // Örnek veride sayaç yereldir; gerçek veride sunucu sayar (cevap başlayınca bant da güncellenir).
        if !engine.isRemote && !intro { store.countAssistantMessage() }
        enqueue(Queued(text: message, intent: intent, intro: intro, userMessageID: userID), store: store)
        return true
    }

    /// Hata satırındaki "Tekrar dene": aynı mesaj yeniden gönderilir (sunucu kesilen turu kaydetmemiştir).
    func retry(_ messageID: UUID, store: AppStore) {
        guard let index = messages.firstIndex(where: { $0.id == messageID }), case .failure(var failure) = messages[index].body,
              let text = failure.retryText, !failure.retried, canSend(store) else { return }
        failure.retried = true
        messages[index].body = .failure(failure)
        enqueue(Queued(text: text, userMessageID: nil), store: store)
    }

    /// Çip dokunuşu.
    func tap(_ chip: AsstChip, in messageID: UUID, store: AppStore, router: Router) {
        let intro = if case .ask(let question) = chip.action { question.isIntro } else { false }
        if chip.action.needsQuota && !intro && !canSend(store) { return }
        if chip.action.answers { markChipsUsed(messageID) }
        switch chip.action {
        case .send(let text):
            send(text ?? chip.title, store: store)
        case .ask(let question):
            if question.isIntro { AIIntro.markUsed() }
            send(question.text, intent: question.intent, intro: question.isIntro, store: store)
        case .addTransaction:
            router.present(.addTransaction())
        case .camera:
            router.presentFullScreen(.camera)
        case .statementDemo:
            receiveStatement(AsstFile(name: "Ekstre_Eylul.pdf", detail: String(localized: .assistantAttachmentDemoFileDetail)), store: store)
        case .updateBalance(let accountID, let amount):
            append(.userText(chip.title))
            updateBalance(accountID, to: amount, store: store, router: router)
        case .keepBalance:
            append(.userText(chip.title))
            reply { [weak self] in self?.append(.text(String(localized: .assistantReplyBalanceKept))) }
        case .openPayment(let debtID):
            router.present(.payment(debtID))
        case .openAddMoney(let goalID):
            router.present(.addMoney(goalID))
        case .openDebtDetail(let id):
            router.open(.debtDetail(id), in: .plans)
        case .openDebts:
            router.openPlans(.debts)
        case .openGoals:
            router.openPlans(.goals)
        case .openAccounts:
            router.tab = .accounts
        case .openScreen(let screen):
            open(screen, router: router)
        }
    }

    private func open(_ screen: AsstScreen, router: Router) {
        switch screen {
        case .home: router.tab = .home
        case .transactions: router.tab = .transactions
        case .addTransaction: router.present(.addTransaction())
        case .scanReceipt:
            if Self.documentReadingAvailable { router.presentFullScreen(.camera) }
        case .budget: router.openPlans(.budget)
        case .goals: router.openPlans(.goals)
        case .debts: router.openPlans(.debts)
        case .accounts: router.tab = .accounts
        case .report: router.open(.report, in: .home)
        case .recurring: router.open(.recurring, in: .transactions)
        case .notifications: router.open(.notifications, in: .home)
        case .settings: router.open(.settings, in: .home)
        case .search: router.open(.search, in: .transactions)
        case .debtDetail(let id): router.open(.debtDetail(id), in: .plans)
        case .accountDetail(let id): router.open(.accountDetail(id), in: .accounts)
        }
    }

    /// Görünür "Bildir" yalnızca sunucudaki yapay zekanın cevabında, turun son metin balonunun altında durur.
    func showsReportButton(for message: AsstMessage) -> Bool {
        guard let reference = message.reference, case .text = message.body, !message.streaming else { return false }
        let last = messages.last { candidate in
            guard candidate.reference == reference, case .text = candidate.body else { return false }
            return true
        }
        return last?.id == message.id
    }

    /// Mikrofon ya da ses tanıma açılamadığında sohbete kısa not (aynı not art arda yazılmaz).
    func showVoiceNotice(_ text: String) {
        if case .notice(let last)? = messages.last?.body, last == text { return }
        append(.notice(text))
    }

    // MARK: Yapay zeka onayı

    /// Sunucudaki yapay zekaya ilk mesajdan önce açık onay gerekir (App Store 5.1.2(i)). Cihazdaki kayıt son bilinen
    /// durumdur; sunucu onayı bilmiyorsa (403 `ai_consent_required`) kayıt silinir ve sayfa yeniden açılır.
    var needsConsent: Bool { engine.isRemote && !consent.isGranted }

    /// Onay varsa `action` hemen çalışır; yoksa onay ekranı açılır, kabul edilince sayfa kapandıktan sonra çalışır.
    func withConsent(_ action: @escaping () -> Void) {
        guard needsConsent else {
            action()
            return
        }
        pendingConsent = action
        consentAccepted = false
        consentError = nil
        sheet = .consent
    }

    /// Onay ekranının cevabı. Kabul sunucuya yazılır (`POST /v1/me/ai-consent`); yazılınca sayfa kapanır ve bekleyen iş
    /// (mesaj) çalışır. Yazılamazsa sayfa açık kalır ve hata gösterilir.
    func answerConsent(_ accepted: Bool) {
        guard accepted else {
            consentAccepted = false
            consentError = nil
            sheet = nil
            return
        }
        guard !consentBusy else { return }
        consentBusy = true
        consentError = nil
        let service = consentService
        let cache = consent
        Task { [weak self] in
            do {
                try await service.grant(version: AIConsent.version)
                cache.markGranted()
                guard let self else { return }
                self.consentBusy = false
                self.consentAccepted = true
                self.sheet = nil
            } catch {
                guard let self else { return }
                self.consentBusy = false
                self.consentError = String(localized: .assistantConsentSaveFailed)
            }
        }
    }

    /// Alt sayfa kapandı: onaylandıysa bekleyen iş çalışır (yeni sayfa açabilmesi için kapanıştan sonra).
    func sheetDidDismiss() {
        let action = consentAccepted ? pendingConsent : nil
        pendingConsent = nil
        consentAccepted = false
        action?()
    }

    // MARK: Motor turları

    private func enqueue(_ item: Queued, store: AppStore) {
        queue.append(item)
        isResponding = true
        bump()
        scrollTick &+= 1
        pump(store: store)
    }

    /// Turlar sırayla çalışır: sunucu bir sohbette aynı anda tek cevap üretir.
    private func pump(store: AppStore) {
        guard turnTask == nil else { return }
        guard !queue.isEmpty else {
            if isResponding {
                isResponding = false
                bump()
            }
            return
        }
        let item = queue.removeFirst()
        let generation = self.generation
        turnTask = Task { [weak self] in
            await self?.runTurn(item, store: store, generation: generation)
            guard let self, generation == self.generation else { return }
            self.turnTask = nil
            self.pump(store: store)
        }
    }

    private func runTurn(_ item: Queued, store: AppStore, generation: Int) async {
        let state = TurnState(text: item.text, userMessageID: item.userMessageID, remote: engine.isRemote)
        state.intro = item.intro
        turn = state
        do {
            try await consume(engine.respond(to: item.prompt, store: store), state: state, store: store, generation: generation)
        } catch let error as AssistantEngineError {
            guard generation == self.generation else { return }
            switch error {
            case .unavailable where !allowsLocalFallback:
                // Cihazdaki asistan yalnızca Türkçe anlar; başka dilde "Tekrar dene".
                fail(Self.unavailableMessage, retryText: item.text, state: state)
            case .unavailable:
                // Asistan kapalı ya da sunucuya ulaşılamadı: cihazdaki asistan cevaplar (kotadan düşmez).
                endStreaming()
                let note = String(localized: .assistantFallbackNotice)
                state.items.append(append(.notice(note)))
                state.notes.append(note)
                state.remote = false
                try? await consume(fallback.respond(to: item.prompt, store: store), state: state, store: store,
                                   generation: generation)
            case .quotaExceeded(let info):
                handleQuota(info, state: state)
            case .consentRequired:
                handleConsentRequired(state: state, store: store)
            case .failed(let message, let retryable, _):
                fail(message, retryText: retryable ? item.text : nil, state: state)
            }
        } catch {
            guard generation == self.generation else { return }
            fail(RemoteAssistantEngine.genericFailure, retryText: item.text, state: state)
        }
        guard generation == self.generation else { return }
        finishTurn(state)
    }

    private func consume(_ stream: AsyncThrowingStream<AssistantOutput, any Error>, state: TurnState, store: AppStore,
                         generation: Int) async throws {
        for try await output in stream {
            guard generation == self.generation else { return }
            if !state.started {
                state.started = true
                // Sunucu mesajı kabul etti ve saydı; kota bandı hemen güncellensin (örnek mesaj sayılmaz).
                if state.remote && !state.intro { store.countAssistantMessage() }
            }
            switch output {
            case .text(let delta):
                pendingText += delta
                scheduleFlush()
            case .item(let body):
                endStreaming()
                let id = append(body)
                state.items.append(id)
                if case .text(let text) = body { turnObserver?.assistantDidUpdate(text: text, in: id) }
                state.notes.append(contentsOf: Self.spokenNotes(for: body))
            case .finished(let messageID, _):
                endStreaming()
                if state.remote { state.reference = AsstReference(conversationID: engine.conversationID, messageID: messageID) }
            }
        }
    }

    private func fail(_ message: String, retryText: String?, state: TurnState) {
        endStreaming()
        state.items.append(append(.failure(AsstFailure(message: message, retryText: retryText))))
        state.notes.append(message)
        state.failed = true
    }

    private func handleQuota(_ info: ChatQuotaExceeded, state: TurnState) {
        endStreaming()
        quota = info
        state.quotaExceeded = true
        // Mesaj gönderilmedi: balonu kalkar, metni yazma alanına döner. Sıradakiler de gönderilmez.
        let unsent = [state.text] + queue.map(\.text)
        let bubbles = Set([state.userMessageID].compactMap { $0 } + queue.compactMap(\.userMessageID))
        messages.removeAll { bubbles.contains($0.id) }
        queue.removeAll()
        if draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { draft = unsent.joined(separator: "\n") }
        state.notes.append(info.message.isEmpty ? String(localized: .assistantQuotaReached) : info.message)
        paywallTick &+= 1
        bump()
    }

    /// Sunucu onayı bilmiyor (geri çekildi ya da yeni sürüm): mesaj gönderilmedi. Balon kalkar, metin yazma alanına
    /// döner; onay sayfası açılır ve kabul edilince taslak gönderilir.
    private func handleConsentRequired(state: TurnState, store: AppStore) {
        endStreaming()
        consent.clear()
        state.consentRequired = true
        let unsent = [state.text] + queue.map(\.text)
        let bubbles = Set([state.userMessageID].compactMap { $0 } + queue.compactMap(\.userMessageID))
        messages.removeAll { bubbles.contains($0.id) }
        queue.removeAll()
        if draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { draft = unsent.joined(separator: "\n") }
        state.notes.append(String(localized: .assistantConsentRequired))
        withConsent { [weak self] in self?.send(store: store) }
        bump()
    }

    private func finishTurn(_ state: TurnState) {
        endStreaming()
        if let reference = state.reference {
            for id in state.items {
                if let index = messages.firstIndex(where: { $0.id == id }) { messages[index].reference = reference }
            }
        }
        turn = nil
        turnTick &+= 1
        bump()
        if !suppressAnnouncements { announceLatest() }
        let pending = state.items.filter(isPendingProposal)
        turnObserver?.assistantDidFinishTurn(AsstTurnSummary(notes: state.notes, pendingProposals: pending,
                                                             quotaExceeded: state.quotaExceeded, failed: state.failed,
                                                             consentRequired: state.consentRequired))
    }

    // MARK: Akan metin

    private func scheduleFlush() {
        guard flushTask == nil else { return }
        guard textThrottle > .zero else {
            flushText()
            return
        }
        let interval = textThrottle
        flushTask = Task { [weak self] in
            try? await Task.sleep(for: interval)
            guard let self, !Task.isCancelled else { return }
            self.flushTask = nil
            self.flushText()
        }
    }

    /// Biriken metni ekrana yazar: akan balon büyür (liste canlandırılmaz) ya da yeni balon açılır.
    private func flushText() {
        flushTask?.cancel()
        flushTask = nil
        guard !pendingText.isEmpty else { return }
        let delta = pendingText
        pendingText = ""
        textFlushCount += 1
        if let id = streamingID, let index = messages.firstIndex(where: { $0.id == id }),
           case .text(let current) = messages[index].body {
            let text = current + delta
            messages[index].body = .text(text)
            turnObserver?.assistantDidUpdate(text: text, in: id)
        } else {
            // Yeni blok: baştaki boş satırlar atılır.
            let text = String(delta.drop { $0.isWhitespace })
            guard !text.isEmpty else { return }
            var message = AsstMessage(body: .text(text))
            message.streaming = true
            messages.append(message)
            streamingID = message.id
            turn?.items.append(message.id)
            bump()
            scrollTick &+= 1
            turnObserver?.assistantDidUpdate(text: text, in: message.id)
        }
    }

    /// Akan balonu kapatır (araya kart girdi ya da tur bitti).
    private func endStreaming() {
        flushText()
        guard let id = streamingID else { return }
        streamingID = nil
        guard let index = messages.firstIndex(where: { $0.id == id }) else { return }
        messages[index].streaming = false
        if case .text(let text) = messages[index].body {
            messages[index].body = .text(text.trimmingCharacters(in: .whitespacesAndNewlines))
        }
    }

    /// Sesli sohbette metin dışında söylenecekler.
    private static func spokenNotes(for body: AsstBody) -> [String] {
        switch body {
        case .limit(let limit): [limit.topic.title]
        case .card(let card):
            if case .support(let kind) = card.kind { [AsstSupportResources.spoken(kind)] } else { [] }
        case .notice(let text): [text]
        default: []
        }
    }

    // MARK: Kart olayları

    /// Kartın sunucudaki araç çağrısına işlem bildirilir (yerel kartta bir şey olmaz).
    private func record(_ type: ChatAppEvent.Kind, _ messageID: UUID, detail: JSONValue? = nil) {
        guard let toolUseID = card(messageID)?.toolUseID else { return }
        engine.record(ChatAppEvent(type: type, toolUseId: toolUseID, detail: detail))
    }

    static func isProposal(_ kind: AsstCardKind) -> Bool {
        switch kind {
        case .confirm, .suggestion, .goalDeposit, .debtPayment, .accountUpdate: true
        default: false
        }
    }

    /// Onay bekleyen öneri kartı mı.
    func isPendingProposal(_ messageID: UUID) -> Bool {
        guard let card = card(messageID) else { return false }
        return card.status == .pending && Self.isProposal(card.kind)
    }

    // MARK: Belge okuma

    /// Fiş, ekstre ve belge okuma bugün yalnızca örnek verilerde (sahte sonuçlarla) çalışır. Gerçek veride
    /// sahte hareket eklenmesin diye kapalıdır; gerçek okuma API'deki yapay zekayla gelecek.
    static var documentReadingAvailable: Bool { Capabilities.documentReading }

    /// Fiş ve ekstre okunamadığında söylenen (v1'de gelecek vaadi yok: docs/decisions/launch-v1.md §6).
    static var documentReadingUnavailable: String {
        String(localized: .assistantReplyDocumentReadingUnavailable)
    }

    /// Gerçek modda belge istenince: kotadan düşmez, ne yapılabileceğini söyler.
    private func explainDocumentReadingLater() {
        reply { [weak self] in
            self?.append(.text(Self.documentReadingUnavailable))
            self?.append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: .assistantChipOpenForm), systemImage: "plus", action: .addTransaction),
            ])))
        }
    }

    /// Fiş fotoğrafı (kamera ya da galeri). Her üçüncü okuma "okunamadı" kartıyla biter.
    func receiveReceipt(image: UIImage? = nil, store: AppStore) {
        guard Self.documentReadingAvailable else { return explainDocumentReadingLater() }
        countMessage(store)
        receiptReads += 1
        let fails = receiptReads % 3 == 0
        let photoID = append(.userPhoto(AsstPhoto(image: image, kind: .receipt)))
        let readingID = append(.card(AsstCard(kind: .reading(.receipt))))
        afterReading(1.8) { [weak self] in
            guard let self else { return }
            if fails {
                self.mutate(photoID) { message in
                    if case .userPhoto(var photo) = message.body {
                        photo.isBlurry = true
                        message.body = .userPhoto(photo)
                    }
                }
                self.replace(readingID, with: [.card(AsstCard(kind: .receiptError))])
            } else {
                self.replace(readingID, with: self.receiptResult(store: store))
            }
        }
    }

    /// PDF ekstre / fatura (Dosya seç ya da "Ekstre yükle").
    func receiveStatement(_ file: AsstFile, store: AppStore) {
        guard Self.documentReadingAvailable else { return explainDocumentReadingLater() }
        countMessage(store)
        append(.userFile(file))
        readStatement(store: store)
    }

    /// Kamerada "Belge" modunda çekilen ya da seçilen belge fotoğrafı.
    func receiveDocumentPhoto(image: UIImage? = nil, store: AppStore) {
        guard Self.documentReadingAvailable else { return explainDocumentReadingLater() }
        countMessage(store)
        append(.userPhoto(AsstPhoto(image: image, kind: .document)))
        readStatement(store: store)
    }

    private func readStatement(store: AppStore) {
        let readingID = append(.card(AsstCard(kind: .reading(.statement))))
        afterReading(2.2) { [weak self] in
            guard let self else { return }
            self.replace(readingID, with: self.statementResult(store: store))
        }
    }

    // MARK: Kart eylemleri

    /// "Onayla" / "2 hareketi kaydet": hareketler tek sunucu işlemiyle eklenir (fiş eşleştiyse kayıtlı harekete bağlanır).
    func confirm(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), let confirm = confirmData(messageID) else { return }
        let chosen = confirm.selectedItems
        guard !chosen.isEmpty else { return }
        editing = nil

        // Fiş eşleşti: yeni kayıt açılmaz, fiş mevcut harekete bağlanır.
        if let matchID = confirm.matchedTransactionID, let tx = store.transaction(matchID) {
            let previous = tx.receiptMatched
            run(messageID, router: router, work: {
                try await store.perform(.setReceiptMatched(id: matchID, matched: true))
            }, then: { [weak self] in
                store.highlightedTransactionID = matchID
                self?.setStatus(messageID, .matched(matchID))
                self?.successTick += 1
                router.showToast(String(localized: .commonSaved)) { [weak self] in
                    router.performInBackground(announceDemo: true) {
                        try await store.perform(.setReceiptMatched(id: matchID, matched: previous))
                        self?.setStatus(messageID, .pending)
                    }
                }
            })
            return
        }

        let source: TransactionSource = switch confirm.origin {
        case .typed: .ai
        case .receipt: .receipt
        case .statement: .statement
        }
        let forms = chosen.map { item in
            TransactionForm(id: UUID(), title: item.title, amount: item.amount, kind: item.kind,
                            category: item.kind == .expense ? item.category : nil, accountID: item.accountID,
                            date: item.date, note: item.note, source: source,
                            installments: item.installments,
                            installmentCurrent: item.installmentCurrent, installmentTotal: item.installmentTotal,
                            currency: item.currency == "TRY" ? nil : item.currency)
        }
        let ids = forms.map(\.id)
        run(messageID, router: router, work: {
            try await store.perform(.addTransactions(forms))
        }, then: { [weak self] in
            guard let self else { return }
            self.setStatus(messageID, .saved(ids))
            self.successTick += 1
            self.record(.cardConfirmed, messageID, detail: ["savedCount": .number(Decimal(ids.count))])
            let toast = ids.count == 1 ? String(localized: .commonSaved) : String(localized: .assistantToastTransactionsSaved(count: ids.count))
            router.showToast(toast) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.deleteTransactions(ids))
                    self?.setStatus(messageID, .pending)
                    self?.record(.undo, messageID)
                }
            }
            self.askStatementBalance(confirm, store: store)
        })
    }

    /// Ekstre: kart bakiyesi ekstredeki dönem borcundan farklıysa tek soru.
    private func askStatementBalance(_ confirm: AsstConfirm, store: AppStore) {
        guard confirm.origin == .statement, let debt = confirm.statementDebt, let accountID = confirm.statementAccountID,
              let account = store.account(accountID), account.balance != debt else { return }
        reply { [weak self] in
            self?.append(.text(String(localized: .assistantReplyUpdateBalanceQuestion(statementBalance: AsstText.money(debt)))))
            self?.append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: .assistantChipUpdate), systemImage: nil, action: .updateBalance(account: accountID, amount: debt)),
                AsstChip(title: String(localized: .commonNotNow), systemImage: nil, action: .keepBalance),
            ])))
        }
    }

    /// "Düzenle": Hareket ekle sheet'i öneriyle dolu açılır. Sheet'te kaydedilirse kart da kapanır.
    func edit(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), let confirm = confirmData(messageID),
              let item = confirm.selectedItems.first ?? confirm.items.first else { return }
        if let matchID = confirm.matchedTransactionID, store.transaction(matchID) != nil {
            editing = nil
            router.present(.addTransaction(draft: nil, editing: matchID))
            return
        }
        editing = Editing(messageID: messageID, itemID: item.id, knownTransactions: Set(store.transactions.map(\.id)))
        let draft = TransactionDraft(title: item.title, amount: item.amount, kind: item.kind, category: item.category,
                                     accountID: item.accountID, date: item.date, note: item.note ?? "")
        router.present(.addTransaction(draft: draft))
    }

    /// Hareket listesi değişince: "Düzenle" ile açılan sheet'te kaydedildiyse kartı kapatır.
    func reconcile(store: AppStore) {
        guard let edit = editing,
              let index = messages.firstIndex(where: { $0.id == edit.messageID }),
              case .card(var card) = messages[index].body, card.status == .pending,
              case .confirm(var confirm) = card.kind,
              let item = confirm.items.first(where: { $0.id == edit.itemID }) else { return }
        let fresh = store.transactions.filter { !edit.knownTransactions.contains($0.id) }
        guard let saved = fresh.first(where: { $0.amount == item.amount }) ?? fresh.first else { return }
        editing = nil
        if confirm.items.count <= 1 {
            card.status = .saved([saved.id])
        } else {
            confirm.items.removeAll { $0.id == item.id }
            confirm.selected.remove(item.id)
            card.kind = .confirm(confirm)
        }
        messages[index].body = .card(card)
        bump()
        record(.cardConfirmed, edit.messageID, detail: ["savedCount": 1, "edited": true])
    }

    /// Sheet kapandı: düzenleme takibi biter.
    func endEditing() { editing = nil }

    func cancel(_ messageID: UUID) {
        guard isPending(messageID) else { return }
        if editing?.messageID == messageID { editing = nil }
        setStatus(messageID, .cancelled)
        record(.cardCancelled, messageID)
    }

    func toggle(_ itemID: UUID, in messageID: UUID) {
        mutateCard(messageID) { card in
            guard case .confirm(var confirm) = card.kind else { return }
            if confirm.selected.contains(itemID) { confirm.selected.remove(itemID) } else { confirm.selected.insert(itemID) }
            card.kind = .confirm(confirm)
        }
    }

    /// Simülasyon: "Planı güncelle" — aylık borç bütçesi sunucuda ek ödemeli plandakine çekilir (geri alınabilir).
    func applyPlan(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), case .simulation(let sim)? = cardKind(messageID) else { return }
        let previous = store.debtMonthlyBudget
        run(messageID, router: router, work: {
            try await store.perform(.setDebtPlan(strategy: nil, monthlyBudget: sim.proposed.monthlyBudget))
        }, then: { [weak self] in
            self?.setStatus(messageID, .applied)
            self?.successTick += 1
            self?.record(.cardConfirmed, messageID)
            router.showToast(String(localized: .assistantSimPlanUpdated)) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.setDebtPlan(strategy: nil, monthlyBudget: previous))
                    self?.setStatus(messageID, .pending)
                    self?.record(.undo, messageID)
                }
            }
        })
    }

    /// Simülasyon: "Başka tutar dene" — tutar çipleri.
    func tryOtherAmount(_ messageID: UUID) {
        guard case .simulation(var sim)? = cardKind(messageID), !sim.askedOther else { return }
        sim.askedOther = true
        mutateCard(messageID) { $0.kind = .simulation(sim) }
        let currency = lastStore?.assistantCurrency ?? Fmt.defaultCurrency
        let amounts = AsstDebtExtras.options(currency: currency).filter { $0 != sim.extra }.prefix(2)
        reply(delay: 0.7) { [weak self] in
            self?.append(.text(String(localized: .assistantReplyWhichAmount)))
            self?.append(.chips(AsstChipSet(chips: amounts.map { amount in
                let money = Fmt.money(amount, currency: currency, decimals: false)
                return AsstQuestion.extraMonthlyForDebts(amount, currency: currency)
                    .chip(title: String(localized: .assistantChipExtraPerMonthTitle(amount: money)), systemImage: nil)
            })))
        }
    }

    /// Öneri kartı: "Uygula" — bütçe limiti sunucuda yazılır (geri alınabilir: eski limit ya da bütçesiz).
    func applySuggestion(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), case .suggestion(let suggestion)? = cardKind(messageID) else { return }
        let previous = store.budgets.first { $0.category == suggestion.category }?.limit
        run(messageID, router: router, work: {
            try await store.perform(.setBudget(category: suggestion.category, limit: suggestion.newLimit))
        }, then: { [weak self] in
            self?.setStatus(messageID, .applied)
            self?.successTick += 1
            self?.record(.cardConfirmed, messageID)
            router.showToast(String(localized: .assistantToastBudgetUpdated)) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    if let previous {
                        try await store.perform(.setBudget(category: suggestion.category, limit: previous))
                    } else {
                        try await store.perform(.deleteBudget(suggestion.category))
                    }
                    self?.setStatus(messageID, .pending)
                    self?.record(.undo, messageID)
                }
            }
        })
    }

    func dismissSuggestion(_ messageID: UUID) {
        guard isPending(messageID) else { return }
        setStatus(messageID, .dismissed)
        record(.cardCancelled, messageID)
    }

    /// Hedef önerisi: "Onayla" — para sunucuda hedefe eklenir; hedef tamamlanırsa kutlama, yoksa "Geri al"lı bant.
    func confirmGoalDeposit(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), case .goalDeposit(let deposit)? = cardKind(messageID) else { return }
        run(messageID, router: router, work: {
            try await store.perform(.addMoneyToGoal(goalID: deposit.goalID, contributionID: deposit.contributionID,
                                                    amount: deposit.amount))
        }, then: { [weak self] in
            guard let self else { return }
            self.setStatus(messageID, .applied)
            self.successTick += 1
            self.record(.cardConfirmed, messageID, detail: ["savedCount": 1])
            // Hedefin tamamlandığını sunucunun yeni görünümü söyler.
            if store.goalStatus(deposit.goalID)?.isCompleted == true {
                router.presentFullScreen(.goalDone(deposit.goalID))
                return
            }
            router.showToast(String(localized: .assistantToastGoalDeposit)) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.removeGoalContribution(goalID: deposit.goalID, contributionID: deposit.contributionID))
                    self?.mutateCard(messageID) { card in
                        guard case .goalDeposit(var again) = card.kind else { return }
                        again.contributionID = UUID()
                        card.kind = .goalDeposit(again)
                        card.status = .pending
                    }
                    self?.record(.undo, messageID)
                }
            }
        })
    }

    /// Borç ödemesi önerisi: "Onayla" — ödeme sunucuda kaydedilir (kaynak: ilk banka hesabı, ödeme ekranındaki gibi).
    /// Borç kapanırsa kutlama, yoksa "Geri al"lı bant. Tutar yoksa ödeme ekranı açılır.
    func confirmDebtPayment(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), case .debtPayment(let payment)? = cardKind(messageID) else { return }
        guard let amount = payment.amount else {
            router.present(.payment(payment.debtID))
            return
        }
        let form = DebtPaymentForm(id: payment.paymentID, debtID: payment.debtID, amount: amount,
                                   fromAccountID: Self.paymentSource(store)?.id, date: AppClock.now)
        run(messageID, router: router, work: {
            try await store.perform(.recordDebtPayment(form))
        }, then: { [weak self] in
            guard let self else { return }
            self.setStatus(messageID, .applied)
            self.successTick += 1
            store.highlightedTransactionID = form.id
            self.record(.cardConfirmed, messageID, detail: ["savedCount": 1])
            if store.debtStatus(form.debtID)?.isClosed == true {
                router.presentFullScreen(.paidOff(form.debtID))
                return
            }
            router.showToast(String(localized: .paymentRecordedToast)) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.deleteTransaction(form.id))
                    self?.mutateCard(messageID) { card in
                        guard case .debtPayment(var again) = card.kind else { return }
                        again.paymentID = UUID()
                        card.kind = .debtPayment(again)
                        card.status = .pending
                    }
                    self?.record(.undo, messageID)
                }
            }
        })
    }

    /// Ödemenin kaynağı: ödeme ekranının varsayılanı (yatırım dışı ilk banka hesabı, yoksa ilk varlık hesabı).
    static func paymentSource(_ store: AppStore) -> Account? {
        let sources = store.assetAccounts.filter { $0.kind != .investment }
        return sources.first { $0.kind == .bank } ?? sources.first
    }

    /// Hesap güncelleme önerisi: "Onayla" — hesap formu kayıtlı hâliyle ve söylenen alanlarla sunucuya gider;
    /// "Geri al" önceki kaydı koyar.
    func confirmAccountUpdate(_ messageID: UUID, store: AppStore, router: Router) {
        guard isPending(messageID), !isBusy(messageID), case .accountUpdate(let update)? = cardKind(messageID),
              let original = store.account(update.accountID) else { return }
        let form = Self.accountForm(original, applying: update,
                                    installmentsLeft: store.debtStatus(original.id)?.installmentsLeft)
        run(messageID, router: router, work: {
            try await store.perform(.updateAccount(form))
        }, then: { [weak self] in
            self?.setStatus(messageID, .applied)
            self?.successTick += 1
            self?.record(.cardConfirmed, messageID)
            router.showToast(String(localized: .accountToastAccountUpdated)) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.restoreAccount(original))
                    self?.setStatus(messageID, .pending)
                    self?.record(.undo, messageID)
                }
            }
        })
    }

    /// Hesap düzenleme formunun gönderdiği alanlar (`AcctFormFields` ile aynı): kayıtlı değerler, üstüne söylenenler.
    static func accountForm(_ account: Account, applying update: AsstAccountUpdate, installmentsLeft: Int?) -> AccountForm {
        var form = AccountForm(id: account.id, kind: account.kind, name: account.name, balance: account.balance)
        let day = account.nextPaymentDate.map { AppClock.calendar.component(.day, from: $0) }
        switch account.kind {
        case .bank:
            form.institution = account.institution
            form.lastFour = update.lastFour ?? account.lastFour
            form.currency = account.currency
        case .creditCard:
            form.institution = account.institution
            form.lastFour = update.lastFour ?? account.lastFour
            form.cardLimit = update.cardLimit ?? account.cardLimit
            form.statementDay = account.statementDay ?? 1
            form.dueDay = day ?? 11
            Self.applyInterest(of: account, to: &form)
            form.minimumPaymentPercent = update.minimumPaymentPercent ?? account.minimumPaymentPercent
        case .cash:
            form.currency = account.currency
        case .investment:
            form.institution = account.institution.isEmpty ? nil : account.institution
            form.currency = account.currency
            form.note = account.note
        case .loan:
            form.institution = account.institution
            form.remainingInstallments = installmentsLeft
            form.installmentAmount = account.nextPaymentAmount ?? account.minimumPayment
            Self.applyInterest(of: account, to: &form)
            form.dueDay = day ?? 1
        case .person:
            form.note = account.note
        }
        return form
    }

    /// Kayıtlı faiz: yıllık tabanda (ABD, Kanada; sunucu `annualInterestPercent` verir) APR gönderilir, aylık oran
    /// ondan yuvarlanmış olabilir (APR hassasiyeti korunur); aylık tabanda (Türkiye) aylık oran.
    static func applyInterest(of account: Account, to form: inout AccountForm) {
        if let annual = account.annualInterestPercent {
            form.annualInterestPercent = annual
        } else {
            form.monthlyInterestPercent = account.monthlyInterestPercent
        }
    }

    /// Hedef, borç ve hesap önerisinde "Vazgeç".
    func dismissProposal(_ messageID: UUID) {
        guard isPending(messageID) else { return }
        setStatus(messageID, .cancelled)
        record(.cardCancelled, messageID)
    }

    /// Kartın sunucu işlemi: sürerken kart meşgul (düğmede bekleme göstergesi); başarılıysa `then`.
    private func run(_ messageID: UUID, router: Router, work: @escaping () async throws -> Void,
                     then: @escaping () -> Void) {
        busyCards.insert(messageID)
        bump()
        Task { [weak self] in
            let done = await router.perform(work)
            guard let self else { return }
            self.busyCards.remove(messageID)
            self.bump()
            if done { then() }
        }
    }

    // MARK: Bildir

    /// Asistan cevabını bildirir (App Store 1.2 ve 4.7). Örnek veride sunucuya gitmez.
    func report(_ messageID: UUID, reason: ChatReport.Reason, note: String, store: AppStore, router: Router) {
        sheet = nil
        guard store.mode == .live else {
            router.showToast(String(localized: .assistantReportDemo), systemImage: "info.circle.fill")
            return
        }
        let reference = messages.first { $0.id == messageID }?.reference
        let trimmed = note.trimmingCharacters(in: .whitespacesAndNewlines)
        let report = ChatReport(conversationId: reference?.conversationID ?? engine.conversationID,
                                messageId: reference?.messageID, reason: reason,
                                note: trimmed.isEmpty ? nil : String(trimmed.prefix(500)))
        Task {
            do {
                try await ChatStreamClient.shared.report(report)
                router.showToast(String(localized: .assistantReportSent))
            } catch {
                router.showToast(String(localized: .assistantReportFailed),
                                 systemImage: "exclamationmark.circle.fill")
            }
        }
    }

    // MARK: - Belge sonuçları (örnek belge içeriği)

    private func receiptResult(store: AppStore) -> [AsstBody] {
        let cal = AppClock.calendar
        let amount = MockData.dec("642.50")
        let printed = cal.date(bySettingHour: 14, minute: 32, second: 0, of: AppClock.today) ?? AppClock.now
        func matches(_ tx: Transaction) -> Bool {
            tx.kind == .expense && tx.amount == amount && cal.isDate(tx.date, inSameDayAs: printed)
        }
        let match = store.transaction(MockData.ID.mahalleMarketToday).flatMap { matches($0) ? $0 : nil }
            ?? store.transactions.first(where: matches)
        let card = store.activeAccounts.first { $0.kind == .creditCard }
        let item = AsstItem(title: match?.title ?? "Mahalle Market", amount: amount, category: match?.category ?? .market,
                            accountID: match?.accountID ?? card?.id, date: match?.date ?? printed)
        let summary = String(localized: .assistantReplyReceiptRead(total: AsstText.money(amount)))
        let confirm = AsstConfirm(origin: .receipt, items: [item], selected: [item.id], isMulti: false,
                                  matchedTransactionID: match?.id)
        return [.text(summary), .card(AsstCard(kind: .confirm(confirm)))]
    }

    private func statementResult(store: AppStore) -> [AsstBody] {
        let card = store.account(MockData.ID.garanti) ?? store.activeAccounts.first { $0.kind == .creditCard }
        let month = store.currentMonth
        func day(_ d: Int) -> Date {
            let cal = AppClock.calendar
            let base = cal.date(byAdding: .day, value: d - 1, to: month) ?? month
            return cal.date(bySettingHour: 12, minute: 0, second: 0, of: base) ?? base
        }
        let items = [
            AsstItem(title: "Akaryakıt", amount: 1_200, category: .transport, accountID: card?.id, date: day(22)),
            AsstItem(title: "Online mağaza", amount: MockData.dec("416.63"), category: .shopping, accountID: card?.id, date: day(20),
                     installmentCurrent: 3, installmentTotal: 6),
            AsstItem(title: "Nakit avans", amount: 2_000, category: .other, accountID: card?.id, date: day(18), needsReview: true),
        ]
        // Örnek ekstrenin içeriği: 14 hareketin 11'i kayıtlı, 3'ü yeni.
        let total = 14
        let known = 11
        let cardName = card?.name ?? String(localized: .assistantStatementCardFallbackName)
        var lines = [
            String(localized: .assistantReplyStatementRead(monthName: Fmt.monthName(month), cardName: cardName)),
            "- " + String(localized: .assistantReplyStatementKnown(
                knownCount: L10n.isTurkish ? AsstTurkish.possessive(known) : Fmt.number(Decimal(known), fraction: 0), totalCount: total)),
            "- " + String(localized: .assistantReplyStatementNewFound(count: items.count)),
        ]
        if let card {
            if let due = card.nextPaymentDate {
                lines.append("- " + String(localized: .assistantReplyStatementBalanceDue(statementBalance: AsstText.money(card.balance), dueDate: Fmt.dayMonth(due))))
            } else {
                lines.append("- " + String(localized: .assistantReplyStatementBalance(statementBalance: AsstText.money(card.balance))))
            }
        }
        let confirm = AsstConfirm(origin: .statement, items: items, selected: Set(items.filter { !$0.needsReview }.map(\.id)),
                                  isMulti: true,
                                  reviewNote: String(localized: .assistantConfirmReviewNoteCashAdvance),
                                  statementDebt: card?.balance, statementAccountID: card?.id)
        return [.text(lines.joined(separator: "\n")), .card(AsstCard(kind: .confirm(confirm)))]
    }

    /// Ekstreye göre kart bakiyesi sunucuda düzeltilir (fark hareket olarak eklenmez); "Geri al" önceki kaydı koyar.
    private func updateBalance(_ accountID: UUID, to amount: Decimal, store: AppStore, router: Router) {
        guard let original = store.account(accountID) else { return }
        let name = original.name
        Task { [weak self] in
            guard await router.perform({ try await store.perform(.adjustBalance(id: accountID, balance: amount)) }) else { return }
            guard let self else { return }
            self.successTick += 1
            router.showToast(String(localized: .assistantToastBalanceUpdated), undo: router.undo {
                try await store.perform(.restoreAccount(original))
            })
            self.reply(delay: 0.8) { [weak self] in
                self?.append(.text(String(localized: .assistantReplyBalanceUpdated(accountName: name, balance: AsstText.money(amount)))))
                self?.append(.chips(AsstChipSet(chips: [
                    AsstChip(title: String(localized: .assistantChipOpenDebtDetails), systemImage: "creditcard", action: .openDebtDetail(accountID)),
                ])))
            }
        }
    }

    // MARK: - Yardımcılar

    private static func openingMessages(currency: String) -> [AsstMessage] {
        [
            AsstMessage(body: .greeting),
            AsstMessage(body: .legal),
            AsstMessage(body: .chips(AsstChipSet(chips: openingChips(currency: currency), persistent: true))),
            AsstMessage(body: .card(AsstCard(kind: .monthOverview))),
        ]
    }

    /// İlk açılışta en başta asistanla hareket eklemeyi gösteren çip durur (dokunulana kadar). Fiş ve ekstre okuma v1'de
    /// önerilmez (docs/decisions/launch-v1.md §6); örnek veride de çip yok.
    private static func openingChips(currency: String) -> [AsstChip] {
        var chips: [AsstChip] = []
        if !AIIntro.isUsed {
            chips.append(AsstQuestion.addCoffee(currency: currency).chip(systemImage: "cup.and.saucer"))
        }
        chips.append(AsstChip(title: String(localized: .assistantChipAddExpense), systemImage: "plus", action: .addTransaction))
        chips.append(AsstQuestion.whereSpent.chip())
        chips.append(AsstQuestion.extraForDebts(AsstDebtExtras.suggested(currency: currency), currency: currency).chip())
        return chips
    }

    /// Belge okuma kotadan bir mesaj düşer (yalnızca örnek veride; sayaç yerel).
    private func countMessage(_ store: AppStore) {
        lastStore = store
        store.countAssistantMessage()
    }

    /// Yerel senaryolu cevap (çip ve kart eylemleri): sırayla, 0,8–1,5 sn "yazıyor" sonrası.
    private func reply(delay: Double = Double.random(in: 0.8...1.5), _ work: @escaping () -> Void) {
        let gen = generation
        let previous = replyChain
        pendingReplies += 1
        bump()
        scrollTick &+= 1
        replyChain = Task { [weak self] in
            await previous?.value
            try? await Task.sleep(for: .seconds(delay))
            guard let self, gen == self.generation else { return }
            self.pendingReplies = max(0, self.pendingReplies - 1)
            work()
            self.bump()
            if !self.suppressAnnouncements { self.announceLatest() }
        }
    }

    /// Belge okuma: iskelet kart, süre sonunda sonuçla yer değiştirir.
    private func afterReading(_ delay: Double, _ work: @escaping () -> Void) {
        let gen = generation
        Task { [weak self] in
            try? await Task.sleep(for: .seconds(delay))
            guard let self, gen == self.generation else { return }
            work()
            self.bump()
            self.announceLatest()
        }
    }

    /// VoiceOver açıksa son kullanıcı mesajından sonra gelen asistan içeriğini duyurur.
    private func announceLatest() {
        guard UIAccessibility.isVoiceOverRunning else { return }
        let hidden = lastStore?.amountsHidden ?? false
        var parts: [String] = []
        scan: for message in messages.reversed() {
            switch message.body {
            case .userText, .userPhoto, .userFile, .greeting, .legal:
                break scan
            case .text(let source):
                parts.append(AsstText.plain(AsstText.resolve(source, hidden: hidden, spoken: true)))
            case .limit(let limit):
                parts.append(limit.topic.title)
            case .notice(let text):
                parts.append(text)
            case .failure(let failure):
                parts.append(failure.message)
            case .card(let card):
                switch card.kind {
                case .receiptError: parts.append(String(localized: .assistantCardReceiptErrorTitle))
                case .confirm, .goalDeposit, .debtPayment, .accountUpdate: parts.append(String(localized: .assistantAnnounceConfirmCard))
                case .simulation: parts.append(String(localized: .assistantAnnounceSimulationCard))
                case .suggestion: parts.append(String(localized: .assistantAnnounceSuggestionCard))
                case .spendingSummary, .budgetOverview, .debtsOverview, .goalsOverview, .portfolio:
                    parts.append(String(localized: .assistantAnnounceSummaryCard))
                case .support(let kind): parts.append(AsstSupportResources.spoken(kind))
                default: break
                }
            case .chips, .simulationNote:
                continue
            }
        }
        guard !parts.isEmpty else { return }
        UIAccessibility.post(notification: .announcement, argument: AsstText.sentences(parts.reversed()))
    }

    @discardableResult
    private func append(_ body: AsstBody) -> UUID {
        let message = AsstMessage(body: body)
        messages.append(message)
        bump()
        scrollTick &+= 1
        return message.id
    }

    private func replace(_ id: UUID, with bodies: [AsstBody]) {
        let new = bodies.map { AsstMessage(body: $0) }
        if let index = messages.firstIndex(where: { $0.id == id }) {
            messages.replaceSubrange(index...index, with: new)
        } else {
            messages.append(contentsOf: new)
        }
        bump()
        scrollTick &+= 1
    }

    private func mutate(_ id: UUID, _ change: (inout AsstMessage) -> Void) {
        guard let index = messages.firstIndex(where: { $0.id == id }) else { return }
        change(&messages[index])
        bump()
    }

    private func mutateCard(_ id: UUID, _ change: (inout AsstCard) -> Void) {
        mutate(id) { message in
            guard case .card(var card) = message.body else { return }
            change(&card)
            message.body = .card(card)
        }
    }

    private func setStatus(_ id: UUID, _ status: AsstCardStatus) {
        mutateCard(id) { $0.status = status }
    }

    private func markChipsUsed(_ id: UUID) {
        mutate(id) { message in
            switch message.body {
            case .chips(var set) where !set.persistent:
                set.used = true
                message.body = .chips(set)
            case .limit(var limit):
                limit.chips.used = true
                message.body = .limit(limit)
            default:
                break
            }
        }
    }

    private func isPending(_ id: UUID) -> Bool {
        card(id)?.status == .pending
    }

    private func card(_ id: UUID) -> AsstCard? {
        guard let message = messages.first(where: { $0.id == id }), case .card(let card) = message.body else { return nil }
        return card
    }

    private func cardKind(_ id: UUID) -> AsstCardKind? {
        card(id)?.kind
    }

    private func confirmData(_ id: UUID) -> AsstConfirm? {
        guard case .confirm(let confirm)? = cardKind(id) else { return nil }
        return confirm
    }

    private func bump() { revision &+= 1 }
}

// MARK: - Yapay zeka onayı

/// Kullanıcının asistanın yapay zekaya (Anthropic, Claude) bağlanmasına verdiği onay. Onay sunucuda tutulur ve orada
/// uygulanır (`AIConsentService`); cihazda yalnızca hesaba göre son bilinen durum (kabul edilen sürüm) durur.
enum AIConsent {
    /// Onay metninin sürümü; sunucudaki `chat.AIConsentVersion` ile aynı olmalı. Metin gönderilen veriyi değiştirecek
    /// biçimde güncellenirse ikisi birlikte artar.
    static let version = "2026-09-27"

    private static let prefix = "yb.aiConsent."

    private static var key: String { prefix + (AuthService.shared.user?.id ?? "anon") }

    /// Bu oturumda öğrenilen durum (kayıt yazılamasa da geçerli; ör. açılış argümanı aynı anahtarı gölgelediğinde).
    private static var session: [String: Bool] = [:]

    static var isGranted: Bool { session[key] ?? (UserDefaults.standard.string(forKey: key) == version) }

    /// Sunucu onayı yazdı.
    static func markGranted() {
        session[key] = true
        UserDefaults.standard.set(version, forKey: key)
    }

    /// Onay geri çekildi ya da sunucu bilmiyor; sonraki mesajda onay sayfası yeniden açılır.
    static func clear() {
        session[key] = false
        UserDefaults.standard.removeObject(forKey: key)
    }
}

/// Onayın cihazdaki kaydı: gerçekte hesaba göre `AIConsent` (UserDefaults), testlerde bellekte.
final class AIConsentCache {
    private let read: () -> Bool
    private let write: (Bool) -> Void

    init(read: @escaping () -> Bool, write: @escaping (Bool) -> Void) {
        self.read = read
        self.write = write
    }

    var isGranted: Bool { read() }
    func markGranted() { write(true) }
    func clear() { write(false) }

    static let standard = AIConsentCache(read: { AIConsent.isGranted },
                                         write: { $0 ? AIConsent.markGranted() : AIConsent.clear() })

    /// Testler: süreç genelindeki kayda dokunmaz (paralel test takımları birbirini etkilemesin).
    static func inMemory(_ granted: Bool = true) -> AIConsentCache {
        var value = granted
        return AIConsentCache(read: { value }, write: { value = $0 })
    }
}

/// İlk çalıştırma çipi (asistanla hareket eklemeyi gösteren örnek mesaj) bu cihazda hesaba göre bir kez gösterilir.
enum AIIntro {
    private static var key: String { "yb.aiIntro." + (AuthService.shared.user?.id ?? "anon") }

    static var isUsed: Bool { UserDefaults.standard.bool(forKey: key) }

    static func markUsed() { UserDefaults.standard.set(true, forKey: key) }

    /// Çip yeniden görünür (testler).
    static func reset() { UserDefaults.standard.removeObject(forKey: key) }
}
