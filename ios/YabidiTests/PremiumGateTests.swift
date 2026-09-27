import Foundation
import Testing
@testable import Yabidi

/// Ücretsiz planın sınırları uygulamada (kurucu kararı, 27 Eylül 2026): sunucunun `PREMIUM_REQUIRED` hatası ödeme ekranını
/// nedeniyle açar (hata bandı yok); "Yeni hedef" sınır doluyken ödeme ekranına gider; asistanın `premium_required` kartı
/// Premium kartı olur ve ödeme ekranını açar; kotadan muaf hesap (App Review inceleme hesabı) sayaca takılmaz ve plan
/// değişince finans görünümü yenilenir.
@MainActor
@Suite(.serialized)
struct PremiumGateTests {
    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
    }

    /// Sunucunun ücretsiz plandaki kullanıcıya verdiği kilitli görünüm.
    private func lockedStore() -> AppStore {
        let store = AppStore(mode: .demo)
        store.replaceViewForPreview { $0 = $0.lockedForFreePlan() }
        return store
    }

    @Test func graphQLPremiumRequiredBecomesPaywallError() {
        #expect(APIClient.graphQLError(code: "PREMIUM_REQUIRED", feature: "goals") as? FinanceOperationError == .premiumRequired(.goals))
        #expect(APIClient.graphQLError(code: "PREMIUM_REQUIRED", feature: "debtPlan") as? FinanceOperationError
            == .premiumRequired(.debtPlan))
        #expect(APIClient.graphQLError(code: "PREMIUM_REQUIRED", feature: "yeni") as? FinanceOperationError == .premiumRequired(nil))
        #expect(APIClient.graphQLError(code: "INVALID_INPUT", feature: nil) as? APIError == .server(code: "INVALID_INPUT", status: 200))
    }

    @Test func premiumRequiredOpensPaywallInsteadOfError() async {
        let router = Router()
        let done = await router.perform { throw FinanceOperationError.premiumRequired(.goals) }
        #expect(!done)
        #expect(router.sheet == .paywall(.goals))
        #expect(router.toast == nil)
        // Örnek veri uyarısı değişmedi.
        let demo = await router.perform { throw FinanceOperationError.demoReadOnly }
        #expect(!demo)
        #expect(router.toast != nil)
    }

    @Test func newGoalRespectsServerLimit() {
        let router = Router()
        router.presentNewGoal(AppStore(mode: .demo))
        #expect(router.sheet == .newGoal)

        let locked = lockedStore()
        let limited = Router()
        limited.presentNewGoal(locked)
        #expect(limited.sheet == .paywall(.goals))
        // Premium bu oturumda açıldıysa görünüm yenilenmeden de form açılır (son kararı sunucu verir).
        locked.isPremium = true
        let premium = Router()
        premium.presentNewGoal(locked)
        #expect(premium.sheet == .newGoal)
    }

    @Test func simulationPremiumRequiredBecomesPremiumCard() throws {
        let input = try JSONDecoder().decode(JSONValue.self, from: Data(#"{"status":"premium_required","feature":"debtPlan"}"#.utf8))
        let call = ChatToolCall(id: "toolu_sim", name: "simulate_debt_extra", input: input)
        guard case .card(let card)? = AsstToolCards.body(for: call, store: lockedStore()),
              case .premium(let feature) = card.kind else {
            Issue.record("Premium kartı bekleniyordu")
            return
        }
        #expect(feature == .debtPlan)
        #expect(card.toolUseID == "toolu_sim")
    }

    /// Canlı turda Premium kartı gelince ödeme ekranı nedeniyle açılır; kart sohbette kalır. 402'de neden yok.
    @Test func livePremiumCardAsksForPaywall() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_sim","name":"simulate_debt_extra","input":{"status":"premium_required","feature":"debtPlan"}}"#)),
            .event(.text(delta: "Birden çok borcu birlikte planlamak yabidi Premium'da.")),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let model = AssistantModel(engine: server.engine(), fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        model.allowsLocalFallback = true
        model.consentService = FakeConsentService()
        model.consent = .inMemory()
        let store = lockedStore()

        model.send("Borçlarıma ayda 1.000 TL fazla ayırsam?", store: store)
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.paywallTick == 1)
        #expect(model.paywallFeature == .debtPlan)
        guard case .premium(.debtPlan)? = model.cards.last?.card.kind else {
            Issue.record("Premium kartı sohbette kalmalı")
            return
        }
        #expect(model.assistantTexts.last == "Birden çok borcu birlikte planlamak yabidi Premium'da.")
    }

    @Test func quotaExemptAccountIsUnlimitedAndPlanChangeRefreshesView() async throws {
        let backend = ExemptSubscriptionBackend()
        let store = AppStore(mode: .live)
        let service = SubscriptionService(backend: backend, gateway: FakeStoreKitGateway(), isSignedIn: { true })
        service.attach(store)
        let planChanges = PostCounter()
        // Yalnızca bu servisin bildirimleri (başka takımların servisleri aynı anda koşar).
        let observer = NotificationCenter.default.addObserver(forName: FinanceSync.planChanged, object: service, queue: nil) { _ in
            planChanges.count += 1
        }
        defer { NotificationCenter.default.removeObserver(observer) }

        // İnceleme hesabı: ücretsiz plan, kota sınırı yok.
        await service.refresh()
        #expect(!store.isPremium)
        #expect(store.aiMessagesUnlimited)
        #expect(planChanges.count == 0)
        // Sandbox satın alma: Premium, görünüm yenilenir.
        await backend.setPlan(.premium)
        await service.refresh()
        #expect(store.isPremium && store.aiMessagesUnlimited)
        #expect(planChanges.count == 1)
        // Premium biter: kilitler için yeniden yenilenir; kota hâlâ sınırsız (muaf hesap).
        await backend.setPlan(.free)
        await service.refresh()
        #expect(!store.isPremium && store.aiMessagesUnlimited)
        #expect(planChanges.count == 2)
        // Muafiyet kalkınca sınır geri gelir.
        await backend.setExempt(false)
        await service.refresh()
        #expect(!store.aiMessagesUnlimited && store.aiMessagesLimit == 10)
    }
}

/// Bildirim sayacı (gözlemci bloğu gönderenin iş parçacığında, eşzamanlı çalışır).
final class PostCounter: @unchecked Sendable {
    var count = 0
}

/// Kotadan muaf hesabın sunucusu: plan ayrı, kota sınırı muafiyette yok.
actor ExemptSubscriptionBackend: SubscriptionBackend {
    private var plan: SubscriptionEntitlement.Plan = .free
    private var exempt = true

    func setPlan(_ plan: SubscriptionEntitlement.Plan) { self.plan = plan }
    func setExempt(_ exempt: Bool) { self.exempt = exempt }

    func entitlement() async throws -> SubscriptionEntitlement {
        SubscriptionEntitlement(plan: plan, aiQuota: .init(used: 12, limit: plan == .premium || exempt ? nil : 10),
                                appAccountToken: UUID())
    }

    func submit(signedTransaction: String, signedRenewalInfo: String?) async throws -> SubscriptionEntitlement {
        SubscriptionEntitlement(plan: plan)
    }
}
