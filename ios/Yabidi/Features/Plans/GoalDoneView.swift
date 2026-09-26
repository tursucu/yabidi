import SwiftUI

/// Hedef tamamlandı kutlaması (tam ekran, `YbPaidOff` ile aynı kalıp). Biriken tutar, sıradaki hedef ve
/// tamamlanan/toplam hedef göstergesi. "Hedeflerime dön" Hedefler'e, "Özete dön" Özet'e götürür.
struct GoalDoneView: View {
    let goalID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let goal = store.goal(goalID)
        let total = store.goals.count
        let completed = store.goals.filter(\.isCompleted).count
        let next = store.activeGoals.max { $0.progress < $1.progress }

        PlanCelebrationScaffold(
            symbol: goal?.symbol ?? "checkmark",
            title: "\(goal?.name ?? "Hedef") tamamlandı",
            message: message(goal),
            primaryTitle: "Hedeflerime dön",
            primaryAction: showGoals,
            secondaryTitle: "Özete dön",
            secondaryAction: goHome
        ) {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: "Biriken", value: store.money(goal?.saved ?? 0))
                    KVItem(label: "Sıradaki", value: next?.name ?? "Yeni hedef koy")
                }
                PlanProgressSegments(done: completed, total: total)
                Text(completed >= total
                     ? "Tüm hedeflerin tamamlandı"
                     : "\(total) hedeften \(PlanText.possessive(completed)) tamamlandı")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .ybCard()
            .accessibilityElement(children: .combine)
        }
    }

    private func message(_ goal: Goal?) -> String {
        guard let goal else { return "Güzel iş. Bir hedefin daha tamamlandı." }
        return "Güzel iş. \(PlanText.money(goal.target, in: store)) hedefine ulaştın."
    }

    private func showGoals() {
        dismiss()
        router.openPlans(.goals)
    }

    private func goHome() {
        dismiss()
        router.tab = .home
    }
}

#Preview {
    let store = AppStore(mode: .demo)
    store.addMoney(to: MockData.ID.yazTatili, amount: 12_000)
    return GoalDoneView(goalID: MockData.ID.yazTatili)
        .environment(store)
        .environment(Router())
}
