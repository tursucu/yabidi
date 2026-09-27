import Foundation
import Testing
@testable import Yabidi

/// Kaydedilen hareket listenin açık ayı dışına düşünce (belgedeki ya da seçilen geçmiş tarih) Hareketler listesinin
/// bandı ve asistanın bandı o ayı söyler; "Göster" o ayı süzgeçsiz açar.
@MainActor
@Suite(.serialized)
struct SavedElsewhereTests {
    private let open = AppClock.startOfMonth(AppClock.today)
    private var previous: Date { AppClock.addMonths(-1, to: open) }

    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
    }

    private func day(_ n: Int, of month: Date) -> Date {
        AppClock.calendar.date(byAdding: .day, value: n, to: month) ?? month
    }

    @Test func savesInOpenMonthLeaveNoNote() {
        let router = Router()
        #expect(router.noteSaved([(id: UUID(), date: AppClock.now)]) == nil)
        #expect(router.savedInOtherMonth == nil)
    }

    @Test func savesInAnotherMonthAreNotedAndUndoForgetsThem() throws {
        let router = Router()
        let older = UUID(), latest = UUID(), current = UUID()
        let note = try #require(router.noteSaved([
            (id: older, date: day(3, of: previous)),
            (id: latest, date: day(10, of: previous)),
            (id: current, date: AppClock.now),
        ]))
        #expect(note.month == previous)
        #expect(note.count == 2)
        #expect(note.transactionID == latest)
        #expect(router.savedInOtherMonth == note)
        #expect(note.message.contains(TxFilterOptions.monthTitle(previous)))

        // Sonraki kayıt açık aydaysa not kalır; "Geri al" kaydın notunu siler.
        #expect(router.noteSaved([(id: UUID(), date: AppClock.now)]) == nil)
        #expect(router.savedInOtherMonth == note)
        router.forgetSaved([current])
        #expect(router.savedInOtherMonth == nil)
    }

    @Test func showTransactionsOpensThatMonthWithoutOtherFilters() {
        let router = Router()
        router.transactionFilter.kind = .income
        router.transactionFilter.categories = [.food]
        router.noteSaved([(id: UUID(), date: day(5, of: previous))])
        router.showTransactions(month: day(5, of: previous))
        #expect(router.tab == .transactions)
        #expect(router.transactionFilter.month == previous)
        #expect(router.transactionFilter.kind == .all)
        #expect(router.transactionFilter.categories.isEmpty)
        #expect(router.savedInOtherMonth == nil)
    }

    /// Belgeden gelen öneri geçen aya düşer: bant "… ayına 1 hareket eklendi" der, not kurulur; "Geri al" notu siler.
    @Test func assistantSaveInAnotherMonthSaysWhere() async throws {
        let parts = AppClock.calendar.dateComponents([.year, .month, .day], from: day(14, of: previous))
        let wire = String(format: "%04d-%02d-%02d", parts.year ?? 0, parts.month ?? 0, parts.day ?? 0)
        let server = FakeChatServer()
        server.scripts = [
            [
                .event(.line(#"{"v":1,"type":"tool","id":"toolu_07","name":"propose_transactions","input":{"items":[{"title":"Migros","amount":"293.80","currency":"TRY","categoryKey":"food","date":"\#(wire)"}]}}"#)),
                .event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"end_turn","conversationId":"c1"}"#)),
            ],
            [.event(.line(#"{"v":1,"type":"done","messageId":"m3","stopReason":"recorded","conversationId":"c1"}"#))],
        ]
        let model = AssistantModel(engine: server.engine(), fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        model.allowsLocalFallback = true
        model.consentService = FakeConsentService()
        model.consent = .inMemory()
        let store = AppStore(mode: .demo)
        let backend = FakeBackend(view: store.view)
        store.backend = backend
        let router = Router()

        model.send("migros 293,80 ekle", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        let (cardID, card) = try #require(model.cards.last)
        #expect(model.isPendingProposal(cardID), "kart: \(card.kind)")
        model.confirm(cardID, store: store, router: router)
        #expect(await waitUntil { !model.isPendingProposal(cardID) }, "işlemler: \(backend.operations), bant: \(String(describing: router.toast?.message))")

        let note = try #require(router.savedInOtherMonth)
        #expect(note.month == previous)
        #expect(note.count == 1)
        #expect(router.toast?.message == note.message)

        router.toast?.undo?()
        #expect(router.savedInOtherMonth == nil)
    }
}
