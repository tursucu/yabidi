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
            Picker("Bölüm", selection: $router.plansSection) {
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
        .navigationTitle("Planlar")
        .navigationBarTitleDisplayMode(.large)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button(action: primaryAction) {
                    Image(systemName: "plus")
                }
                .buttonStyle(.glassProminent)
                .tint(.ybPrimary)
                .accessibilityLabel(primaryLabel)
            }
        }
    }

    private var primaryLabel: String {
        switch router.plansSection {
        case .budget: "Yeni plan"
        case .goals: "Yeni hedef"
        case .debts: "Borç ekle"
        }
    }

    private func primaryAction() {
        switch router.plansSection {
        case .budget, .goals:
            router.present(.newGoal)
        case .debts:
            router.plansPath.append(Route.addAccount)
        }
    }
}

#Preview("Bütçe") {
    NavigationStack { PlansView() }
        .environment(AppStore())
        .environment(Router())
}

#Preview("Borçlar") {
    let router = Router()
    router.plansSection = .debts
    return NavigationStack { PlansView() }
        .environment(AppStore())
        .environment(router)
}
