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
        let debts = store.debtAccounts
        let closedCount = debts.filter { $0.balance <= 0 }.count
        let next = store.debtPlan().order.first.flatMap { store.account($0) }
            ?? debts.first { $0.balance > 0 }

        PlanCelebrationScaffold(
            symbol: "checkmark",
            title: "\(debt?.name ?? "Borç") kapandı",
            message: message(debt),
            primaryTitle: "Planı gör",
            primaryAction: showPlan,
            secondaryTitle: "Özete dön",
            secondaryAction: goHome
        ) {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: "Kalan toplam", value: store.money(store.liabilitiesTotal))
                    KVItem(label: "Sıradaki", value: next?.name ?? "Borç kalmadı")
                }
                PlanProgressSegments(done: closedCount, total: debts.count)
                Text(closedCount >= debts.count
                     ? "Tüm borçların kapandı"
                     : "\(debts.count) borçtan \(PlanText.possessive(closedCount)) kapandı")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .ybCard()
            .accessibilityElement(children: .combine)
        }
    }

    /// "Güzel iş. Bu karttaki 8.742,30 ₺ borcun bitti." — kapanan tutar: son ödeme − fazla ödenen.
    private func message(_ debt: Account?) -> String {
        guard let debt else { return "Güzel iş. Bir borcun daha bitti." }
        let lastPayment = store.transactions.last { $0.toAccountID == debt.id }?.amount
        guard let lastPayment else { return "Güzel iş. \(debt.name) borcun bitti." }
        let closedAmount = max(debt.balance + lastPayment, 0)
        return "Güzel iş. \(PlanDebtInfo.ownerPhrase(debt)) \(store.money(closedAmount)) borcun bitti."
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
    store.recordPayment(debtID: MockData.ID.garanti, amount: store.account(MockData.ID.garanti)?.balance ?? 0, from: MockData.ID.maas)
    return PaidOffView(debtID: MockData.ID.garanti)
        .environment(store)
        .environment(Router())
}
