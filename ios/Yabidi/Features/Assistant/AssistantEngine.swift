import Foundation
import os

// Asistanın "beyni" bir motorun arkasındadır (`AssistantEngine`):
// - `RemoteAssistantEngine`: gerçek veride sohbet sunucuda, Claude'la yürür (`POST /v1/chat`, NDJSON akışı).
// - `LocalAssistantEngine`: cihazdaki kural tabanlı çözümleyici. Örnek veride (ağsız) ve sunucuya ulaşılamayınca yedek.
// İki motor da aynı çıktıyı üretir: akan metin, kart/çip gibi öğeler ve tur sonu. `AssistantModel` çıktıyı sohbete
// yazar; rakamlar ya sunucunun hesapladığı araç girdisinden ya da sunucunun görünümünden gelir, telefonda hesaplanmaz.

// MARK: - Çıktı ve hatalar

/// Motorun bir tur boyunca ürettiği parça.
enum AssistantOutput {
    /// Metin parçası (tutarlar `⟪⟫` belirtecinde). Yeni metin bloğu "\n\n" ile başlar.
    case text(String)
    /// Kart, çip, sınır mesajı ya da tam metin balonu (yerel motor).
    case item(AsstBody)
    /// Tur bitti. Sunucu turu kaydettiyse mesaj kimliği ("Bildir" için) ve durma nedeni gelir.
    case finished(messageID: String?, stopReason: ChatStopReason?)
}

/// Motorun turu tamamlayamadığı durumlar; `AssistantModel` her birinde ne gösterileceğine karar verir.
enum AssistantEngineError: Error, Equatable {
    /// Aylık ücretsiz mesaj hakkı doldu (HTTP 402). Mesaj gönderilmedi, sayılmadı.
    case quotaExceeded(ChatQuotaExceeded)
    /// Asistan kapalı (`ai_unavailable`) ya da sunucuya ulaşılamadı ve henüz hiçbir şey gösterilmedi: yerel motora düşülür.
    case unavailable
    /// Sunucuda yapay zeka onayı yok ya da geri çekildi (403 `ai_consent_required`): mesaj gönderilmedi, onay yeniden istenir.
    case consentRequired
    /// Cevap alınamadı ya da yarıda kesildi. `retryable` ise "Tekrar dene" gösterilir; `partial` gelen metin kalır.
    case failed(message: String, retryable: Bool, partial: Bool)
}

/// Sohbetin beyni. Tek tur aynı anda çalışır (sıra `AssistantModel`'dedir).
protocol AssistantEngine: AnyObject {
    /// Sunucudaki yapay zekaya bağlı mı (onay ekranı, "Bildir", sayaç bunu sorar).
    var isRemote: Bool { get }
    /// Sunucudaki sohbetin kimliği (ilk tur bitince gelir); yerel motorda nil.
    var conversationID: String? { get }
    /// Kullanıcı mesajına cevap üretir. Akış hata fırlatırsa `AssistantEngineError`'dır; iptal edilirse sessizce biter.
    func respond(to prompt: AssistantPrompt, store: AppStore) -> AsyncThrowingStream<AssistantOutput, any Error>
    /// Kartla yapılan işlem (onay, vazgeç, geri al) sunucuya bildirilir; model bir sonraki mesajda bunu bilir.
    func record(_ event: ChatAppEvent)
    /// "Yeni sohbet": sunucudaki sohbet bırakılır, bekleyen olaylar silinir.
    func reset()
}

extension AssistantEngine {
    func respond(to message: String, store: AppStore) -> AsyncThrowingStream<AssistantOutput, any Error> {
        respond(to: AssistantPrompt(text: message), store: store)
    }
}

/// Motora giden kullanıcı mesajı.
struct AssistantPrompt {
    var text: String
    /// Hazır sorunun niyeti (çip, `AsstQuestion`): cihazdaki asistan metni çözmeden onu cevaplar (arayüz dili ne
    /// olursa olsun); sunucu motoru yok sayar, Claude metni okur.
    var intent: AsstIntent? = nil
    /// Kurulumdaki örnek mesaj (ilk çalıştırma çipi): sunucu kullanıcı başına bir kez kotadan düşürmez.
    var intro = false
    /// Fiş ya da ekstrenin telefonda okunmuş, maskelenmiş metni (`DocumentReader`); yalnızca sunucudaki asistan okur.
    var attachments: [ChatAttachment] = []
}

