import Foundation
import Testing
@testable import Yabidi

/// Motor kesme noktası: sunucu akışının (sahte) sohbete dönüşmesi, kart olayları, yedek motor, kota ve yeniden deneme.
@MainActor
@Suite(.serialized)
struct AssistantEngineTests {
    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
    }

    private func makeModel(_ server: FakeChatServer) -> (AssistantModel, RemoteAssistantEngine) {
        let engine = server.engine()
        let model = AssistantModel(engine: engine, fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        // Simülatörün dilinden bağımsız: yedek motor Türkçe kullanıcıda açık.
        model.allowsLocalFallback = true
        model.consentService = FakeConsentService()
        model.consent = .inMemory()
        return (model, engine)
    }

    @Test func unavailableOutsideTurkishShowsRetryInsteadOfLocalEngine() async throws {
        let server = FakeChatServer()
        server.scripts = [[.event(.line(#"{"v":1,"type":"error","code":"ai_unavailable","message":"The assistant isn’t available right now."}"#))]]
        let (model, _) = makeModel(server)
        model.allowsLocalFallback = false
        let cards = model.cards.count

        model.send("How much did I spend this month?", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(!model.messages.contains { if case .notice = $0.body { true } else { false } })
        let failure = model.messages.compactMap { message -> AsstFailure? in
            if case .failure(let failure) = message.body { failure } else { nil }
        }.last
        #expect(failure?.message == AssistantModel.unavailableMessage)
        #expect(failure?.retryText == "How much did I spend this month?")
        #expect(model.cards.count == cards)
    }

    /// Hazır soru çipleri niyetini taşır: cihazdaki asistan arayüz dili ne olursa olsun doğru cevaplar; metin
    /// kullanıcı balonu olur (Claude'a da bu metin gider).
    @Test func questionChipsCarryTheirIntent() async throws {
        let model = AssistantModel(engine: LocalAssistantEngine.instant(), fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        let store = AppStore(mode: .demo)

        model.send("How is my budget?", intent: AsstQuestion.budget.intent, store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.last?.contains("bütçen") == true)
        // İngilizce "1,000" Türkçe çözümleyicide 1 olurdu; niyetle simülasyon 1.000 ile kurulur.
        model.send("What if I put 1,000 more toward my debts?", intent: AsstQuestion.extraForDebts(1_000, currency: "TRY").intent, store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        guard case .simulation(let simulation)? = model.cards.last?.card.kind else {
            Issue.record("simülasyon kartı bekleniyordu")
            return
        }
        #expect(simulation.extra == 1_000)
        #expect(AsstQuestion.whereSpent.chip().action == .ask(.whereSpent))
        #expect(AsstQuestion.extraMonthlyForDebts(500, currency: "TRY").text.contains("ayda"))
    }

    @Test func streamedTextAndToolBecomeBubbleAndCard() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"text","delta":"Eylül’de ⟪31860.4|n|1⟫ harcadın; "}"#)),
            .event(.line(#"{"v":1,"type":"ping"}"#)),
            .event(.line(#"{"v":1,"type":"text","delta":"en büyük kalem **Ev ve kira**."}"#)),
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_01","name":"show_summary","input":{"period":"this_month"}}"#)),
            .event(.line(#"{"v":1,"type":"usage","input":412,"output":96,"cacheRead":3310,"cacheWrite":0}"#)),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let (model, engine) = makeModel(server)
        let store = AppStore(mode: .demo)

        #expect(model.send("Bu ay nereye harcadım?", store: store))
        #expect(model.isResponding)
        #expect(await waitUntil { model.turnTick == 1 })

        #expect(model.assistantTexts.last == "Eylül’de ⟪31860.4|n|1⟫ harcadın; en büyük kalem **Ev ve kira**.")
        #expect(model.cards.contains { if case .spendingSummary = $0.card.kind { true } else { false } })
        #expect(!model.isResponding)
        #expect(model.streamingID == nil)
        #expect(engine.conversationID == "c1")
        #expect(engine.lastUsage == ChatUsage(input: 412, output: 96, cacheRead: 3310, cacheWrite: 0))
        let request = try #require(server.requests.first)
        #expect(request.message?.text == "Bu ay nereye harcadım?")
        #expect(request.conversationId == nil)
        #expect(request.locale == "tr-TR")
        #expect(request.events == nil)
        // "Bildir" için sunucunun mesaj kimliği balona yazılır.
        let bubble = try #require(model.messages.last { if case .text = $0.body { true } else { false } })
        #expect(bubble.reference == AsstReference(conversationID: "c1", messageID: "m1"))
        #expect(!bubble.streaming)
    }

    @Test func textUpdatesAreThrottled() async throws {
        let server = FakeChatServer()
        let words = (1...40).map { "kelime\($0) " }
        server.scripts = [words.map { .event(.text(delta: $0)) }
            + [.event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#))]]
        let (model, _) = makeModel(server)
        model.textThrottle = .milliseconds(60)

        model.send("uzun cevap", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.last == words.joined().trimmingCharacters(in: .whitespaces))
        // 40 parça tek seferde gelir: ekrana en çok birkaç yazım.
        #expect(model.textFlushCount <= 3)
    }

    @Test func proposalIsConfirmedWithServerMutationAndReported() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [
                .event(.line(#"{"v":1,"type":"text","delta":"Kahveyi ekleyeyim."}"#)),
                .event(.line(#"{"v":1,"type":"tool","id":"toolu_02","name":"propose_transactions","input":{"items":[{"title":"Kahve","amount":"85.00","currency":"TRY","categoryKey":"food","date":"2026-09-26"}]}}"#)),
                .event(.line(#"{"v":1,"type":"text","delta":"\n\nOnaylarsan kaydederim."}"#)),
                .event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"end_turn","conversationId":"c1"}"#)),
            ],
            [.event(.line(#"{"v":1,"type":"done","messageId":"m3","stopReason":"recorded","conversationId":"c1"}"#))],
        ]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)
        let backend = FakeBackend(view: store.view)
        store.backend = backend
        let router = Router()

        model.send("kahve 85 lira ekle", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.suffix(2) == ["Kahveyi ekleyeyim.", "Onaylarsan kaydederim."])
        let (cardID, card) = try #require(model.cards.last)
        #expect(card.toolUseID == "toolu_02")
        guard case .confirm(let confirm) = card.kind else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        let item = try #require(confirm.items.first)
        #expect(item.title == "Kahve")
        #expect(item.amount == 85)
        #expect(item.category == .food)
        #expect(model.isPendingProposal(cardID))

        // Onay: hareket var olan sunucu işlemiyle yazılır, olay sunucuya bildirilir (model çağrılmaz).
        model.confirm(cardID, store: store, router: router)
        #expect(await waitUntil { !model.isPendingProposal(cardID) })
        guard case .addTransactions(let forms)? = backend.operations.first else {
            Issue.record("addTransactions bekleniyordu: \(backend.operations)")
            return
        }
        #expect(forms.map(\.amount) == [85])
        #expect(forms.first?.source == .ai)
        #expect(await waitUntil { server.requests.count == 2 })
        let events = try #require(server.requests[1].events)
        #expect(server.requests[1].message == nil)
        #expect(server.requests[1].conversationId == "c1")
        #expect(events == [ChatAppEvent(type: .cardConfirmed, toolUseId: "toolu_02", detail: ["savedCount": 1])])

        // Geri al: kayıt silinir, kart yeniden bekler, "undo" bildirilir.
        router.toast?.undo?()
        #expect(await waitUntil { model.isPendingProposal(cardID) })
        #expect(await waitUntil { server.requests.count == 3 })
        #expect(server.requests[2].events?.first?.type == .undo)
        if case .deleteTransactions(let ids)? = backend.operations.last {
            #expect(ids == forms.map(\.id))
        } else {
            Issue.record("deleteTransactions bekleniyordu")
        }
    }

    @Test func aiUnavailableFallsBackToLocalEngine() async throws {
        let server = FakeChatServer()
        server.scripts = [[.event(.line(#"{"v":1,"type":"error","code":"ai_unavailable","message":"Asistan şu an kullanılamıyor."}"#))]]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)
        let used = store.aiMessagesUsed

        model.send("kahve 85 lira ekle", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.messages.contains { if case .notice = $0.body { true } else { false } })
        let (_, card) = try #require(model.cards.last)
        guard case .confirm(let confirm) = card.kind else {
            Issue.record("yerel motorun onay kartı bekleniyordu")
            return
        }
        #expect(confirm.items.first?.amount == 85)
        #expect(card.toolUseID == nil)
        // Yedek cevap kotadan düşmez.
        #expect(store.aiMessagesUsed == used)
    }

    @Test func networkFailureBeforeFirstByteFallsBack() async throws {
        let server = FakeChatServer()
        server.scripts = [[.fail(APIError.network(.notConnectedToInternet))]]
        let (model, _) = makeModel(server)

        model.send("Bütçem nasıl?", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.messages.contains { if case .notice = $0.body { true } else { false } })
        #expect(model.assistantTexts.last?.contains("bütçen") == true)
        #expect(!model.messages.contains { if case .failure = $0.body { true } else { false } })
    }

    @Test func midStreamFailureKeepsTextAndOffersRetry() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.event(.text(delta: "Bu ay ")), .fail(APIError.network(.networkConnectionLost))],
            [.event(.text(delta: "Tamam, yeniden baktım.")),
             .event(.line(#"{"v":1,"type":"done","messageId":"m9","stopReason":"end_turn","conversationId":"c1"}"#))],
        ]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)

        model.send("Bu ay nereye harcadım?", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.last == "Bu ay")
        let failure = try #require(model.messages.last)
        guard case .failure(let body) = failure.body else {
            Issue.record("hata satırı bekleniyordu")
            return
        }
        #expect(body.retryText == "Bu ay nereye harcadım?")

        model.retry(failure.id, store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        #expect(server.requests.count == 2)
        #expect(server.requests[1].message?.text == "Bu ay nereye harcadım?")
        #expect(model.assistantTexts.last == "Tamam, yeniden baktım.")
        // Kullanıcı balonu tekrar eklenmez.
        #expect(model.userTexts == ["Bu ay nereye harcadım?"])
    }

    @Test func quotaExceededRestoresDraftAndAsksForPaywall() async throws {
        let server = FakeChatServer()
        let resetsAt = Date().addingTimeInterval(86_400 * 5)
        server.scripts = [[.fail(ChatQuotaExceeded(message: "Bu ayki 10 ücretsiz mesaj hakkın doldu. Hakların 1 Eki’de yenilenir.",
                                                   limit: 10, used: 10, resetsAt: resetsAt))]]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)

        model.send("kahve 85 lira ekle", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.quota?.limit == 10)
        #expect(model.paywallTick == 1)
        #expect(model.userTexts.isEmpty)
        #expect(model.draft == "kahve 85 lira ekle")
        #expect(!model.canSend(store))
        #expect(model.quotaMessage(store).hasPrefix("Bu ayki 10 ücretsiz mesaj hakkın doldu."))
        #expect(!model.send("bir daha", store: store))
        #expect(server.requests.count == 1)
    }

    @Test func quotaBodyIsDecoded() throws {
        let body = Data(#"{"error":{"code":"ai_quota_exceeded","message":"Doldu.","limit":10,"used":10,"resetsAt":"2026-10-01T00:00:00+03:00"}}"#.utf8)
        let quota = try #require(ChatQuotaExceeded(body: body))
        #expect(quota.message == "Doldu.")
        #expect(quota.used == 10)
        #expect(quota.resetsAt == APIDate.timestamp("2026-10-01T00:00:00+03:00"))
        #expect(ChatQuotaExceeded(body: Data(#"{"error":{"code":"rate_limited"}}"#.utf8)) == nil)
    }

    @Test func missingConversationIsRetriedAsNew() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.event(.text(delta: "Merhaba.")),
             .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#))],
            [.fail(APIError.server(code: "not_found", status: 404))],
            [.event(.text(delta: "Yeniden merhaba.")),
             .event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"end_turn","conversationId":"c2"}"#))],
        ]
        let (model, engine) = makeModel(server)
        let store = AppStore(mode: .demo)

        model.send("selam", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        model.send("tekrar selam", store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        #expect(server.requests.map(\.conversationId) == [nil, "c1", nil])
        #expect(engine.conversationID == "c2")
        #expect(model.assistantTexts.last == "Yeniden merhaba.")
    }

    @Test func unknownToolsAndLegacyEventsAreIgnored() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_x","name":"future_tool","input":{}}"#)),
            .event(.line(#"{"v":1,"type":"tool_request","id":"toolu_y","name":"query_transactions","input":{}}"#)),
            .event(.line(#"{"v":1,"type":"memory","updated":true}"#)),
            .event(.line(#"{"v":1,"type":"something_new","x":1}"#)),
            .event(.text(delta: "Sadece metin.")),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let (model, _) = makeModel(server)
        let before = model.messages.count

        model.send("merhaba", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        // Kullanıcı balonu + tek asistan balonu.
        #expect(model.messages.count == before + 2)
        #expect(model.assistantTexts.last == "Sadece metin.")
    }

    @Test func failedEventGoesWithTheNextMessage() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.event(.line(#"{"v":1,"type":"tool","id":"toolu_b","name":"propose_budget","input":{"categoryKey":"market","newLimit":"5000.00","currency":"TRY"}}"#)),
             .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#))],
            [.fail(APIError.network(.notConnectedToInternet))],
            [.event(.text(delta: "Tamam.")),
             .event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"end_turn","conversationId":"c1"}"#))],
        ]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)

        model.send("market bütçemi 5000 yap", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        let (cardID, card) = try #require(model.cards.last)
        guard case .suggestion(let suggestion) = card.kind else {
            Issue.record("bütçe öneri kartı bekleniyordu")
            return
        }
        #expect(suggestion.newLimit == 5000)
        #expect(suggestion.category == .market)

        model.dismissSuggestion(cardID)
        #expect(await waitUntil { server.requests.count == 2 })
        // Olay isteği ağ hatası aldı: sonraki mesajla birlikte gider.
        try await Task.sleep(for: .milliseconds(50))
        model.send("teşekkürler", store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        let last = try #require(server.requests.last)
        #expect(last.message?.text == "teşekkürler")
        #expect(last.events == [ChatAppEvent(type: .cardCancelled, toolUseId: "toolu_b", detail: nil)])
    }

    @Test func newConversationForgetsServerConversation() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#))],
            [.event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"end_turn","conversationId":"c2"}"#))],
        ]
        let (model, engine) = makeModel(server)
        let store = AppStore(mode: .demo)
        model.send("bir", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        model.newConversation()
        #expect(engine.conversationID == nil)
        model.send("iki", store: store)
        #expect(await waitUntil { server.requests.count == 2 })
        #expect(server.requests[1].conversationId == nil)
    }

    @Test func consentIsAskedBeforeTheFirstRemoteMessage() async throws {
        let server = FakeChatServer()
        let (model, _) = makeModel(server)
        model.consent = .inMemory(false)
        let consent = FakeConsentService()
        consent.fail = true
        model.consentService = consent
        let store = AppStore(mode: .demo)
        model.draft = "kahve 85 lira ekle"

        #expect(!model.send(store: store))
        #expect(model.sheet == .consent)
        #expect(server.requests.isEmpty)
        #expect(model.draft == "kahve 85 lira ekle")

        // Sunucuya yazılamazsa sayfa açık kalır, hata görünür, mesaj gitmez.
        model.answerConsent(true)
        #expect(await waitUntil { model.consentError != nil })
        #expect(model.sheet == .consent && !model.consent.isGranted && server.requests.isEmpty)

        // Onay sunucuya sürümüyle yazılınca sayfa kapanır ve bekleyen mesaj gider.
        consent.fail = false
        model.answerConsent(true)
        #expect(await waitUntil { model.sheet == nil })
        #expect(consent.grants == [AIConsent.version] && model.consent.isGranted)
        model.sheetDidDismiss()
        #expect(await waitUntil { server.requests.count == 1 })
        #expect(server.requests[0].message?.text == "kahve 85 lira ekle")
        #expect(model.draft.isEmpty)

        // Yerel motorda (örnek veri) onay sorulmaz.
        let local = AssistantModel(engine: LocalAssistantEngine.instant())
        local.consent = .inMemory(false)
        #expect(local.send("merhaba", store: store))
        #expect(local.sheet == nil)
    }

    /// Sunucu onayı bilmiyorsa (geri çekildi ya da yeni sürüm) 403: mesaj gönderilmemiş sayılır, onay yeniden sorulur
    /// ve kabul edilince aynı metin gider.
    @Test func serverSideConsentRequiredAsksAgain() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.fail(APIError.server(code: "ai_consent_required", status: 403))],
            [.event(.line(#"{"v":1,"type":"text","delta":"Tamam."}"#)),
             .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#))],
        ]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)

        model.send("bütçem nasıl", store: store)
        #expect(await waitUntil { model.sheet == .consent })
        #expect(!model.consent.isGranted)
        #expect(!model.messages.contains { if case .userText = $0.body { true } else { false } })
        #expect(model.draft == "bütçem nasıl")

        model.answerConsent(true)
        #expect(await waitUntil { model.sheet == nil })
        model.sheetDidDismiss()
        #expect(await waitUntil { server.requests.count == 2 && model.turnTick == 2 })
        #expect(server.requests[1].message?.text == "bütçem nasıl")
        #expect(model.assistantTexts.last == "Tamam.")
    }

    /// İlk çalıştırma çipi: hareket eklemeyi gösterir, sunucuya `intro` ile gider ve yerel sayacı artırmaz; bir kez görünür.
    @Test func introChipSendsTheDemoMessageOnce() async throws {
        AIIntro.reset()
        defer { AIIntro.reset() }
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"text","delta":"Kahveyi ekleyeyim."}"#)),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let (model, _) = makeModel(server)
        let store = AppStore(mode: .demo)
        model.prepare(store: store)
        let used = store.aiMessagesUsed
        let opening = try #require(model.messages.first { if case .chips(let set) = $0.body { set.persistent } else { false } })
        guard case .chips(let set) = opening.body, let intro = set.chips.first, case .ask(let question) = intro.action else {
            Issue.record("açılışta ilk çalıştırma çipi bekleniyordu")
            return
        }
        #expect(question.isIntro)
        #expect(intro.title == AsstQuestion.addCoffee(currency: store.assistantCurrency).text)

        model.tap(intro, in: opening.id, store: store, router: Router())
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(server.requests.first?.intro == true)
        #expect(store.aiMessagesUsed == used)
        #expect(AIIntro.isUsed)
        // Yeni sohbette görünmez; tutar para birimine göre.
        model.newConversation()
        guard case .chips(let again)? = model.messages.first(where: { if case .chips = $0.body { true } else { false } })?.body else { return }
        #expect(!again.chips.contains { if case .ask(let q) = $0.action { q.isIntro } else { false } })
        #expect(AsstQuestion.coffeePrice("USD") == Decimal(string: "4.5"))
        #expect(AsstQuestion.coffeePrice("TRY") == 85)
    }

    /// Çiplerdeki tutarlar kullanıcının para biriminde: TRY'de 1.000 ₺, diğerlerinde küçük yuvarlak tutar; örnek veride
    /// dosyadaki hazır planların tutarları.
    @Test func chipAmountsFollowTheCurrency() {
        #expect(AsstDebtExtras.suggested(currency: "TRY") == 1_000)
        #expect(AsstQuestion.extraForDebts(50, currency: "USD").text.contains(Fmt.money(50, currency: "USD", decimals: false)))
        #expect(AsstText.money(12, decimals: false, currency: "CAD") == "⟪12|n|0|CAD⟫")
        let coffee = Fmt.money(Decimal(string: "4.5")!, currency: "CAD", sign: .never)
        #expect(AsstQuestion.addCoffee(currency: "CAD").text.contains(coffee))
    }

    /// Görünür "Bildir" yalnızca sunucudaki yapay zekanın cevabında, turun son balonunun altında.
    @Test func reportButtonIsUnderTheLastBubbleOfARemoteReply() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"text","delta":"Kahveyi ekleyeyim."}"#)),
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_1","name":"show_summary","input":{"period":"this_month"}}"#)),
            .event(.line(#"{"v":1,"type":"text","delta":"\n\nOnaylarsan kaydederim."}"#)),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let (model, _) = makeModel(server)
        model.send("kahve 85 lira ekle", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        let texts = model.messages.filter { if case .text = $0.body { true } else { false } }
        #expect(texts.count == 2)
        #expect(texts.map(model.showsReportButton) == [false, true])

        let local = AssistantModel(engine: LocalAssistantEngine.instant())
        local.send("bütçem nasıl", store: AppStore(mode: .demo))
        #expect(await waitUntil { local.turnTick == 1 })
        #expect(!local.messages.contains(where: local.showsReportButton))
    }
}

/// Sunucu araçlarının kartlara çevrilmesi (rakamlar girdiden ve sunucunun görünümünden).
@MainActor
@Suite struct AssistantToolCardTests {
    private let store = AppStore(mode: .demo)

    private func body(_ name: String, _ input: String) -> AsstBody? {
        let json = #"{"v":1,"type":"tool","id":"toolu_t","name":"\#(name)","input":\#(input)}"#
        guard case .tool(let call) = ChatEvent.line(json) else { return nil }
        return AsstToolCards.body(for: call, store: store)
    }

    private func cardOf(_ body: AsstBody?) -> AsstCard? {
        if case .card(let card)? = body { card } else { nil }
    }

    @Test func installmentPurchaseGoesToTheCard() throws {
        let card = try #require(cardOf(body("propose_transactions",
            #"{"items":[{"title":"Telefon","amount":"24000.00","currency":"TRY","categoryKey":"shopping","date":"2026-09-26","installments":6}]}"#)))
        guard case .confirm(let confirm) = card.kind, let item = confirm.items.first else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        #expect(item.installments == 6)
        #expect(item.installmentText == "6 taksit")
        #expect(store.account(item.accountID)?.kind == .creditCard)
        #expect(item.amount == 24_000)
    }

    @Test func incomeUsesTheBankAccount() throws {
        let card = try #require(cardOf(body("propose_transactions",
            #"{"items":[{"title":"Maaş","amount":"42500","currency":"TRY","categoryKey":"income","date":"2026-09-26"}]}"#)))
        guard case .confirm(let confirm) = card.kind, let item = confirm.items.first else { return }
        #expect(item.kind == .income)
        #expect(store.account(item.accountID)?.kind == .bank)
    }

    @Test func goalDebtAndAccountProposalsMatchNames() throws {
        let goal = try #require(cardOf(body("goal_deposit", #"{"goalName":"yaz tatili","amount":"1000.00","currency":"TRY"}"#)))
        guard case .goalDeposit(let deposit) = goal.kind else { Issue.record("hedef kartı"); return }
        #expect(store.goal(deposit.goalID)?.name == "Yaz tatili")
        #expect(deposit.amount == 1000)

        let debt = try #require(cardOf(body("debt_payment", #"{"debtName":"Garanti Bonus","amount":"2000.00","currency":"TRY"}"#)))
        guard case .debtPayment(let payment) = debt.kind else { Issue.record("borç kartı"); return }
        #expect(store.account(payment.debtID)?.name == "Garanti Bonus")
        #expect(payment.amount == 2000)

        let account = try #require(cardOf(body("propose_account_update", #"{"accountName":"Garanti Bonus","cardLimit":"60000.00","currency":"TRY"}"#)))
        guard case .accountUpdate(let update) = account.kind else { Issue.record("hesap kartı"); return }
        #expect(update.cardLimit == 60_000)
        #expect(update.lastFour == nil)

        // Bulunamayan hedef: Hedefler'e götüren çip.
        guard case .chips(let chips)? = body("goal_deposit", #"{"goalName":"Olmayan","amount":"10","currency":"TRY"}"#) else {
            Issue.record("çip bekleniyordu")
            return
        }
        #expect(chips.chips.first?.action == .openGoals)
    }

    @Test func simulationCardUsesServerPlans() throws {
        let input = #"{"currency":"TRY","strategy":"avalanche","extraMonthly":"1000.00","current":{"monthlyBudget":"7500.00","isFeasible":true,"months":9,"debtFreeDate":"2027-06-26","totalInterest":"7442.76"},"proposed":{"monthlyBudget":"8500.00","isFeasible":true,"months":8,"debtFreeDate":"2027-05-26","totalInterest":"6500.10"},"monthsSaved":1,"interestSaved":"942.66","balances":{"current":["52922.30","46000.00","0"],"proposed":["52922.30","45000.00","0"]}}"#
        let card = try #require(cardOf(body("simulate_debt_extra", input)))
        guard case .simulation(let simulation) = card.kind else { Issue.record("simülasyon kartı"); return }
        #expect(simulation.extra == 1000)
        #expect(simulation.current.months == 9)
        #expect(simulation.proposed.monthlyBudget == 8500)
        #expect(simulation.proposed.totalInterest == Decimal(string: "6500.10"))
        #expect(simulation.current.totalBalance.map(\.value) == [Decimal(string: "52922.30")!, 46_000, 0])
        #expect(Fmt.monthYear(simulation.proposed.debtFreeDate) == "Mayıs 2027")
        // Plan uygulanamıyorsa kart çizilmez (model metinle anlatır).
        #expect(body("simulate_debt_extra", #"{"extraMonthly":"10","current":{"monthlyBudget":"1","isFeasible":false},"proposed":{"monthlyBudget":"11","isFeasible":false}}"#) == nil)
    }

    @Test func displayToolsLimitsAndSupport() throws {
        guard case .limit(let limit)? = body("limit", #"{"topic":"tax"}"#) else { Issue.record("sınır"); return }
        #expect(limit.topic == .tax)
        #expect(limit.chips.chips.isEmpty)

        let support = try #require(cardOf(body("show_support_resources", #"{"kind":"selfharm"}"#)))
        guard case .support(.selfharm) = support.kind else { Issue.record("destek kartı"); return }
        #expect(AsstSupportResources.line(.selfharm, region: "TR")?.phone == "112")
        #expect(AsstSupportResources.line(.selfharm, region: "US")?.phone == "988")

        guard case .chips(let chips)? = body("suggest_chips", #"{"chips":["Bütçem nasıl?","Borçlarım"]}"#) else { Issue.record("çip"); return }
        #expect(chips.chips.map(\.title) == ["Bütçem nasıl?", "Borçlarım"])

        guard case .chips(let open)? = body("open_screen", #"{"screen":"budget"}"#) else { Issue.record("ekran"); return }
        #expect(open.chips.first?.action == .openScreen(.budget))

        let budget = try #require(cardOf(body("show_budget", #"{"categoryKey":"food"}"#)))
        guard case .budgetOverview(let category) = budget.kind else { Issue.record("bütçe"); return }
        #expect(category == .food)

        #expect(body("query_transactions", #"{"groupBy":"category"}"#) == nil)
        #expect(body("future_tool", "{}") == nil)
    }

    @Test func accountFormKeepsSavedFieldsAndAppliesChanges() throws {
        let card = try #require(store.accounts.first { $0.kind == .creditCard })
        let form = AssistantModel.accountForm(card, applying: AsstAccountUpdate(accountID: card.id, lastFour: "1234",
                                                                                cardLimit: nil, minimumPaymentPercent: 40),
                                              installmentsLeft: nil)
        #expect(form.id == card.id)
        #expect(form.lastFour == "1234")
        #expect(form.cardLimit == card.cardLimit)
        #expect(form.minimumPaymentPercent == 40)
        #expect(form.balance == card.balance)
        #expect(form.statementDay == (card.statementDay ?? 1))
    }
}

/// Yerel motor (örnek veri ve yedek) eski davranışını korur.
@MainActor
@Suite struct LocalEngineTests {
    @Test func typedExpenseBecomesConfirmCard() async throws {
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        let store = AppStore(mode: .demo)
        model.send("dün markete 450 TL, taksiye 180 TL verdim", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.last == "**2** harcama buldum.")
        let (_, card) = try #require(model.cards.last)
        guard case .confirm(let confirm) = card.kind else { Issue.record("onay kartı"); return }
        #expect(confirm.items.map(\.amount) == [450, 180])
        #expect(confirm.isMulti)
    }

    @Test func summaryQuestionShowsTextAndCard() async throws {
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        model.send("Bu ay nereye harcadım?", store: AppStore(mode: .demo))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.assistantTexts.last?.contains("harcadın") == true)
        #expect(model.cards.contains { if case .spendingSummary = $0.card.kind { true } else { false } })
    }

    @Test func queuedMessagesAnswerInOrder() async throws {
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        let store = AppStore(mode: .demo)
        model.send("merhaba", store: store)
        model.send("teşekkürler", store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        #expect(model.assistantTexts.last == "Rica ederim. Başka bir şey olursa buradayım.")
    }
}
