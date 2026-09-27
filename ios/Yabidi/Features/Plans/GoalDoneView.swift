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
        // Tamamlanan hedef sayısı ve sıradaki hedef (ilerlemesi en yüksek olan) sunucudan.
        let completed = store.goalsOverview.completedCount
        let next = store.goalsOverview.nextGoalID.flatMap { store.goal($0) }

        PlanCelebrationScaffold(
            symbol: goal?.symbol ?? "checkmark",
            title: goal.map { String(localized: .celebrationGoalDoneTitle(goalName: $0.name)) }
                ?? String(localized: .celebrationGoalDoneFallbackName),
            message: message(goal),
            primaryTitle: .celebrationGoalDoneBackToGoals,
            primaryAction: showGoals,
            secondaryTitle: .celebrationBackToSummary,
            secondaryAction: goHome
        ) {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: .celebrationGoalDoneSaved, value: store.money(goal?.saved ?? 0))
                    KVItem(label: .celebrationUpNext, value: next?.name ?? String(localized: .celebrationGoalDoneSetNewGoal))
                }
                PlanProgressSegments(done: completed, total: total)
                Text(store.activeGoals.isEmpty
                     ? String(localized: .goalsAllCompleted)
                     : String(localized: .celebrationGoalDoneProgress(completedCount: PlanText.possessive(completed), totalGoals: total)))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .ybCard()
            .accessibilityElement(children: .combine)
        }
    }

    private func message(_ goal: Goal?) -> String {
        guard let goal else { return String(localized: .celebrationGoalDoneMessageGeneric) }
        return String(localized: .celebrationGoalDoneMessageAmount(goalAmount: PlanText.money(goal.target, in: store)))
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
    // Önizleme: hedefin tamamlandığı görünüm (uygulamada bu değerleri para ekleme işleminin yanıtı getirir).
    store.replaceViewForPreview { view in
        guard let g = view.goals.firstIndex(where: { $0.id == MockData.ID.yazTatili }),
              let k = view.goalsOverview.items.firstIndex(where: { $0.goalID == MockData.ID.yazTatili }) else { return }
        view.goals[g].saved = view.goals[g].target
        view.goalsOverview.items[k].isCompleted = true
        view.goalsOverview.items[k].progress = 1
        view.goalsOverview.items[k].remaining = 0
        view.goalsOverview.completedCount += 1
        view.goalsOverview.activeCount -= 1
    }
    return GoalDoneView(goalID: MockData.ID.yazTatili)
        .environment(store)
        .environment(Router())
}