// MARK: - Uzak motor (Claude)

/// `POST /v1/chat` akışını okur ve olayları sohbet öğelerine çevirir (`AsstToolCards`).
/// - `text` parçaları olduğu gibi akar; `tool` olayları kart, çip ya da ekran bağlantısı olur. Tanınmayan araç yok sayılır.
/// - `usage` saklanır, `ping` ve `memory` yok sayılır; `done` sohbet kimliğini verir ve turu bitirir.
/// - `error` ya da ağ hatası: hiçbir şey gelmeden olduysa ve asistan kapalıysa/ulaşılamıyorsa `.unavailable`
///   (yerel motora düşülür); yoksa `.failed` (yarıda kesildiyse gelen metin kalır, "Tekrar dene").
/// - 402 `ai_quota_exceeded`: `.quotaExceeded`. 404 (sohbet silinmiş): kimlik bırakılır, yeni sohbetle bir kez daha denenir.
/// - Kart olayları tur sürerken ya da sohbet kimliği yokken bekler; tur bitince ayrı istekle (model çağrılmaz) ya da
///   sonraki mesajla birlikte gider. Sunucu bir sohbette aynı anda tek istek kabul eder (409), bu yüzden istekler sıralıdır.
final class RemoteAssistantEngine: AssistantEngine {
    typealias Transport = @MainActor (ChatRequest) -> AsyncThrowingStream<ChatEvent, any Error>

    let isRemote = true
    private(set) var conversationID: String?
    /// Son turun token toplamı (günlük ve testler için).
    private(set) var lastUsage: ChatUsage?

    private let transport: Transport
    private let locale: () -> String
    /// Gönderilmeyi bekleyen kart olayları.
    private(set) var pendingEvents: [ChatAppEvent] = []
    private var turnActive = false
    private var eventTask: Task<Void, Never>?
    private var generation = 0

    private static let log = Logger(subsystem: "com.yabidi.app", category: "chat")

    init(transport: @escaping Transport = { ChatStreamClient.shared.send($0) },
         locale: @escaping () -> String = { AsstLanguage.chatLocale }) {
        self.transport = transport
        self.locale = locale
    }

    func respond(to prompt: AssistantPrompt, store: AppStore) -> AsyncThrowingStream<AssistantOutput, any Error> {
        let (stream, continuation) = AsyncThrowingStream.makeStream(of: AssistantOutput.self)
        let generation = self.generation
        let task = Task { [weak self] in
            guard let self else {
                continuation.finish()
                return
            }
            // Önceki olay isteği bitsin (sunucu sohbeti kilitler).
            await self.eventTask?.value
            do {
                try await self.run(prompt, store: store, generation: generation, into: continuation)
                continuation.finish()
            } catch {
                continuation.finish(throwing: error)
            }
            // Tur sürerken gelen kart olayları.
            self.flushEvents()
        }
        continuation.onTermination = { _ in task.cancel() }
        return stream
    }

    func record(_ event: ChatAppEvent) {
        pendingEvents.append(event)
        flushEvents()
    }

    func reset() {
        generation += 1
        conversationID = nil
        pendingEvents = []
        lastUsage = nil
    }

    // MARK: Tur

