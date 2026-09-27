import SwiftUI

/// `YbPlans` · `YbGoals` · `YbDebts`: Planlar sekmesinin kökü. Üstte Bütçe / Hedefler / Borçlar segmenti
/// (`router.plansSection`), sağ üstte bölüme göre birincil "+".
struct PlansView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    /// "Şimdi değil" denilen bütçe önerisi bu oturumda tekrar gösterilmez (segment değişse de).
    @State private var suggestionDismissed = false

    var body: some View {
        @Bindable var router = router

        YBPage {
            Picker(.plansSectionPickerAccessibilityLabel, selection: $router.plansSection) {
                ForEach(PlansSection.allCases) { section in
                    Text(section.title).tag(section)
                }
            }
            .pickerStyle(.segmented)
            .labelsHidden()
            .sensoryFeedback(.selection, trigger: router.plansSection)

            switch router.plansSection {
            case .budget:
                PlanBudgetSection(suggestionDismissed: $suggestionDismissed)
            case .goals:
                PlanGoalsSection()
            case .debts:
                PlanDebtsSection()
            }
        }
        .navigationTitle(.plansNavigationTitle)
        .navigationBarTitleDisplayMode(.large)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                YBToolbarAddButton(primaryLabel, action: primaryAction)
            }
        }
    }

    private var primaryLabel: String {
        switch router.plansSection {
        case .budget: String(localized: .plansAddButtonNewPlanAccessibilityLabel)
        case .goals: String(localized: .goalsNewGoalAction)
        case .debts: String(localized: .debtsAddDebt)
        }
    }

    private func primaryAction() {
        switch router.plansSection {
        case .budget, .goals:
            router.presentNewGoal(store)
        case .debts:
            router.plansPath.append(Route.addAccount)
        }
    }
}

#Preview(String(localized: .routerPlansSectionBudget)) {
    NavigationStack { PlansView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}

#Preview(String(localized: .accountsNetWorthDebts)) {
    let router = Router()
    router.plansSection = .debts
    return NavigationStack { PlansView() }
        .environment(AppStore(mode: .demo))
        .environment(router)
}
