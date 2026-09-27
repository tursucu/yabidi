import Foundation
import Testing
@testable import YabidiModel

/// Ücretsiz planın sınırları (kurucu kararı, 27 Eylül 2026; api/internal/calc/limits.go): uygulama sunucunun kilidini
/// gösterir (`goalsOverview.canAddGoal`, `debts.planLocked`), hesaplamaz. Örnek görünüm her özelliği gösterir; alan
/// gelmeyen eski sunucuda da her şey açıktır.
@Suite("Ücretsiz planın sınırları")
struct PremiumLimitsTests {
    /// Sunucunun ücretsiz plandaki kullanıcıya verdiği görünüm: iki açık hedef, iki açık borç, kilitli plan.
    static let lockedJSON = """
    {"goalsOverview": {"items": [], "totalSaved": "0.00", "savedThisMonth": "0.00", "activeCount": 2, "completedCount": 0,
      "canAddGoal": false},
     "debts": {"items": [], "liabilitiesTotal": "20000.00", "originalTotal": "20000.00", "paidRatio": 0, "minimumTotal": "1600.00",
      "budgetMin": "2000.00", "budgetMax": "100000.00", "budgetStep": "500.00", "closedCount": 0, "planLocked": true,
      "plan": null, "avalanche": null, "snowball": null, "interestDifference": "0.00", "quickWinAccountID": null}}
    """

    static func store(_ json: String) throws -> AppStore {
        let store = AppStore(mode: .demo)
        let view = try JSONDecoder().decode(FinanceView.self, from: Data(json.utf8))
        store.replaceViewForPreview { $0 = view }
        return store
    }

    @Test("Örnek görünüm her özelliği gösterir (ekran görüntüleri)")
    func demoIsUnlocked() {
        let store = AppStore(mode: .demo)
        #expect(store.activeGoals.count == 2)
        #expect(store.view.goalsOverview.canAddGoal == true)
        #expect(store.canAddGoal)
        #expect(store.view.debts.planLocked == false)
        #expect(!store.isDebtPlanLocked)
        #expect(store.debtPlan != nil)
        for market in DemoMarket.allCases {
            let view = FinanceView.demoFile(for: market)?.financeView
            #expect(view?.goalsOverview.allowsNewGoal == true && view?.debts.isPlanLocked == false, "\(market)")
        }
    }

    @Test("Sunucu kilitlerse yeni hedef ödeme ekranına, borç planı Premium kartına gider")
    func serverLocks() throws {
        let store = try Self.store(Self.lockedJSON)
        #expect(!store.canAddGoal)
        #expect(store.isDebtPlanLocked)
        #expect(store.debtPlan == nil && store.debtPlan(for: .avalanche) == nil)
        // Satın alma bu oturumda Premium'u açtıysa görünüm yenilenmeden de yeni hedef açılır (son kararı sunucu verir);
        // borç planı yeni görünümle gelir.
        store.isPremium = true
        #expect(store.canAddGoal)
        #expect(store.isDebtPlanLocked)
    }

    @Test("Alan gelmeyen eski sunucu: her şey açık")
    func missingFieldsMeanUnlocked() throws {
        let store = try Self.store("""
        {"goalsOverview": {"items": [], "totalSaved": "0.00", "savedThisMonth": "0.00", "activeCount": 3, "completedCount": 0}}
        """)
        #expect(store.canAddGoal)
        #expect(!store.isDebtPlanLocked)
    }

    @Test("Önizleme ve ekran görüntüsü kilidi sunucununki gibi: plan alanları boş")
    func previewLock() {
        let demo = AppStore(mode: .demo)
        let locked = demo.view.lockedForFreePlan()
        #expect(locked.goalsOverview.allowsNewGoal == false)
        #expect(locked.debts.isPlanLocked)
        #expect(locked.debts.plan == nil && locked.debts.avalanche == nil && locked.debts.snowball == nil)
        #expect(locked.debts.quickWinAccountID == nil && locked.debts.interestDifference == 0)
        #expect(locked.debts.items.count == demo.view.debts.items.count)
        #expect(locked.debts.items.allSatisfy { $0.plannedThisMonth == 0 && $0.payoffDate == nil && $0.order == nil })
        // Borç listesi ve bakiyeler (ücretsiz) aynı kalır.
        #expect(locked.accounts == demo.view.accounts)
        #expect(locked.debts.liabilitiesTotal == demo.view.debts.liabilitiesTotal)
    }

    @Test("Özellik adları sunucunun extensions.feature değerleriyle aynı")
    func featureWireValues() {
        #expect(PremiumFeature(rawValue: "goals") == .goals)
        #expect(PremiumFeature(rawValue: "debtPlan") == .debtPlan)
        #expect(Set(PremiumFeature.allCases.map(\.rawValue)) == ["goals", "debtPlan"])
        #expect(FinanceOperationError.premiumRequired(.goals) != .premiumRequired(.debtPlan))
        #expect(!FinanceOperationError.premiumRequired(nil).message.isEmpty)
    }

    @Test("Sınırsız hesap (Premium ya da kotadan muaf inceleme hesabı) asistan sayacına takılmaz")
    func unlimitedAssistant() {
        let store = AppStore(mode: .demo)
        store.aiMessagesLimit = 10
        while store.aiMessagesUsed < store.aiMessagesLimit { store.countAssistantMessage() }
        #expect(!store.canSendAssistantMessage)
        store.aiMessagesUnlimited = true
        #expect(store.canSendAssistantMessage)
        let used = store.aiMessagesUsed
        store.countAssistantMessage()
        #expect(store.aiMessagesUsed == used)
        store.clearAll()
        #expect(!store.aiMessagesUnlimited)
    }
}