    private func run(_ prompt: AssistantPrompt, store: AppStore, generation: Int,
                     into continuation: AsyncThrowingStream<AssistantOutput, any Error>.Continuation) async throws {
        var retriedAsNew = false
        while true {
            let events = pendingEvents
            pendingEvents = []
            var request = ChatRequest(conversationId: conversationID, message: prompt.text, attachments: prompt.attachments,
                                      events: events.isEmpty ? nil : events, locale: locale())
            request.intro = prompt.intro ? true : nil
            var started = false
            turnActive = true
            defer { turnActive = false }
            do {
                for try await event in transport(request) {
                    guard generation == self.generation, !Task.isCancelled else { return }
                    switch event {
                    case .text(let delta):
                        started = true
                        continuation.yield(.text(delta))
                    case .tool(let call):
                        guard let body = AsstToolCards.body(for: call, store: store,
                                                            fromDocument: !prompt.attachments.isEmpty) else { continue }
                        started = true
                        continuation.yield(.item(body))
                    case .usage(let usage):
                        lastUsage = usage
                        Self.log.debug("sohbet turu: \(usage.input) giriş, \(usage.output) çıkış, \(usage.cacheRead) önbellek")
                    case .done(let done):
                        conversationID = done.conversationId
                        continuation.yield(.finished(messageID: done.messageId, stopReason: done.stopReason))
                        return
                    case .error(let error):
                        if !started && (error.code == "ai_unavailable") { throw AssistantEngineError.unavailable }
                        throw AssistantEngineError.failed(message: error.errorDescription ?? Self.genericFailure,
                                                          retryable: true, partial: started)
                    case .toolRequest, .memory, .ping, .unknown:
                        // Eski sürümün veri aracı isteği yeni turlarda gelmez; hafıza ve ping gösterilmez.
                        continue
                    }
                }
                // ChatStreamClient `done`/`error` olmadan biten akışı hata sayar; buraya düşmemeli.
                throw started ? AssistantEngineError.failed(message: Self.interrupted, retryable: true, partial: true)
                              : AssistantEngineError.unavailable
            } catch let error as AssistantEngineError {
                pendingEvents.insert(contentsOf: events, at: 0)
                throw error
            } catch {
                if case APIError.server(let code, let status) = error, status == 404, code == "not_found",
                   conversationID != nil, !retriedAsNew, !started {
                    // Sohbet sunucuda silinmiş (ör. geçmiş silindi): yeni sohbetle bir kez daha.
                    conversationID = nil
                    retriedAsNew = true
                    continue
                }
                guard let mapped = Self.map(error, started: started) else { return }
                pendingEvents.insert(contentsOf: events, at: 0)
                throw mapped
            }
        }
    }

    /// Taşıma hatasını motor hatasına çevirir; iptalde nil (sessizce biter).
    static func map(_ error: any Error, started: Bool) -> AssistantEngineError? {
        switch error {
        case let quota as ChatQuotaExceeded:
            return .quotaExceeded(quota)
        case is CancellationError, APIError.cancelled:
            return nil
        case APIError.network, APIError.invalidResponse:
            return started ? .failed(message: interrupted, retryable: true, partial: true) : .unavailable
        case APIError.server(let code, let status):
            if code == "ai_quota_exceeded" || status == 402 { return .quotaExceeded(ChatQuotaExceeded()) }
            if code == "ai_consent_required" { return .consentRequired }
            if !started && (code == "ai_unavailable" || [502, 503, 504].contains(status)) { return .unavailable }
            let message = APIError.server(code: code, status: status).errorDescription ?? genericFailure
            // Uzun mesaj ve büyük ek aynen gönderilince yine reddedilir: "Tekrar dene" yok.
            let retryable = code != "message_too_long" && code != "attachment_too_large"
            return .failed(message: message, retryable: retryable, partial: started)
        case APIError.signedOut:
            return .failed(message: APIError.signedOut.errorDescription ?? genericFailure, retryable: false, partial: started)
        default:
            return .failed(message: started ? interrupted : genericFailure, retryable: true, partial: started)
        }
    }

    static var genericFailure: String { String(localized: .errorAssistantFailed) }
    static var interrupted: String { String(localized: .assistantErrorInterrupted) }

    // MARK: Kart olayları

    /// Bekleyen olaylar, tur yokken ve sohbet kimliği varken tek istekle gider (model çağrılmaz, kotadan düşmez).
    private func flushEvents() {
        guard !turnActive, eventTask == nil, let conversationID, !pendingEvents.isEmpty else { return }
        let events = pendingEvents
        pendingEvents = []
        let request = ChatRequest(conversationId: conversationID, events: events, locale: locale())
        let generation = self.generation
        eventTask = Task { [weak self] in
            guard let self else { return }
            var failed = false
            do {
                for try await _ in self.transport(request) {}
            } catch {
                // Kaybolmasın: sonraki mesajla birlikte gider.
                failed = true
                if generation == self.generation { self.pendingEvents.insert(contentsOf: events, at: 0) }
                Self.log.error("kart olayı gönderilemedi: \(String(describing: error), privacy: .public)")
            }
            self.eventTask = nil
            // Bu sırada gelenler (hata varsa sonraki mesajla gider).
            if !failed { self.flushEvents() }
        }
    }
}

