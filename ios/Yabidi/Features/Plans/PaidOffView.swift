import SwiftUI

/// `YbPaidOff`: borç kapandı kutlaması (tam ekran, olay başına bir kez). Kalan toplam borç, plandaki sıradaki borç ve
/// kapanan/toplam borç göstergesi. "Planı gör" Borçlar planına, "Özete dön" Özet'e götürür.
struct PaidOffView: View {
    let debtID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let debt = store.account(debtID)
        let total = store.debtAccounts.count
        // Kapanan borç sayısı ve sıradaki borç sunucudan (kayıtlı planın kapanış sırası).
        let closedCount = store.debts.closedCount
        let next = store.debtPlan?.order.first.flatMap { store.account($0) } ?? store.openDebts.first

        PlanCelebrationScaffold(
            symbol: "checkmark",
            title: debt.map { String(localized: .celebrationPaidOffTitle(debtName: $0.name)) }
                ?? String(localized: .celebrationPaidOffFallbackName),
            message: message(debt),
            primaryTitle: .celebrationPaidOffViewPlan,
            primaryAction: showPlan,
            secondaryTitle: .celebrationBackToSummary,
            secondaryAction: goHome
        ) {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: .celebrationPaidOffTotalRemaining, value: store.money(store.liabilitiesTotal))
                    KVItem(label: .celebrationUpNext, value: next?.name ?? String(localized: .celebrationPaidOffNoDebtsLeft))
                }
                PlanProgressSegments(done: closedCount, total: total)
                Text(store.openDebts.isEmpty
                     ? String(localized: .debtsAllPaidOff)
                     : String(localized: .celebrationPaidOffProgress(paidOffCount: PlanText.possessive(closedCount), totalDebts: total)))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .ybCard()
            .accessibilityElement(children: .combine)
        }
    }

    /// "Güzel iş. Bu karttaki 8.742,30 ₺ borcun bitti." — kapanan tutarı sunucu verir (son ödeme − fazla ödenen).
    private func message(_ debt: Account?) -> String {
        guard let debt else { return String(localized: .celebrationPaidOffMessageGeneric) }
        guard let closedAmount = store.debtStatus(debt.id)?.closedAmount else { return String(localized: .celebrationPaidOffMessageNamed(debtName: debt.name)) }
        return PlanDebtInfo.paidOffMessage(debt, clearedAmount: store.money(closedAmount))
    }

    private func showPlan() {
        dismiss()
        router.plansPath = NavigationPath()
        router.openPlans(.debts)
    }

    private func goHome() {
        dismiss()
        router.tab = .home
    }
}

#Preview {
    let store = AppStore(mode: .demo)
    // Önizleme: kartın kapandığı görünüm (uygulamada bu değerleri ödeme işleminin yanıtı getirir).
    store.replaceViewForPreview { view in
        guard let k = view.debts.items.firstIndex(where: { $0.accountID == MockData.ID.garanti }) else { return }
        view.debts.items[k].closedAmount = view.debts.items[k].owed
        view.debts.items[k].isClosed = true
        view.debts.closedCount += 1
    }
    return PaidOffView(debtID: MockData.ID.garanti)
        .environment(store)
        .environment(Router())
}
