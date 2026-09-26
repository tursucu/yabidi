import SwiftUI
import Observation
import UIKit

// MARK: - Sohbet öğeleri

/// Sohbetteki tek öğe (balon, çip satırı ya da AI kartı).
struct AsstMessage: Identifiable {
    let id = UUID()
    var date: Date = AppClock.now
    var body: AsstBody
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

    /// Asistana iş gönderen (kotadan düşen) eylemler.
    var needsQuota: Bool {
        switch self {
        case .send, .camera, .statementDemo: true
        default: false
        }
    }

    /// Kullanıcı adına cevap yazan (bir kez kullanılan) eylemler.
    var answers: Bool {
        switch self {
        case .send, .updateBalance, .keepBalance: true
        default: false
        }
    }
}

/// "Yatırım tavsiyesi veremem" türü sınır mesajı.
struct AsstLimit {
    enum Topic { case stock, investment, loan }
    var topic: Topic
    var chips: AsstChipSet
}

// MARK: - AI kartları

struct AsstCard {
    var kind: AsstCardKind
    var status: AsstCardStatus = .pending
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

    var signedAmount: Decimal { kind == .income ? amount : -amount }
    var installmentText: String? {
        guard let c = installmentCurrent, let t = installmentTotal else { return nil }
        return "Taksit \(c)/\(t)"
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

// MARK: - Model

/// Asistan sekmesinin sohbet durumu. Kabuk tek örnek oluşturur ve her ekrana ortamdan verir;
/// böylece sohbet sekme değişince kaybolmaz. Senaryolu (ağsız) bir sahte asistandır:
/// hiçbir kaydı "Onayla" olmadan yazmaz, tavsiye vermez; önce veriyi gösterir, sonra tek soru sorar.
@Observable
final class AssistantModel {
    private(set) var messages: [AsstMessage]
    /// Giriş çubuğundaki taslak (sekme değişince korunur).
    var draft = ""
    /// Bekleyen asistan cevabı sayısı ("yazıyor" göstergesi).
    private(set) var pendingReplies = 0
    /// Her değişiklikte artar (otomatik kaydırma ve animasyon için).
    private(set) var revision = 0
    /// Başarılı kayıtta artar (`.success` haptiği).
    private(set) var successTick = 0
    /// Sohbete yeni öğe eklendiğinde artar (en alta kaydırma; kart içi değişikliklerde artmaz).
    private(set) var scrollTick = 0
    /// İşlemi sunucuda süren kartlar (düğmede bekleme göstergesi).
    private(set) var busyCards: Set<UUID> = []

    func isBusy(_ messageID: UUID) -> Bool { busyCards.contains(messageID) }

    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var replyChain: Task<Void, Never>?
    @ObservationIgnored private var receiptReads = 0
    @ObservationIgnored private var editing: Editing?
    /// Duyurularda gizli modu bilmek için son kullanılan mağaza.
    @ObservationIgnored private weak var lastStore: AppStore?

    private struct Editing {
        let messageID: UUID
        let itemID: UUID
        let knownTransactions: Set<UUID>
    }

    var isTyping: Bool { pendingReplies > 0 }

    init() {
        messages = Self.openingMessages()
    }

    // MARK: Sohbet

    /// Pusula düğmesi: yeni sohbet.
    func newConversation() {
        generation += 1
        replyChain?.cancel()
        replyChain = nil
        pendingReplies = 0
        editing = nil
        draft = ""
        messages = Self.openingMessages()
        bump()
        scrollTick &+= 1
    }

    /// Ücretsiz planda aylık mesaj kotası dolmadıysa true.
    func canSend(_ store: AppStore) -> Bool {
        store.isPremium || store.aiMessagesUsed < store.aiMessagesLimit
    }

    /// Kullanıcı mesajı gönderir (`text` nil ise taslak gönderilir).
    func send(_ text: String? = nil, store: AppStore) {
        let raw = text ?? draft
        let message = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !message.isEmpty, canSend(store) else { return }
        if text == nil { draft = "" }
        append(.userText(message))
        countMessage(store)
        let intent = AsstParser.intent(for: message)
        reply { [weak self] in self?.respond(to: intent, store: store) }
    }

    /// Çip dokunuşu.
    func tap(_ chip: AsstChip, in messageID: UUID, store: AppStore, router: Router) {
        if chip.action.needsQuota && !canSend(store) { return }
        if chip.action.answers { markChipsUsed(messageID) }
        switch chip.action {
        case .send(let text):
            send(text ?? chip.title, store: store)
        case .addTransaction:
            router.present(.addTransaction())
        case .camera:
            router.presentFullScreen(.camera)
        case .statementDemo:
            receiveStatement(AsstFile(name: "Ekstre_Eylul.pdf", detail: String(localized: "3 sayfa · 412 KB")), store: store)
        case .updateBalance(let accountID, let amount):
            append(.userText(chip.title))
            updateBalance(accountID, to: amount, store: store, router: router)
        case .keepBalance:
            append(.userText(chip.title))
            reply { [weak self] in self?.append(.text(String(localized: "Tamam, bakiyeyi değiştirmedim."))) }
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
        }
    }

    // MARK: Belge okuma

    /// Fiş, ekstre ve belge okuma bugün yalnızca örnek verilerde (sahte sonuçlarla) çalışır. Gerçek veride
    /// sahte hareket eklenmesin diye kapalıdır; gerçek okuma API'deki yapay zekayla gelecek.
    static var documentReadingAvailable: Bool { Capabilities.documentReading }

    /// Gerçek modda belge istenince: kotadan düşmez, ne yapılabileceğini söyler.
    private func explainDocumentReadingLater() {
        reply { [weak self] in
            self?.append(.text(String(localized: "Fiş ve ekstre okuma yakında geliyor. Şimdilik harcamayı yazarak ekleyebilirsin, örneğin “kahve 85 lira ekle”.")))
            self?.append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: "Formu aç"), systemImage: "plus", action: .addTransaction),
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
                router.showToast(String(localized: "Kaydedildi")) { [weak self] in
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
                            installmentCurrent: item.installmentCurrent, installmentTotal: item.installmentTotal)
        }
        let ids = forms.map(\.id)
        run(messageID, router: router, work: {
            try await store.perform(.addTransactions(forms))
        }, then: { [weak self] in
            guard let self else { return }
            self.setStatus(messageID, .saved(ids))
            self.successTick += 1
            let toast = ids.count == 1 ? String(localized: "Kaydedildi") : String(localized: "\(ids.count) hareket kaydedildi")
            router.showToast(toast) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.deleteTransactions(ids))
                    self?.setStatus(messageID, .pending)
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
            self?.append(.text(String(localized: "Kart bakiyesini ekstreye göre **\(AsstText.money(debt))** olarak güncelleyeyim mi?")))
            self?.append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: "Güncelle"), systemImage: nil, action: .updateBalance(account: accountID, amount: debt)),
                AsstChip(title: String(localized: "Şimdi değil"), systemImage: nil, action: .keepBalance),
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
    }

    /// Sheet kapandı: düzenleme takibi biter.
    func endEditing() { editing = nil }

    func cancel(_ messageID: UUID) {
        guard isPending(messageID) else { return }
        if editing?.messageID == messageID { editing = nil }
        setStatus(messageID, .cancelled)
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
            router.showToast(String(localized: "Plan güncellendi")) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    try await store.perform(.setDebtPlan(strategy: nil, monthlyBudget: previous))
                    self?.setStatus(messageID, .pending)
                }
            }
        })
    }

    /// Simülasyon: "Başka tutar dene" — tutar çipleri.
    func tryOtherAmount(_ messageID: UUID) {
        guard case .simulation(var sim)? = cardKind(messageID), !sim.askedOther else { return }
        sim.askedOther = true
        mutateCard(messageID) { $0.kind = .simulation(sim) }
        let amounts = ([500, 1_000, 2_000] as [Decimal]).filter { $0 != sim.extra }.prefix(2)
        reply(delay: 0.7) { [weak self] in
            self?.append(.text(String(localized: "Hangi tutarı deneyelim?")))
            self?.append(.chips(AsstChipSet(chips: amounts.map { amount in
                let money = Fmt.money(amount, decimals: false)
                return AsstChip(title: String(localized: "Ayda \(money) fazla"), systemImage: nil,
                                action: .send(String(localized: "Borçlarıma ayda \(money) fazla ayırsam?")))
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
            router.showToast(String(localized: "Bütçe güncellendi")) { [weak self] in
                router.performInBackground(announceDemo: true) {
                    if let previous {
                        try await store.perform(.setBudget(category: suggestion.category, limit: previous))
                    } else {
                        try await store.perform(.deleteBudget(suggestion.category))
                    }
                    self?.setStatus(messageID, .pending)
                }
            }
        })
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

    func dismissSuggestion(_ messageID: UUID) { setStatus(messageID, .dismissed) }

    // MARK: - Cevaplar

    private func respond(to intent: AsstIntent, store: AppStore) {
        switch intent {
        case .expenses(let parsed, let dayOffset, let hint):
            respondExpenses(parsed, dayOffset: dayOffset, hint: hint, store: store)
        case .simulation(let extra):
            respondSimulation(extra, store: store)
        case .debtPayment(let hint):
            respondDebtPayment(hint, store: store)
        case .budgetSet(let category, let amount):
            respondBudgetSet(category, amount: amount, store: store)
        case .goalDeposit(let amount, let text):
            respondGoalDeposit(amount, text: text, store: store)
        case .summary:
            respondSummary(store)
        case .debts:
            respondDebts(store)
        case .budget:
            respondBudget(store)
        case .goals:
            respondGoals(store)
        case .portfolio:
            respondPortfolio(store)
        case .limit(let topic):
            respondLimit(topic)
        case .receiptHelp where !Self.documentReadingAvailable, .statementHelp where !Self.documentReadingAvailable:
            append(.text(String(localized: "Fiş ve ekstre okuma yakında geliyor. Şimdilik harcamayı yazarak ekleyebilirsin, örneğin “kahve 85 lira ekle”.")))
        case .receiptHelp:
            append(.text(String(localized: "Fişin fotoğrafını çek ya da galeriden seç; tutarı, yeri ve tarihi okuyup onayına sunarım.")))
            append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: "Fotoğraf çek"), systemImage: "camera", action: .camera),
            ])))
        case .statementHelp:
            append(.text(String(localized: "Ekstre PDF’ini “+” > Dosya seç ile gönderebilirsin. Kayıtlı hareketleri ayırır, yenileri onayına sunarım.")))
            append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: "Ekstre yükle"), systemImage: "doc.text", action: .statementDemo),
            ])))
        case .addHelp:
            append(.text(String(localized: "Ne harcadığını tutarıyla yaz, örneğin “kahve 85 lira ekle” ya da “dün markete 450 TL, taksiye 180 TL verdim”. İstersen formu da açabilirim.")))
            append(.chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: "Formu aç"), systemImage: "plus", action: .addTransaction),
            ])))
        case .greeting:
            append(.text(Self.documentReadingAvailable
                ? String(localized: "Merhaba! Harcama ekleyebilir, fiş ya da ekstre okuyabilir, bu ayın özetini çıkarabilirim. Nereden başlayalım?")
                : String(localized: "Merhaba! Harcama ekleyebilir, bütçeni ve bu ayın özetini gösterebilirim. Nereden başlayalım?")))
            append(.chips(AsstChipSet(chips: Self.questionChips())))
        case .thanks:
            append(.text(String(localized: "Rica ederim. Başka bir şey olursa buradayım.")))
        case .unknown:
            append(.text(String(localized: "Bunu tam anlayamadım. Harcama eklemek için tutarıyla yazabilirsin, örneğin “kahve 85 lira ekle”. Şunları da sorabilirsin:")))
            append(.chips(AsstChipSet(chips: Self.questionChips())))
        }
    }

    private func respondExpenses(_ parsed: [AsstParsedItem], dayOffset: Int, hint: AsstAccountHint?, store: AppStore) {
        let date = AppClock.calendar.date(byAdding: .day, value: dayOffset, to: AppClock.now) ?? AppClock.now
        let items = parsed.map { p in
            AsstItem(title: p.title, amount: p.amount, kind: p.kind, category: p.category,
                     accountID: Self.account(for: p, hint: hint, store: store), date: date)
        }
        guard !items.isEmpty else { return }
        if items.count > 1 {
            if items.allSatisfy({ $0.kind == .expense }) {
                append(.text(String(localized: "**\(items.count)** harcama buldum.")))
            } else {
                append(.text(String(localized: "**\(items.count)** hareket buldum.")))
            }
        }
        append(.card(AsstCard(kind: .confirm(AsstConfirm(origin: .typed, items: items, selected: Set(items.map(\.id)),
                                                         isMulti: items.count > 1)))))
    }

    /// "Ayda X fazla ödesem?": kayıtlı plan görünümde, ek ödemeli planı sunucu hesaplar (`debtPlan(extraMonthly:)`).
    private func respondSimulation(_ extra: Decimal, store: AppStore) {
        guard !store.openDebts.isEmpty, let current = store.debtPlan else {
            append(.text(String(localized: "Kayıtlı bir borcun görünmüyor. Borç eklersen ödeme planını birlikte hesaplayabiliriz.")))
            return
        }
        let gen = generation
        pendingReplies += 1
        bump()
        Task { [weak self] in
            let proposed = try? await store.simulateDebtPlan(DebtPlanRequest(extraMonthly: extra))
            guard let self, gen == self.generation else { return }
            self.pendingReplies = max(0, self.pendingReplies - 1)
            if let proposed {
                self.append(.card(AsstCard(kind: .simulation(AsstSimulation(extra: extra, current: current, proposed: proposed)))))
            } else {
                self.append(.text(String(localized: "Planı şu an hesaplayamadım. Biraz sonra tekrar dener misin?")))
            }
            self.bump()
            self.announceLatest()
        }
    }

    private func respondDebtPayment(_ hint: AsstAccountHint?, store: AppStore) {
        let debts = store.openDebts
        var target: Account?
        switch hint {
        case .card: target = debts.first { $0.kind == .creditCard }
        case .loan: target = debts.first { $0.kind == .loan }
        default: target = nil
        }
        if target == nil {
            target = store.upcomingPayments.first.flatMap { store.account($0.accountID) } ?? debts.first
        }
        guard let target else {
            append(.text(String(localized: "Kayıtlı bir borcun görünmüyor.")))
            return
        }
        append(.text(String(localized: "Borç ödemesini kaydetmek için **\(target.name)** ödeme ekranını açabilirim; tutarı ve hesabı orada onaylarsın.")))
        append(.chips(AsstChipSet(chips: [
            AsstChip(title: String(localized: "Ödeme kaydet"), systemImage: "creditcard", action: .openPayment(target.id)),
        ])))
    }

    private func respondSummary(_ store: AppStore) {
        let month = store.currentMonth
        let monthName = Fmt.monthName(month) + "’" + AsstTurkish.locativeSuffix(month: month)
        let top = Category.expenseCases.map { ($0, store.spent($0)) }.filter { $0.1 > 0 }.max { $0.1 < $1.1 }
        if let top {
            append(.text(String(localized: "\(monthName) **\(AsstText.money(store.monthExpense))** harcadın; en büyük kalem **\(top.0.title)**.")))
        } else {
            append(.text(String(localized: "\(monthName) henüz harcama kaydın yok.")))
        }
        append(.card(AsstCard(kind: .spendingSummary)))
    }

    private func respondDebts(_ store: AppStore) {
        guard store.liabilitiesTotal > 0, let plan = store.debtPlan else {
            append(.text(String(localized: "Kayıtlı bir borcun görünmüyor.")))
            return
        }
        var lines = [String(localized: "Toplam borcun **\(AsstText.money(store.liabilitiesTotal))**. Ayda **\(AsstText.money(store.debtMonthlyBudget, decimals: false))** ödemeyle borçsuz olma tarihi **\(Fmt.monthYear(plan.debtFreeDate))**.")]
        if let next = store.upcomingPayments.first {
            lines.append("- " + String(localized: "Sıradaki ödeme: \(next.title), \(Fmt.dayMonth(next.date)), **\(AsstText.money(next.amount))**"))
        }
        lines.append("- " + String(localized: "Tahmini toplam faiz: **≈ \(AsstText.money(plan.totalInterest.rounded(0), decimals: false))**"))
        append(.text(lines.joined(separator: "\n")))
        append(.simulationNote)
        append(.chips(AsstChipSet(chips: [
            AsstChip(title: String(localized: "Borçlarıma \(Fmt.money(1_000, decimals: false)) fazla ayırsam?")),
            AsstChip(title: String(localized: "Borç planını aç"), systemImage: "list.bullet", action: .openDebts),
        ])))
    }

    private func respondBudget(_ store: AppStore) {
        let month = Fmt.monthName(store.currentMonth)
        var lines = [String(localized: "\(month) bütçen **\(AsstText.money(store.budgetLimitTotal, decimals: false))**; **\(AsstText.money(store.budgetSpentTotal))** harcandı, **\(AsstText.money(store.budgetRemaining))** kaldı.")]
        let statuses = store.budgetStatuses
        for s in statuses.filter({ $0.state == .over }).sorted(by: { $0.progress > $1.progress }).prefix(2) {
            // Aşım: sunucunun kalan tutarı (eksi) işaretsiz gösterilir.
            lines.append("- " + String(localized: "\(s.category.title) **\(AsstText.money(s.remaining, decimals: false))** aştı"))
        }
        for s in statuses.filter({ $0.state == .warning }).sorted(by: { $0.progress > $1.progress }).prefix(2) {
            lines.append("- " + String(localized: "\(s.category.title) \(Fmt.percent(s.progress * 100)) doldu, **\(AsstText.money(s.remaining, decimals: false))** kaldı"))
        }
        append(.text(lines.joined(separator: "\n")))
        if let over = store.topBudgetAlert.over, let suggested = over.suggestedLimit {
            append(.card(AsstCard(kind: .suggestion(AsstSuggestion(reason: .over, category: over.category, limit: over.limit,
                                                                   spent: over.spent, progress: over.progress, state: over.state,
                                                                   newLimit: suggested)))))
        }
    }

    private func respondBudgetSet(_ category: Category, amount: Decimal, store: AppStore) {
        let spent = store.spent(category)
        let current = store.budgets.first { $0.category == category }?.limit
        let status = store.budgetStatuses.first { $0.category == category }
        if let current {
            append(.text(String(localized: "\(category.title) bütçen **\(AsstText.money(current, decimals: false))**; bu ay **\(AsstText.money(spent))** harcandı.")))
        } else {
            append(.text(String(localized: "\(category.title) için bütçe yok; bu ay **\(AsstText.money(spent))** harcandı.")))
        }
        append(.card(AsstCard(kind: .suggestion(AsstSuggestion(reason: .requested, category: category, limit: current ?? 0,
                                                               spent: spent, progress: status?.progress ?? 0,
                                                               state: status?.state ?? .normal, newLimit: amount)))))
    }

    private func respondGoalDeposit(_ amount: Decimal, text: String, store: AppStore) {
        let goals = store.activeGoals
        let named = goals.first { goal in
            AsstParser.fold(goal.name.lowercased(with: Fmt.locale))
                .split(separator: " ")
                .contains { $0.count >= 4 && text.contains($0.prefix(5)) }
        }
        guard let goal = named ?? goals.first else {
            append(.text(String(localized: "Aktif bir hedefin yok.")))
            return
        }
        append(.text(String(localized: "**\(goal.name)** hedefinde **\(AsstText.money(goal.saved, decimals: false)) / \(AsstText.money(goal.target, decimals: false))** birikmiş. **\(AsstText.money(amount, decimals: amount.rounded(0) != amount))** eklemek için para ekleme ekranını açabilirim; orada onaylarsın.")))
        append(.chips(AsstChipSet(chips: [
            AsstChip(title: String(localized: "Para ekle"), systemImage: "plus", action: .openAddMoney(goal.id)),
        ])))
    }

    private func respondGoals(_ store: AppStore) {
        let goals = store.activeGoals
        guard !goals.isEmpty else {
            append(.text(String(localized: "Aktif bir hedefin yok.")))
            append(.chips(AsstChipSet(chips: [AsstChip(title: String(localized: "Hedeflere git"), systemImage: "target", action: .openGoals)])))
            return
        }
        var lines = [String(localized: "Aktif **\(goals.count)** hedefin var; bu ay **\(AsstText.money(store.savedThisMonth, decimals: false))** ayırdın.")]
        for g in goals {
            let progress = store.goalStatus(g.id)?.progress ?? 0
            lines.append("- " + String(localized: "\(g.name): **\(AsstText.money(g.saved, decimals: false)) / \(AsstText.money(g.target, decimals: false))** (\(Fmt.percent(progress * 100)))"))
        }
        append(.text(lines.joined(separator: "\n")))
        append(.chips(AsstChipSet(chips: [AsstChip(title: String(localized: "Hedeflere git"), systemImage: "target", action: .openGoals)])))
    }

    private func respondPortfolio(_ store: AppStore) {
        let assets = store.assetAccounts.filter { $0.balance > 0 }.sorted { $0.balance > $1.balance }
        let total = store.assetsTotal
        guard total > 0 else {
            append(.text(String(localized: "Kayıtlı bir varlık hesabın görünmüyor.")))
            return
        }
        var lines = [String(localized: "Varlıklarının toplamı **\(AsstText.money(total))**.")]
        for a in assets {
            // Varlıklar toplamındaki pay sunucudan.
            let share = (store.accountStat(a.id)?.assetShare ?? 0) * 100
            lines.append("- " + String(localized: "\(a.name): **\(AsstText.money(a.balance, decimals: false))** (\(Fmt.percent(share)))"))
        }
        if let investment = assets.first(where: { $0.kind == .investment }), let change = investment.monthChangePercent {
            let percent = Fmt.percent(abs(change), fraction: 1)
            lines.append(change >= 0
                ? String(localized: "\(investment.name) bu ay **\(percent)** arttı.")
                : String(localized: "\(investment.name) bu ay **\(percent)** azaldı."))
        }
        append(.text(lines.joined(separator: "\n")))
        append(.chips(AsstChipSet(chips: [AsstChip(title: String(localized: "Hesaplarım"), systemImage: "wallet.bifold", action: .openAccounts)])))
    }

    private func respondLimit(_ topic: AsstLimit.Topic) {
        let chips: [AsstChip] = switch topic {
        case .stock, .investment:
            [AsstChip(title: String(localized: "Portföy dağılımım")), AsstChip(title: String(localized: "Birikim hedeflerim"))]
        case .loan:
            [AsstChip(title: String(localized: "Borçlarım ne durumda?")), AsstChip(title: String(localized: "Bütçem nasıl?"))]
        }
        append(.limit(AsstLimit(topic: topic, chips: AsstChipSet(chips: chips))))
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
        let summary = String(localized: "Fişi okudum: **Mahalle Market**, 12 kalem, toplam **\(AsstText.money(amount))**. Kartla ödenmiş görünüyor.")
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
        let cardName = card?.name ?? "Kart"
        var lines = [
            String(localized: "\(cardName) \(Fmt.monthName(month)) ekstresini okudum."),
            "- " + String(localized: "\(total) hareketin \(AsstTurkish.possessive(known)) zaten kayıtlıydı"),
            "- " + String(localized: "\(items.count) yeni hareket buldum"),
        ]
        if let card {
            if let due = card.nextPaymentDate {
                lines.append("- " + String(localized: "Dönem borcu **\(AsstText.money(card.balance))**, son ödeme **\(Fmt.dayMonth(due))**"))
            } else {
                lines.append("- " + String(localized: "Dönem borcu **\(AsstText.money(card.balance))**"))
            }
        }
        let confirm = AsstConfirm(origin: .statement, items: items, selected: Set(items.filter { !$0.needsReview }.map(\.id)),
                                  isMulti: true,
                                  reviewNote: String(localized: "Nakit avansı ayrı borç olarak izlemek daha net olabilir; seçmedim."),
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
            router.showToast(String(localized: "Bakiye güncellendi"), undo: router.undo {
                try await store.perform(.restoreAccount(original))
            })
            self.reply(delay: 0.8) { [weak self] in
                self?.append(.text(String(localized: "\(name) bakiyesini **\(AsstText.money(amount))** olarak güncelledim.")))
                self?.append(.chips(AsstChipSet(chips: [
                    AsstChip(title: String(localized: "Borç detayını aç"), systemImage: "creditcard", action: .openDebtDetail(accountID)),
                ])))
            }
        }
    }

    // MARK: - Yardımcılar

    private static func openingMessages() -> [AsstMessage] {
        [
            AsstMessage(body: .greeting),
            AsstMessage(body: .legal),
            AsstMessage(body: .chips(AsstChipSet(chips: openingChips(), persistent: true))),
            AsstMessage(body: .card(AsstCard(kind: .monthOverview))),
        ]
    }

    /// Belge okuma yalnızca örnek verilerde açık olduğu için fiş ve ekstre çipleri gerçek modda gösterilmez.
    private static func openingChips() -> [AsstChip] {
        var chips = [AsstChip(title: String(localized: "Harcama ekle"), systemImage: "plus", action: .addTransaction)]
        if documentReadingAvailable {
            chips.append(AsstChip(title: String(localized: "Fiş gönder"), systemImage: "camera", action: .camera))
            chips.append(AsstChip(title: String(localized: "Ekstre yükle"), systemImage: "doc.text", action: .statementDemo))
        }
        chips.append(AsstChip(title: String(localized: "Bu ay nereye harcadım?")))
        chips.append(AsstChip(title: String(localized: "Borçlarıma \(Fmt.money(1_000, decimals: false)) fazla ayırsam?")))
        return chips
    }

    private static func questionChips() -> [AsstChip] {
        [
            AsstChip(title: String(localized: "Bu ay nereye harcadım?")),
            AsstChip(title: String(localized: "Bütçem nasıl?")),
            AsstChip(title: String(localized: "Borçlarıma \(Fmt.money(1_000, decimals: false)) fazla ayırsam?")),
        ]
    }

    /// Yazılan harcamanın hesabı: açıkça söylenen, yoksa kira/fatura → banka, küçük tutar → nakit, büyük → kart.
    private static func account(for item: AsstParsedItem, hint: AsstAccountHint?, store: AppStore) -> UUID? {
        let banks = store.activeAccounts.filter { $0.kind == .bank }
        let cash = store.activeAccounts.first { $0.kind == .cash }
        let card = store.activeAccounts.first { $0.kind == .creditCard }
        if item.kind == .income { return banks.first?.id ?? cash?.id }
        switch hint {
        case .card: return (card ?? cash)?.id
        case .cash: return (cash ?? banks.first)?.id
        case .bank, .loan: return (banks.first ?? cash)?.id
        case nil: break
        }
        if item.category == .home || item.category == .bills { return (banks.first ?? cash)?.id }
        if item.amount <= 500 { return (cash ?? banks.first)?.id }
        return (card ?? banks.first ?? cash)?.id
    }

    /// Kotadan bir mesaj düşer (sayaç yerel; sohbet sunucusu bağlanınca sunucu sayar).
    private func countMessage(_ store: AppStore) {
        lastStore = store
        store.countAssistantMessage()
    }

    /// Asistan cevabı: sırayla, 0,8–1,5 sn "yazıyor" sonrası.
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
            self.announceLatest()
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
                parts.append(limit.topic == .loan ? String(localized: "Kredi başvurusu yapamam") : String(localized: "Yatırım tavsiyesi veremem"))
            case .card(let card):
                switch card.kind {
                case .receiptError: parts.append(String(localized: "Fişi okuyamadım"))
                case .confirm: parts.append(String(localized: "Onay kartı"))
                case .simulation: parts.append(String(localized: "Simülasyon kartı"))
                case .suggestion: parts.append(String(localized: "Öneri kartı"))
                case .spendingSummary: parts.append(String(localized: "Özet kartı"))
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
        guard let message = messages.first(where: { $0.id == id }), case .card(let card) = message.body else { return false }
        return card.status == .pending
    }

    private func cardKind(_ id: UUID) -> AsstCardKind? {
        guard let message = messages.first(where: { $0.id == id }), case .card(let card) = message.body else { return nil }
        return card.kind
    }

    private func confirmData(_ id: UUID) -> AsstConfirm? {
        guard case .confirm(let confirm)? = cardKind(id) else { return nil }
        return confirm
    }

    private func bump() { revision &+= 1 }
}