// MARK: - Yerel motor (kural tabanlı)

/// Cihazdaki senaryolu asistan: yazılanı `AsstParser` ile çözer, cevabı sunucunun görünümündeki rakamlarla kurar
/// (`AppStore`). Hiçbir kaydı onaysız yazmaz, tavsiye vermez; önce veriyi gösterir, sonra tek soru sorar.
final class LocalAssistantEngine: AssistantEngine {
    let isRemote = false
    var conversationID: String? { nil }
    /// "Yazıyor" süresi (sn); testlerde 0.
    var typingDelay: () -> Double = { Double.random(in: 0.8...1.5) }

    func respond(to prompt: AssistantPrompt, store: AppStore) -> AsyncThrowingStream<AssistantOutput, any Error> {
        let (stream, continuation) = AsyncThrowingStream.makeStream(of: AssistantOutput.self)
        let delay = typingDelay()
        let intent = prompt.intent ?? AsstParser.intent(for: prompt.text)
        let task = Task { [weak self] in
            if delay > 0 { try? await Task.sleep(for: .seconds(delay)) }
            guard let self, !Task.isCancelled else {
                continuation.finish()
                return
            }
            let bodies = await self.bodies(for: intent, store: store)
            guard !Task.isCancelled else {
                continuation.finish()
                return
            }
            for body in bodies { continuation.yield(.item(body)) }
            continuation.yield(.finished(messageID: nil, stopReason: nil))
            continuation.finish()
        }
        continuation.onTermination = { _ in task.cancel() }
        return stream
    }

    func record(_ event: ChatAppEvent) {}
    func reset() {}

    private static var documentReadingAvailable: Bool { Capabilities.documentReading }

    // MARK: Cevaplar

