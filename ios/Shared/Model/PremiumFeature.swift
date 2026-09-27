import Foundation

/// Premium'a ait özellik: sunucunun `PREMIUM_REQUIRED` hatasındaki `extensions.feature` ve asistanın `premium_required`
/// kartı. Ücretsiz planın sınırlarını sunucu uygular (api/internal/calc/limits.go, kurucu kararı 27 Eylül 2026); uygulama
/// görünümdeki kilidi gösterir ve ödeme ekranını nedeniyle açar.
/// - Ücretsiz: en çok 1 tamamlanmamış hedef; borç planı plana tek borç girerken; asistanda ayda 10 mesaj.
/// - Premium: sınırsız hedef, birden çok borcun birlikte planı, sınırsız asistan.
enum PremiumFeature: String, Codable, Sendable, Hashable, CaseIterable {
    /// Birden fazla açık hedef (`goalsOverview.canAddGoal` false iken yeni hedef).
    case goals
    /// Birden çok borcu birlikte planlamak (`debts.planLocked`): yöntem, sıra, zaman çizelgesi, borçsuz olma tarihi,
    /// "ek ödersem" simülasyonları ve planın aylık bütçesi.
    case debtPlan

    /// Ödeme ekranının üstündeki neden: "Birden fazla açık hedef Premium'da."
    var paywallReason: LocalizedStringResource {
        switch self {
        case .goals: .paywallReasonGoals
        case .debtPlan: .paywallReasonDebtPlan
        }
    }
}

extension FinanceView {
    /// Önizleme ve ekran görüntüsü için sunucunun ücretsiz plandaki kullanıcıya verdiği görünüm: hedef sınırı dolu,
    /// birden çok borcun planı kilitli (plan alanları boş). Örnek setlerde iki açık hedef ve birden çok borç vardır.
    /// Uygulama akışında kullanılmaz; kilidi sunucu verir.
    func lockedForFreePlan() -> FinanceView {
        var view = self
        view.goalsOverview.canAddGoal = false
        view.debts.planLocked = true
        view.debts.plan = nil
        view.debts.avalanche = nil
        view.debts.snowball = nil
        view.debts.interestDifference = 0
        view.debts.quickWinAccountID = nil
        view.debts.items = view.debts.items.map { item in
            var item = item
            item.plannedThisMonth = 0
            item.payoffMonth = nil
            item.payoffDate = nil
            item.order = nil
            return item
        }
        return view
    }
}