    func bodies(for intent: AsstIntent, store: AppStore) async -> [AsstBody] {
        switch intent {
        case .expenses(let parsed, let dayOffset, let hint):
            return expenses(parsed, dayOffset: dayOffset, hint: hint, store: store)
        case .simulation(let extra):
            return await simulation(extra, store: store)
        case .debtPayment(let hint):
            return debtPayment(hint, store: store)
        case .budgetSet(let category, let amount):
            return budgetSet(category, amount: amount, store: store)
        case .goalDeposit(let amount, let text):
            return goalDeposit(amount, text: text, store: store)
        case .summary:
            return summary(store)
        case .debts:
            return debts(store)
        case .budget:
            return budget(store)
        case .goals:
            return goals(store)
        case .portfolio:
            return portfolio(store)
        case .limit(let topic):
            return [.limit(AsstLimit(topic: topic, chips: AsstChipSet(chips: Self.limitChips(topic))))]
        case .receiptHelp where !Self.documentReadingAvailable, .statementHelp where !Self.documentReadingAvailable:
            return [
                .text(AssistantModel.documentReadingUnavailable),
                .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipOpenForm), systemImage: "plus", action: .addTransaction)])),
            ]
        case .receiptHelp:
            return [
                .text(String(localized: .assistantReplyReceiptHelp)),
                .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantActionTakePhoto), systemImage: "camera", action: .camera)])),
            ]
        case .statementHelp:
            return [
                .text(String(localized: .assistantReplyStatementHelp)),
                .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipUploadStatement), systemImage: "doc.text", action: .chooseFile)])),
            ]
        case .addHelp:
            return [
                .text(String(localized: .assistantReplyAddHelp)),
                .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipOpenForm), systemImage: "plus", action: .addTransaction)])),
            ]
        case .greeting:
            return [
                .text(String(localized: .assistantReplyGreeting)),
                .chips(AsstChipSet(chips: Self.questionChips(currency: store.assistantCurrency))),
            ]
        case .thanks:
            return [.text(String(localized: .assistantReplyThanks))]
        case .unknown:
            return [
                .text(String(localized: .assistantReplyUnknown)),
                .chips(AsstChipSet(chips: Self.questionChips(currency: store.assistantCurrency))),
            ]
        }
    }

    private func expenses(_ parsed: [AsstParsedItem], dayOffset: Int, hint: AsstAccountHint?, store: AppStore) -> [AsstBody] {
        let date = AppClock.calendar.date(byAdding: .day, value: dayOffset, to: AppClock.now) ?? AppClock.now
        let items = parsed.map { p in
            AsstItem(title: p.title, amount: p.amount, kind: p.kind, category: p.category,
                     accountID: AsstAccounts.defaultAccount(kind: p.kind, category: p.category, amount: p.amount,
                                                            hint: hint, store: store),
                     date: date)
        }
        guard !items.isEmpty else { return [] }
        var out: [AsstBody] = []
        if items.count > 1 {
            out.append(items.allSatisfy { $0.kind == .expense }
                       ? .text(String(localized: .assistantReplyFoundExpenses(count: items.count)))
                       : .text(String(localized: .assistantReplyFoundTransactions(count: items.count))))
        }
        out.append(.card(AsstCard(kind: .confirm(AsstConfirm(origin: .typed, items: items, selected: Set(items.map(\.id)),
                                                            isMulti: items.count > 1)))))
        return out
    }

    /// "Ayda X fazla ödesem?": kayıtlı plan görünümde, ek ödemeli planı sunucu hesaplar (`debtPlan(extraMonthly:)`).
    /// Ücretsiz planda birden çok borcun planı kilitliyse (sunucunun görünümü) Premium kartı.
    private func simulation(_ extra: Decimal, store: AppStore) async -> [AsstBody] {
        if store.isDebtPlanLocked { return [.card(AsstCard(kind: .premium(.debtPlan)))] }
        guard !store.openDebts.isEmpty, let current = store.debtPlan else {
            return [.text(String(localized: .assistantReplyNoDebtsAddOne))]
        }
        if let proposed = try? await store.simulateDebtPlan(DebtPlanRequest(extraMonthly: extra)) {
            return [.card(AsstCard(kind: .simulation(AsstSimulation(extra: extra, current: current, proposed: proposed))))]
        }
        return [.text(String(localized: .assistantReplySimulationFailed))]
    }

    private func debtPayment(_ hint: AsstAccountHint?, store: AppStore) -> [AsstBody] {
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
        guard let target else { return [.text(String(localized: .assistantReplyNoDebts))] }
        return [
            .text(String(localized: .assistantReplyDebtPaymentOpen(accountName: target.name))),
            .chips(AsstChipSet(chips: [
                AsstChip(title: String(localized: .assistantChipRecordPayment), systemImage: "creditcard", action: .openPayment(target.id)),
            ])),
        ]
    }

    private func summary(_ store: AppStore) -> [AsstBody] {
        let month = store.currentMonth
        // Türkçede bulunma ekiyle ("Eylül’de"); diğer dillerde ayın adı.
        let monthName = Fmt.monthName(month) + (L10n.isTurkish ? "’" + AsstTurkish.locativeSuffix(month: month) : "")
        let top = Category.expenseCases.map { ($0, store.spent($0)) }.filter { $0.1 > 0 }.max { $0.1 < $1.1 }
        let text: String = if let top {
            String(localized: .assistantReplyMonthSpending(monthExpense: AsstText.money(store.monthExpense), monthName: monthName, topCategory: top.0.title))
        } else {
            String(localized: .assistantReplyMonthSpendingEmpty(monthName: monthName))
        }
        return [.text(text), .card(AsstCard(kind: .spendingSummary))]
    }

    private func debts(_ store: AppStore) -> [AsstBody] {
        // Plan kilitli (ücretsiz plan, birden çok borç): borç kartı toplamı ve sıradaki ödemeyi gösterir, plan Premium'da.
        if store.liabilitiesTotal > 0, store.isDebtPlanLocked {
            return [.text(String(localized: .paywallReasonDebtPlan)), .card(AsstCard(kind: .debtsOverview))]
        }
        guard store.liabilitiesTotal > 0, let plan = store.debtPlan else {
            return [.text(String(localized: .assistantReplyNoDebts))]
        }
        var lines = [String(localized: .assistantReplyDebtsSummary(totalDebt: AsstText.money(store.liabilitiesTotal), monthlyPayment: AsstText.money(store.debtMonthlyBudget, decimals: false), debtFreeDate: Fmt.monthYear(plan.debtFreeDate)))]
        if let next = store.upcomingPayments.first {
            let amount = AsstText.money(next.amount, currency: store.currency(ofAccount: next.accountID) ?? Fmt.defaultCurrency)
            lines.append("- " + String(localized: .assistantReplyDebtsNextPayment(accountName: next.title, amount: amount, dueDate: Fmt.dayMonth(next.date))))
        }
        lines.append("- " + String(localized: .assistantReplyDebtsTotalInterest(totalInterest: AsstText.money(plan.totalInterest.rounded(0), decimals: false))))
        return [
            .text(lines.joined(separator: "\n")),
            .simulationNote,
            .chips(AsstChipSet(chips: [
                AsstQuestion.extraForDebts(AsstDebtExtras.suggested(currency: store.assistantCurrency),
                                           currency: store.assistantCurrency).chip(),
                AsstChip(title: String(localized: .assistantActionOpenPayoffPlan), systemImage: "list.bullet", action: .openDebts),
            ])),
        ]
    }

    private func budget(_ store: AppStore) -> [AsstBody] {
        let month = Fmt.monthName(store.currentMonth)
        var lines = [String(localized: .assistantReplyBudgetSummary(monthName: month, budgetTotal: AsstText.money(store.budgetLimitTotal, decimals: false), spent: AsstText.money(store.budgetSpentTotal), remaining: AsstText.money(store.budgetRemaining)))]
        let statuses = store.budgetStatuses
        for s in statuses.filter({ $0.state == .over }).sorted(by: { $0.progress > $1.progress }).prefix(2) {
            // Aşım: sunucunun kalan tutarı (eksi) işaretsiz gösterilir.
            lines.append("- " + String(localized: .assistantReplyBudgetOverLine(categoryName: s.category.title, overAmount: AsstText.money(s.remaining, decimals: false))))
        }
        for s in statuses.filter({ $0.state == .warning }).sorted(by: { $0.progress > $1.progress }).prefix(2) {
            lines.append("- " + String(localized: .assistantReplyBudgetWarningLine(categoryName: s.category.title, percentUsed: Fmt.percent(s.progress * 100), remaining: AsstText.money(s.remaining, decimals: false))))
        }
        var out: [AsstBody] = [.text(lines.joined(separator: "\n"))]
        if let over = store.topBudgetAlert.over, let suggested = over.suggestedLimit {
            out.append(.card(AsstCard(kind: .suggestion(AsstSuggestion(reason: .over, category: over.category, limit: over.limit,
                                                                       spent: over.spent, progress: over.progress, state: over.state,
                                                                       newLimit: suggested)))))
        }
        return out
    }

    private func budgetSet(_ category: Category, amount: Decimal, store: AppStore) -> [AsstBody] {
        let spent = store.spent(category)
        let current = store.budgets.first { $0.category == category }?.limit
        let text: String = if let current {
            String(localized: .assistantReplyCategoryBudget(categoryName: category.title, currentLimit: AsstText.money(current, decimals: false), spent: AsstText.money(spent)))
        } else {
            String(localized: .assistantReplyCategoryNoBudget(categoryName: category.title, spent: AsstText.money(spent)))
        }
        return [.text(text), .card(AsstCard(kind: .suggestion(AsstSuggestion.requested(category, newLimit: amount, store: store))))]
    }

    private func goalDeposit(_ amount: Decimal, text: String, store: AppStore) -> [AsstBody] {
        let goals = store.activeGoals
        let named = goals.first { goal in
            AsstParser.fold(goal.name.lowercased(with: Fmt.locale))
                .split(separator: " ")
                .contains { $0.count >= 4 && text.contains($0.prefix(5)) }
        }
        guard let goal = named ?? goals.first else { return [.text(String(localized: .assistantReplyNoActiveGoals))] }
        return [
            .text(String(localized: .assistantReplyGoalDeposit(saved: AsstText.money(goal.saved, decimals: false), target: AsstText.money(goal.target, decimals: false), goalName: goal.name, amount: AsstText.money(amount, decimals: amount.rounded(0) != amount)))),
            .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipAddMoney), systemImage: "plus", action: .openAddMoney(goal.id))])),
        ]
    }

    private func goals(_ store: AppStore) -> [AsstBody] {
        let goals = store.activeGoals
        let chips = AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipGoToGoals), systemImage: "target", action: .openGoals)])
        guard !goals.isEmpty else { return [.text(String(localized: .assistantReplyNoActiveGoals)), .chips(chips)] }
        var lines = [String(localized: .assistantReplyGoalsSummary(goalCount: goals.count, savedThisMonth: AsstText.money(store.savedThisMonth, decimals: false)))]
        for g in goals {
            let progress = store.goalStatus(g.id)?.progress ?? 0
            lines.append("- " + String(localized: .assistantReplyGoalLine(goalName: g.name, saved: AsstText.money(g.saved, decimals: false), target: AsstText.money(g.target, decimals: false), progress: Fmt.percent(progress * 100))))
        }
        return [.text(lines.joined(separator: "\n")), .chips(chips)]
    }

    private func portfolio(_ store: AppStore) -> [AsstBody] {
        let assets = store.assetAccounts.filter { $0.balance > 0 }.sorted { $0.balance > $1.balance }
        let total = store.assetsTotal
        guard total > 0 else { return [.text(String(localized: .assistantReplyNoAssets))] }
        var lines = [String(localized: .assistantReplyAssetsTotal(assetsTotal: AsstText.money(total)))]
        for a in assets {
            // Varlıklar toplamındaki pay sunucudan.
            let share = (store.accountStat(a.id)?.assetShare ?? 0) * 100
            lines.append("- " + String(localized: .assistantReplyAssetLine(accountName: a.name, balance: AsstText.money(a.balance, decimals: false, currency: a.currency),
                                                                           share: Fmt.percent(share))))
        }
        if let investment = assets.first(where: { $0.kind == .investment }), let change = investment.monthChangePercent {
            let percent = Fmt.percent(abs(change), fraction: 1)
            lines.append(change >= 0
                ? String(localized: .assistantReplyInvestmentUp(accountName: investment.name, change: percent))
                : String(localized: .assistantReplyInvestmentDown(accountName: investment.name, change: percent)))
        }
        return [
            .text(lines.joined(separator: "\n")),
            .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipMyAccounts), systemImage: "wallet.bifold", action: .openAccounts)])),
        ]
    }

    static func limitChips(_ topic: AsstLimit.Topic) -> [AsstChip] {
        switch topic {
        case .stock, .investment:
            [AsstQuestion.portfolio.chip(), AsstQuestion.goals.chip()]
        case .loan:
            [AsstQuestion.debts.chip(), AsstQuestion.budget.chip()]
        case .health, .legal, .tax, .politics, .other:
            [AsstQuestion.whereSpent.chip(), AsstQuestion.budget.chip()]
        }
    }

    static func questionChips(currency: String) -> [AsstChip] {
        [AsstQuestion.whereSpent.chip(), AsstQuestion.budget.chip(),
         AsstQuestion.extraForDebts(AsstDebtExtras.suggested(currency: currency), currency: currency).chip()]
    }
}

// MARK: - Varsayılan hesap

enum AsstAccounts {
    /// Önerilen hareketin hesabı (kullanıcı kartta değiştirebilir): açıkça söylenen, yoksa kira/fatura → banka,
    /// küçük tutar → nakit, büyük → kart. Gelir bankaya. Hesap seçimi bir öneridir; bakiye hesaplanmaz.
    static func defaultAccount(kind: TransactionKind, category: Category, amount: Decimal, hint: AsstAccountHint?,
                               store: AppStore) -> UUID? {
        let banks = store.activeAccounts.filter { $0.kind == .bank }
        let cash = store.activeAccounts.first { $0.kind == .cash }
        let card = store.activeAccounts.first { $0.kind == .creditCard }
        if kind == .income { return banks.first?.id ?? cash?.id }
        switch hint {
        case .card: return (card ?? cash)?.id
        case .cash: return (cash ?? banks.first)?.id
        case .bank, .loan: return (banks.first ?? cash)?.id
        case nil: break
        }
        if category == .home || category == .bills { return (banks.first ?? cash)?.id }
        if amount <= 50 * Fmt.amountUnit { return (cash ?? banks.first)?.id }   // küçük tutar: TRY 500, USD 50
        return (card ?? banks.first ?? cash)?.id
    }
}
